// cmd/zzt-shelf asks a running ZZTMMO server to put every Museum of ZZT world
// by the named authors on its shelf.
//
// Usage:
//
//	go run ./cmd/zzt-shelf -server https://example.com -authors "Bongo,KKairos"
//	go run ./cmd/zzt-shelf -server https://example.com -authors "Bongo,KKairos" -pull
//
// It talks only to the server's own Museum routes, the ones the world picker's
// search box uses, so every world is fetched, validated, named and credited
// exactly as if a player had searched for it and picked it.
//
// Without -pull it only searches, and prints for each name the worlds it would
// ask for. A name matches an author credit exactly, ignoring case: searching
// the Museum for "dive" also returns every title with "dive" in it, and those
// are not that author's worlds. Credits that merely contain the name are
// printed as near misses, so a spelling the Museum uses ("Bongo79") can be
// added to -authors by a person who knows it is the same author.
//
// Worlds the Museum flags as explicit are listed and skipped.
//
// A long list wants a person's eye before it is fetched: an author's credits
// include toolkits, music collections and several versions of one game. So
// -list writes the archives to a file, one per line, and -from fetches exactly
// the lines left in it:
//
//	go run ./cmd/zzt-shelf -server https://example.com -authors "..." -list shelf.txt
//	go run ./cmd/zzt-shelf -server https://example.com -from shelf.txt
//
// Every fetch asks the server to keep what it has: a world already on the
// shelf under the same name is never replaced by a different file.
//
// A server that keeps its Museum routes for operators answers this tool only
// when ZZT_OPERATOR_TOKEN in the environment matches the server's own. Without
// it such a server finds nothing and fetches nothing.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// The server paces its own requests to the Museum; this is the pause between
// the requests made of the server, so a long list does not arrive as a burst.
var requestPause = 500 * time.Millisecond

type searchResult struct {
	Letter      string   `json:"letter"`
	Filename    string   `json:"filename"`
	Title       string   `json:"title"`
	Author      []string `json:"author"`
	ReleaseDate string   `json:"releaseDate"`
	Explicit    int      `json:"explicit"`
}

type searchResponse struct {
	Results []searchResult `json:"results"`
}

type playRequest struct {
	Letter       string `json:"letter"`
	Filename     string `json:"filename"`
	ZZTFile      string `json:"zztFile,omitempty"`
	KeepExisting bool   `json:"keepExisting"`
}

type playResponse struct {
	World   string `json:"world"`
	Choices []struct {
		Name string `json:"name"`
	} `json:"choices"`
}

// authorPlan is what one requested name turned into.
type authorPlan struct {
	Name     string
	Matched  []searchResult
	Explicit []searchResult
	Near     []string
}

type shelf struct {
	server   string
	client   *http.Client
	out      io.Writer
	listPath string
	// token is sent to a server that keeps the Museum for operators.
	token string
}

func main() {
	server := flag.String("server", "", "base URL of the ZZTMMO server, for example https://example.com")
	authors := flag.String("authors", "", "comma-separated author names, as the Museum credits them")
	pull := flag.Bool("pull", false, "ask the server to fetch the worlds; without it, only list them")
	listPath := flag.String("list", "", "write the archives found to this file, one per line, for editing")
	fromPath := flag.String("from", "", "fetch the archives listed in this file instead of searching")
	flag.Parse()
	names := splitNames(*authors)
	if *server == "" || (len(names) == 0) == (*fromPath == "") {
		flag.Usage()
		os.Exit(2)
	}
	s := &shelf{server: strings.TrimRight(*server, "/"), client: &http.Client{Timeout: 3 * time.Minute}, out: os.Stdout, token: strings.TrimSpace(os.Getenv(operatorTokenEnv))}
	if *fromPath != "" {
		data, err := os.ReadFile(*fromPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "zzt-shelf: %v\n", err)
			os.Exit(1)
		}
		archives, err := parseList(string(data))
		if err != nil {
			fmt.Fprintf(os.Stderr, "zzt-shelf: %s: %v\n", *fromPath, err)
			os.Exit(1)
		}
		if s.pullAll(archives) > 0 {
			os.Exit(1)
		}
		return
	}
	s.listPath = *listPath
	failures, err := s.run(names, *pull)
	if err != nil {
		fmt.Fprintf(os.Stderr, "zzt-shelf: %v\n", err)
		os.Exit(1)
	}
	if failures > 0 {
		os.Exit(1)
	}
}

