package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeServer answers the two Museum routes the way a ZZTMMO server does. A
// search for "dive" returns one world credited to Dive, one whose title merely
// contains the word, one credited to "No1Dive", and one flagged explicit.
// multi.zip holds two worlds, and BAD.ZZT inside it is refused.
func fakeServer(t *testing.T, plays *[]playRequest) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/museum/search", func(w http.ResponseWriter, r *http.Request) {
		results := map[string][]searchResult{
			"dive": {
				{Letter: "d", Filename: "dive1.zip", Title: "Diver Down", Author: []string{"Dive"}, ReleaseDate: "1999-01-02"},
				{Letter: "s", Filename: "skydive.zip", Title: "Skydive", Author: []string{"Somebody"}},
				{Letter: "n", Filename: "no1.zip", Title: "Number One", Author: []string{"No1Dive"}},
				{Letter: "d", Filename: "rude.zip", Title: "Rude", Author: []string{"dive"}, Explicit: 1},
				{Letter: "m", Filename: "multi.zip", Title: "Two In One", Author: []string{"Other", "DIVE"}},
			},
			"other": {
				{Letter: "m", Filename: "multi.zip", Title: "Two In One", Author: []string{"Other", "DIVE"}},
			},
		}
		_ = json.NewEncoder(w).Encode(searchResponse{Results: results[strings.ToLower(r.URL.Query().Get("q"))]})
	})
	mux.HandleFunc("/api/museum/play", func(w http.ResponseWriter, r *http.Request) {
		var req playRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad play body: %v", err)
		}
		*plays = append(*plays, req)
		switch {
		case req.Filename == "multi.zip" && req.ZZTFile == "":
			_, _ = w.Write([]byte(`{"choices":[{"name":"GOOD.ZZT"},{"name":"BAD.ZZT"}]}`))
		case req.ZZTFile == "BAD.ZZT":
			http.Error(w, "world failed validation", http.StatusUnprocessableEntity)
		case req.ZZTFile == "GOOD.ZZT":
			_, _ = w.Write([]byte(`{"world":"GOOD"}`))
		default:
			_, _ = w.Write([]byte(`{"world":"DIVE1"}`))
		}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newTestShelf(t *testing.T, plays *[]playRequest) (*shelf, *bytes.Buffer) {
	t.Helper()
	requestPause = 0
	server := fakeServer(t, plays)
	out := &bytes.Buffer{}
	return &shelf{server: server.URL, client: server.Client(), out: out}, out
}

func TestPlanTakesOnlyWorldsCreditedToExactlyThatName(t *testing.T) {
	var plays []playRequest
	s, _ := newTestShelf(t, &plays)
	plan, err := s.plan("Dive")
	if err != nil {
		t.Fatal(err)
	}
	var matched []string
	for _, result := range plan.Matched {
		matched = append(matched, result.Filename)
	}
	if got := strings.Join(matched, ","); got != "dive1.zip,multi.zip" {
		t.Fatalf("matched %q, want dive1.zip,multi.zip", got)
	}
	if len(plan.Explicit) != 1 || plan.Explicit[0].Filename != "rude.zip" {
		t.Fatalf("explicit = %+v, want rude.zip only", plan.Explicit)
	}
	if got := strings.Join(plan.Near, ","); got != "No1Dive" {
		t.Fatalf("near misses %q, want No1Dive", got)
	}
}

func TestWithoutPullNothingIsRequested(t *testing.T) {
	var plays []playRequest
	s, out := newTestShelf(t, &plays)
	failures, err := s.run([]string{"Dive"}, false)
	if err != nil || failures != 0 {
		t.Fatalf("run: failures=%d err=%v", failures, err)
	}
	if len(plays) != 0 {
		t.Fatalf("a listing asked the server to fetch: %+v", plays)
	}
	for _, want := range []string{"Dive: 2 world archive(s)", "skipped, flagged explicit: Rude", "near misses, not included: No1Dive", "2 archive(s) would be requested"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("listing lacks %q:\n%s", want, out.String())
		}
	}
}

