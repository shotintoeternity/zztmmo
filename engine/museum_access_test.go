package zztgo

// A server that keeps the Museum for operators: who may search it and who may
// have a world fetched and hosted.

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

const (
	museumAccessOperator = "google:museum-operator"
	museumAccessPlayer   = "google:museum-player"
	museumAccessToken    = "shelf-tool-secret"
)

// museumAccessService is a services harness with the Museum closed to
// everyone but one operator account and one tool token, and one archive and
// one search hit waiting at the Museum.
func museumAccessService(t *testing.T) *servicesService {
	t.Helper()
	svc := servicesNewService(t, true)
	svc.api.MuseumOperatorsOnly = true
	svc.api.OperatorToken = museumAccessToken
	svc.server.Moderators = map[string]bool{museumAccessOperator: true}
	svc.fake.mu.Lock()
	svc.fake.results["title"] = []string{servicesResult("t", "one.zip", "One", "Somebody", "1998-08-31", "zzt_one")}
	svc.fake.archives["t/one.zip"] = museumTestZip(t, map[string][]byte{"MACCESS.ZZT": museumTestWorldBytes(t, "MACCESS")})
	svc.fake.mu.Unlock()
	return svc
}

type museumAccessCaller struct {
	name    string
	account string
	token   string
	allowed bool
}

func museumAccessCallers() []museumAccessCaller {
	return []museumAccessCaller{
		{name: "a guest"},
		{name: "a signed-in player who is not an operator", account: museumAccessPlayer},
		{name: "a wrong token", token: "not-the-secret"},
		{name: "an operator", account: museumAccessOperator, allowed: true},
		{name: "the tool token", token: museumAccessToken, allowed: true},
	}
}

func museumAccessRequest(t *testing.T, svc *servicesService, caller museumAccessCaller, method, path, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, svc.app.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if caller.account != "" {
		req.AddCookie(signedAuthCookie(t, svc.auth, AuthenticatedAccount{ID: caller.account, Name: "Caller"}))
	}
	if caller.token != "" {
		req.Header.Set(OperatorTokenHeader, caller.token)
	}
	resp, err := svc.app.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	return resp.StatusCode, string(raw)
}

func TestAClosedMuseumSearchesOnlyForOperators(t *testing.T) {
	for _, caller := range museumAccessCallers() {
		t.Run(caller.name, func(t *testing.T) {
			svc := museumAccessService(t)
			status, body := museumAccessRequest(t, svc, caller, http.MethodGet, "/api/museum/search?q=one", "")
			if status != http.StatusOK {
				t.Fatalf("status=%d body=%q, want 200 either way so the picker keeps its shelf", status, body)
			}
			var search MuseumSearchResponse
			if err := json.Unmarshal([]byte(body), &search); err != nil {
				t.Fatalf("decode %q: %v", body, err)
			}
			searches, _ := svc.fake.counts()
			if caller.allowed {
				if len(search.Results) != 1 || searches == 0 {
					t.Fatalf("results=%d upstream searches=%d, want the Museum's hit", len(search.Results), searches)
				}
				return
			}
			if len(search.Results) != 0 || searches != 0 {
				t.Fatalf("results=%d upstream searches=%d, want nothing shown and the Museum never asked", len(search.Results), searches)
			}
		})
	}
}

func TestAClosedMuseumHostsWorldsOnlyForOperators(t *testing.T) {
	play := `{"letter":"t","filename":"one.zip"}`
	for _, caller := range museumAccessCallers() {
		t.Run(caller.name, func(t *testing.T) {
			svc := museumAccessService(t)
			before := svc.mutations()
			status, body := museumAccessRequest(t, svc, caller, http.MethodPost, "/api/museum/play", play)
			_, downloads := svc.fake.counts()
			if caller.allowed {
				if status != http.StatusOK || downloads != 1 {
					t.Fatalf("status=%d body=%q downloads=%d, want the world hosted", status, body, downloads)
				}
				return
			}
			if status != http.StatusForbidden {
				t.Fatalf("status=%d body=%q, want 403", status, body)
			}
			if strings.TrimSpace(body) == "" {
				t.Fatal("a refusal with no text gives the picker nothing to show")
			}
			if downloads != 0 {
				t.Fatalf("the Museum was asked for %d archive(s) on a refused play", downloads)
			}
			if after := svc.mutations(); after != before {
				t.Fatalf("a refused play changed the server: before %+v after %+v", before, after)
			}
		})
	}
}

// With no token configured, a request that sends an empty or any other token
// is a visitor like any other.
func TestAClosedMuseumWithNoTokenSetTakesNoToken(t *testing.T) {
	svc := museumAccessService(t)
	svc.api.OperatorToken = ""
	for _, token := range []string{"", "anything"} {
		status, _ := museumAccessRequest(t, svc, museumAccessCaller{token: token}, http.MethodPost, "/api/museum/play", `{"letter":"t","filename":"one.zip"}`)
		if status != http.StatusForbidden {
			t.Fatalf("token %q: status=%d, want 403", token, status)
		}
	}
}

// The default leaves the Museum open, as the world picker's search expects.
func TestAnOpenMuseumHostsAWorldForAGuest(t *testing.T) {
	svc := museumAccessService(t)
	svc.api.MuseumOperatorsOnly = false
	status, body := museumAccessRequest(t, svc, museumAccessCaller{}, http.MethodPost, "/api/museum/play", `{"letter":"t","filename":"one.zip"}`)
	if status != http.StatusOK {
		t.Fatalf("status=%d body=%q, want 200", status, body)
	}
}