func splitNames(raw string) []string {
	var names []string
	seen := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true
		names = append(names, name)
	}
	return names
}

// run plans every name, prints the plan, and with pull set asks the server for
// each world once. It returns how many worlds the server refused.
func (s *shelf) run(names []string, pull bool) (int, error) {
	var plans []authorPlan
	for i, name := range names {
		if i > 0 {
			time.Sleep(requestPause)
		}
		plan, err := s.plan(name)
		if err != nil {
			return 0, fmt.Errorf("searching for %q: %w", name, err)
		}
		plans = append(plans, plan)
		s.printPlan(plan)
	}

	var archives []searchResult
	seen := make(map[string]bool)
	for _, plan := range plans {
		for _, result := range plan.Matched {
			key := strings.ToLower(result.Letter + "/" + result.Filename)
			if !seen[key] {
				seen[key] = true
				archives = append(archives, result)
			}
		}
	}
	if s.listPath != "" {
		if err := os.WriteFile(s.listPath, []byte(formatList(archives)), 0o644); err != nil {
			return 0, err
		}
		fmt.Fprintf(s.out, "\n%d archive(s) written to %s. Delete the lines you do not want, then run with -from.\n", len(archives), s.listPath)
		return 0, nil
	}
	if !pull {
		fmt.Fprintf(s.out, "\n%d archive(s) would be requested. Run again with -pull to fetch them.\n", len(archives))
		return 0, nil
	}
	return s.pullAll(archives), nil
}

// pullAll asks the server for each archive and reports each world. It returns
// how many the server refused.
func (s *shelf) pullAll(archives []searchResult) int {
	hosted, failures := 0, 0
	for _, archive := range archives {
		worlds, errs := s.fetch(archive)
		for _, world := range worlds {
			fmt.Fprintf(s.out, "ok    %-8s  %s\n", world, archive.Title)
		}
		for _, err := range errs {
			fmt.Fprintf(s.out, "FAIL  %s/%s  %s: %v\n", archive.Letter, archive.Filename, archive.Title, err)
		}
		hosted += len(worlds)
		failures += len(errs)
	}
	fmt.Fprintf(s.out, "\nDone. %d world(s) on the shelf, %d refused.\n", hosted, failures)
	return failures
}

// formatList is the editable list: letter, filename, title and authors,
// separated by tabs, one archive per line. Only the first two are read back.
func formatList(archives []searchResult) string {
	var b strings.Builder
	b.WriteString("# One archive per line. Delete a line to leave that archive out.\n")
	for _, a := range archives {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", a.Letter, a.Filename, oneLine(a.Title), oneLine(strings.Join(a.Author, ", ")))
	}
	return b.String()
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// parseList reads formatList's lines back. Blank lines and lines starting
// with # are skipped.
func parseList(text string) ([]searchResult, error) {
	var archives []searchResult
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 || fields[0] == "" || fields[1] == "" {
			return nil, fmt.Errorf("line %d: want letter, tab, filename", i+1)
		}
		archive := searchResult{Letter: fields[0], Filename: fields[1]}
		if len(fields) > 2 {
			archive.Title = fields[2]
		}
		archives = append(archives, archive)
	}
	return archives, nil
}