func TestPullFetchesEachArchiveOnceAndEveryWorldInside(t *testing.T) {
	var plays []playRequest
	s, out := newTestShelf(t, &plays)
	// multi.zip is credited to both names and must be asked for once.
	failures, err := s.run([]string{"Dive", "Other"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if failures != 1 {
		t.Fatalf("failures = %d, want the one refused world", failures)
	}
	var got []string
	for _, play := range plays {
		got = append(got, play.Filename+":"+play.ZZTFile)
	}
	want := "dive1.zip:,multi.zip:,multi.zip:GOOD.ZZT,multi.zip:BAD.ZZT"
	if strings.Join(got, ",") != want {
		t.Fatalf("plays = %v, want %s", got, want)
	}
	for _, line := range []string{"ok    DIVE1", "ok    GOOD", "FAIL  m/multi.zip", "2 world(s) on the shelf, 1 refused"} {
		if !strings.Contains(out.String(), line) {
			t.Fatalf("report lacks %q:\n%s", line, out.String())
		}
	}
}

func TestSplitNamesDropsBlanksAndRepeats(t *testing.T) {
	if got := strings.Join(splitNames(" Bongo, bongo ,,KKairos "), "|"); got != "Bongo|KKairos" {
		t.Fatalf("got %q", got)
	}
}

func TestEveryFetchAsksTheServerToKeepWhatItHas(t *testing.T) {
	var plays []playRequest
	s, _ := newTestShelf(t, &plays)
	if _, err := s.run([]string{"Dive"}, true); err != nil {
		t.Fatal(err)
	}
	if len(plays) == 0 {
		t.Fatal("nothing was fetched")
	}
	for _, play := range plays {
		if !play.KeepExisting {
			t.Fatalf("a fetch may replace a world on the shelf: %+v", play)
		}
	}
}

func TestAListCanBePrunedAndThenFetched(t *testing.T) {
	var plays []playRequest
	s, _ := newTestShelf(t, &plays)
	s.listPath = filepath.Join(t.TempDir(), "shelf.txt")
	if _, err := s.run([]string{"Dive"}, true); err != nil {
		t.Fatal(err)
	}
	if len(plays) != 0 {
		t.Fatalf("writing a list fetched: %+v", plays)
	}
	data, err := os.ReadFile(s.listPath)
	if err != nil {
		t.Fatal(err)
	}
	// The person deletes multi.zip.
	var kept []string
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.Contains(line, "multi.zip") {
			kept = append(kept, line)
		}
	}
	archives, err := parseList(strings.Join(kept, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if failures := s.pullAll(archives); failures != 0 {
		t.Fatalf("failures = %d", failures)
	}
	if len(plays) != 1 || plays[0].Letter != "d" || plays[0].Filename != "dive1.zip" {
		t.Fatalf("plays = %+v, want dive1.zip only", plays)
	}
}

func TestAListLineWithoutAFilenameIsAnError(t *testing.T) {
	if _, err := parseList("# note\n\nd\n"); err == nil {
		t.Fatal("a line with no filename was accepted")
	}
}

func TestTheOperatorTokenRidesOnEverySearchAndFetch(t *testing.T) {
	var seen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path+" "+r.Header.Get(operatorTokenHeader))
		w.Write([]byte(`{}`))
	}))
	defer server.Close()
	s := &shelf{server: server.URL, client: server.Client(), out: &bytes.Buffer{}, token: "secret"}

	var search map[string]interface{}
	if err := s.getJSON("/api/museum/search?q=x", &search); err != nil {
		t.Fatal(err)
	}
	if _, err := s.play(playRequest{}); err != nil {
		t.Fatal(err)
	}
	want := []string{"/api/museum/search secret", "/api/museum/play secret"}
	if len(seen) != 2 || seen[0] != want[0] || seen[1] != want[1] {
		t.Fatalf("requests = %q, want %q", seen, want)
	}
}
