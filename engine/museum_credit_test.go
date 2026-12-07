package zztgo

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// museumCreditHarness is a Museum whose catalogue answers apiBody with
// apiStatus and whose one archive, k/kkworld.zip, holds KKWORLD.ZZT: a name
// the shipped manifest does not know.
func museumCreditHarness(t *testing.T, apiStatus int, apiBody string) (*MuseumService, string, *int) {
	t.Helper()
	lookups := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lookups++
		if got := r.URL.Query().Get("filename"); got != "kkworld.zip" {
			t.Errorf("catalogue lookup filename=%q, want kkworld.zip", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(apiStatus)
		_, _ = w.Write([]byte(apiBody))
	}))
	t.Cleanup(api.Close)
	zipData := museumTestZip(t, map[string][]byte{"KKWORLD.ZZT": museumTestWorldBytes(t, "KKWORLD")})
	files := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(zipData)
	}))
	t.Cleanup(files.Close)

	dir := t.TempDir()
	server := NewWebSocketServer(testEmptyWorld(t), 1)
	server.WorldsDir = dir
	museum := NewMuseumService(server)
	museum.APIBaseURL = api.URL
	museum.FilesBaseURL = files.URL + "/zgames"
	museum.Client = files.Client()
	museum.CacheDir = filepath.Join(dir, ".museum-cache")
	museum.lastRequest = time.Now().Add(-time.Hour)
	return museum, dir, &lookups
}

const museumCreditCatalogue = `{"status":"SUCCESS","count":2,"data":{"results":[
	{"letter":"k","filename":"kkworld2.zip","title":"The Wrong One","author":["Somebody Else"],"release_date":"2001-01-01"},
	{"letter":"k","filename":"kkworld.zip","title":"  The Lost\tMonkeys\n","author":["KKairos","A Friend"],"release_date":"2003-05-17"}
]}}`

func museumCreditPlay(t *testing.T, museum *MuseumService) {
	t.Helper()
	museum.lastRequest = time.Now().Add(-time.Hour)
	result, err := museum.Play(context.Background(), MuseumPlayRequest{Letter: "k", Filename: "kkworld.zip"})
	if err != nil {
		t.Fatalf("Play: %v", err)
	}
	if result.World != "KKWORLD" {
		t.Fatalf("world=%q, want KKWORLD", result.World)
	}
}

func TestMuseumPlayRecordsTheCatalogueCredit(t *testing.T) {
	museum, dir, lookups := museumCreditHarness(t, http.StatusOK, museumCreditCatalogue)
	museumCreditPlay(t, museum)

	meta, ok, err := loadWorldMeta(dir, "KKWORLD")
	if err != nil || !ok {
		t.Fatalf("no sidecar beside the hosted world: ok=%v err=%v", ok, err)
	}
	want := WorldMeta{Title: "The Lost Monkeys", Author: "KKairos, A Friend", Created: "2003", Source: worldMetaSourceMuseum}
	if meta != want {
		t.Fatalf("sidecar = %+v, want %+v", meta, want)
	}

	entries := WorldListEntries(dir, []string{"KKWORLD"}, nil, nil)
	if len(entries) != 1 {
		t.Fatalf("picker entries = %+v", entries)
	}
	if e := entries[0]; e.Title != want.Title || e.Author != want.Author || e.Created != "2003" || e.World != "KKWORLD" {
		t.Fatalf("picker entry = %+v", e)
	}

	// Picking the same world again is still allowed, and asks the catalogue
	// nothing: the credit is already there.
	museumCreditPlay(t, museum)
	if *lookups != 1 {
		t.Fatalf("catalogue lookups = %d, want 1", *lookups)
	}
	if again, _, _ := loadWorldMeta(dir, "KKWORLD"); again != want {
		t.Fatalf("sidecar after a second play = %+v", again)
	}
}

func TestMuseumPlayHostsTheWorldWhenTheCatalogueLookupFails(t *testing.T) {
	museum, dir, _ := museumCreditHarness(t, http.StatusInternalServerError, `oops`)
	museumCreditPlay(t, museum)
	if _, err := os.Stat(filepath.Join(dir, "KKWORLD.ZZT")); err != nil {
		t.Fatalf("hosted world missing: %v", err)
	}
	if _, ok, _ := loadWorldMeta(dir, "KKWORLD"); ok {
		t.Fatal("a failed lookup left a sidecar")
	}
}