// plan searches the server for name and sorts what comes back into worlds
// credited to exactly that name, explicit ones among them, and near misses.
func (s *shelf) plan(name string) (authorPlan, error) {
	plan := authorPlan{Name: name}
	var response searchResponse
	if err := s.getJSON("/api/museum/search?q="+url.QueryEscape(name), &response); err != nil {
		return plan, err
	}
	want := strings.ToLower(name)
	near := make(map[string]bool)
	for _, result := range response.Results {
		exact := false
		for _, credit := range result.Author {
			lower := strings.ToLower(strings.TrimSpace(credit))
			if lower == want {
				exact = true
			} else if strings.Contains(lower, want) {
				near[strings.TrimSpace(credit)] = true
			}
		}
		switch {
		case !exact:
		case result.Explicit != 0:
			plan.Explicit = append(plan.Explicit, result)
		default:
			plan.Matched = append(plan.Matched, result)
		}
	}
	for credit := range near {
		plan.Near = append(plan.Near, credit)
	}
	sort.Strings(plan.Near)
	return plan, nil
}

func (s *shelf) printPlan(plan authorPlan) {
	fmt.Fprintf(s.out, "\n%s: %d world archive(s)\n", plan.Name, len(plan.Matched))
	for _, result := range plan.Matched {
		fmt.Fprintf(s.out, "    %s  (%s, %s)\n", result.Title, result.Filename, year(result.ReleaseDate))
	}
	for _, result := range plan.Explicit {
		fmt.Fprintf(s.out, "    skipped, flagged explicit: %s  (%s)\n", result.Title, result.Filename)
	}
	if len(plan.Near) > 0 {
		fmt.Fprintf(s.out, "    near misses, not included: %s\n", strings.Join(plan.Near, "; "))
	}
}

func year(releaseDate string) string {
	if len(releaseDate) >= 4 {
		return releaseDate[:4]
	}
	return "year unknown"
}

// fetch asks the server for one archive, and for each world inside it when the
// archive holds several. It returns the worlds hosted and the refusals.
func (s *shelf) fetch(archive searchResult) ([]string, []error) {
	time.Sleep(requestPause)
	first, err := s.play(playRequest{Letter: archive.Letter, Filename: archive.Filename, KeepExisting: true})
	if err != nil {
		return nil, []error{err}
	}
	if first.World != "" {
		return []string{first.World}, nil
	}
	var worlds []string
	var errs []error
	for _, choice := range first.Choices {
		time.Sleep(requestPause)
		one, err := s.play(playRequest{Letter: archive.Letter, Filename: archive.Filename, ZZTFile: choice.Name, KeepExisting: true})
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("%s: %w", choice.Name, err))
		case one.World == "":
			errs = append(errs, fmt.Errorf("%s: the server hosted nothing", choice.Name))
		default:
			worlds = append(worlds, one.World)
		}
	}
	if len(worlds) == 0 && len(errs) == 0 {
		errs = append(errs, fmt.Errorf("the server hosted nothing"))
	}
	return worlds, errs
}

// operatorTokenHeader and operatorTokenEnv name the shared secret a server
// that keeps its Museum routes for operators accepts from this tool.
const (
	operatorTokenHeader = "X-ZZT-Operator-Token"
	operatorTokenEnv    = "ZZT_OPERATOR_TOKEN"
)

func (s *shelf) do(method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, s.server+path, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if s.token != "" {
		req.Header.Set(operatorTokenHeader, s.token)
	}
	return s.client.Do(req)
}

func (s *shelf) getJSON(path string, v interface{}) error {
	resp, err := s.do(http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	return decode(resp, v)
}

func (s *shelf) play(req playRequest) (playResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return playResponse{}, err
	}
	resp, err := s.do(http.MethodPost, "/api/museum/play", bytes.NewReader(body))
	if err != nil {
		return playResponse{}, err
	}
	var out playResponse
	return out, decode(resp, &out)
}

func decode(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return json.Unmarshal(data, v)
}