func TestMuseumPlayKeepsATitleTheWorldAlreadyHas(t *testing.T) {
	museum, dir, lookups := museumCreditHarness(t, http.StatusOK, museumCreditCatalogue)
	mine := WorldMeta{Title: "My Remix", Author: "ada"}
	if err := writeWorldMeta(dir, "KKWORLD", mine); err != nil {
		t.Fatal(err)
	}
	museumCreditPlay(t, museum)
	if meta, _, _ := loadWorldMeta(dir, "KKWORLD"); meta != mine {
		t.Fatalf("sidecar = %+v, want it untouched", meta)
	}
	if *lookups != 0 {
		t.Fatalf("catalogue lookups = %d, want none", *lookups)
	}
}

func TestMuseumCreditTextFitsOnePickerLine(t *testing.T) {
	long := ""
	for i := 0; i < 20; i++ {
		long += "word\x00 \r\n"
	}
	got := museumCreditText(long, museumTitleMaxRunes)
	if n := len([]rune(got)); n > museumTitleMaxRunes {
		t.Fatalf("%d runes, want at most %d", n, museumTitleMaxRunes)
	}
	for _, r := range got {
		if r < ' ' {
			t.Fatalf("control character %q survived in %q", r, got)
		}
	}
}

func TestMuseumPlayOfAWorldAlreadyHeldKeepsItsProgress(t *testing.T) {
	museum, dir, _ := museumCreditHarness(t, http.StatusOK, museumCreditCatalogue)
	museumCreditPlay(t, museum)
	server := museum.Server
	server.mu.Lock()
	first := server.Instances["KKWORLD"]
	server.mu.Unlock()
	if first == nil {
		t.Fatal("first play hosted nothing")
	}
	// The sidecar is gone, as it is for every world fetched before credits
	// were recorded: the second play must restore it and disturb nothing else.
	if err := os.Remove(worldMetaPath(dir, "KKWORLD")); err != nil {
		t.Fatal(err)
	}
	museumCreditPlay(t, museum)
	server.mu.Lock()
	second := server.Instances["KKWORLD"]
	server.mu.Unlock()
	if second != first {
		t.Fatal("a second play of an identical world replaced the live instance")
	}
	if meta, ok, _ := loadWorldMeta(dir, "KKWORLD"); !ok || meta.Title != "The Lost Monkeys" {
		t.Fatalf("second play did not restore the credit: %+v", meta)
	}
}

func TestMuseumKeepExistingPlayNeverReplacesADifferentWorld(t *testing.T) {
	museum, dir, _ := museumCreditHarness(t, http.StatusOK, museumCreditCatalogue)
	hosted := filepath.Join(dir, "KKWORLD.ZZT")
	other := museumTestWorldBytes(t, "OTHER")
	if err := os.WriteFile(hosted, other, 0o644); err != nil {
		t.Fatal(err)
	}
	museum.lastRequest = time.Now().Add(-time.Hour)
	_, err := museum.Play(context.Background(), MuseumPlayRequest{Letter: "k", Filename: "kkworld.zip", KeepExisting: true})
	if !errors.Is(err, ErrMuseumWorldHeld) {
		t.Fatalf("err = %v, want ErrMuseumWorldHeld", err)
	}
	if generationErrorStatus(err) != http.StatusConflict {
		t.Fatalf("status = %d, want 409", generationErrorStatus(err))
	}
	if got, _ := os.ReadFile(hosted); !bytes.Equal(got, other) {
		t.Fatal("the world on the shelf was replaced")
	}
	if _, ok, _ := loadWorldMeta(dir, "KKWORLD"); ok {
		t.Fatal("a refused play credited the world on the shelf to another archive")
	}

	// Without the flag the same request is one person choosing that file,
	// and it replaces the world as it always has.
	museumCreditPlay(t, museum)
	if got, _ := os.ReadFile(hosted); bytes.Equal(got, other) {
		t.Fatal("an ordinary play did not replace the world")
	}

	// And a KeepExisting play of the identical world is not a conflict.
	museum.lastRequest = time.Now().Add(-time.Hour)
	if _, err := museum.Play(context.Background(), MuseumPlayRequest{Letter: "k", Filename: "kkworld.zip", KeepExisting: true}); err != nil {
		t.Fatalf("identical world refused: %v", err)
	}
}
