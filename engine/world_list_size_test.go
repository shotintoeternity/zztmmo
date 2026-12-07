package zztgo

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func worldListSizeAPI(t *testing.T, worlds int) *WebAPI {
	t.Helper()
	server := NewWebSocketServer(testEmptyWorld(t), 1)
	server.WorldsDir = t.TempDir()
	for i := 0; i < worlds; i++ {
		evictionProgressWriteWorld(t, server.WorldsDir, fmt.Sprintf("W%04d", i))
	}
	return &WebAPI{Server: server}
}

func worldListGet(t *testing.T, api *WebAPI, acceptEncoding string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/worlds", nil)
	if acceptEncoding != "" {
		req.Header.Set("Accept-Encoding", acceptEncoding)
	}
	rec := httptest.NewRecorder()
	api.handleWorlds(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/worlds = %d", rec.Code)
	}
	return rec
}

// A shelf larger than the cache would render the overflow again on every
// request; the cache has to hold a thumbnail for every world listed.
func TestWorldListRendersEachThumbnailOnce(t *testing.T) {
	const worlds = 300
	api := worldListSizeAPI(t, worlds)
	worldListGet(t, api, "")
	api.thumbnailMu.Lock()
	cached := len(api.thumbnailCache)
	api.thumbnailMu.Unlock()
	if cached != worlds {
		t.Fatalf("%d thumbnails cached after listing %d worlds", cached, worlds)
	}
}

func TestWorldListIsGzippedForAClientThatReadsGzip(t *testing.T) {
	api := worldListSizeAPI(t, 40)
	plain := worldListGet(t, api, "")
	if enc := plain.Header().Get("Content-Encoding"); enc != "" {
		t.Fatalf("Content-Encoding = %q for a client that asked for none", enc)
	}
	for _, refuse := range []string{"br", "gzip;q=0", "identity"} {
		if enc := worldListGet(t, api, refuse).Header().Get("Content-Encoding"); enc != "" {
			t.Fatalf("Accept-Encoding %q got Content-Encoding %q", refuse, enc)
		}
	}

	zipped := worldListGet(t, api, "gzip, deflate, br")
	if enc := zipped.Header().Get("Content-Encoding"); enc != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", enc)
	}
	if zipped.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("Vary = %q, want Accept-Encoding", zipped.Header().Get("Vary"))
	}
	zr, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != plain.Body.String() {
		t.Fatal("the gzipped list does not decode to the plain one")
	}
	if zipped.Body.Len() != 0 {
		t.Fatal("trailing bytes after the gzip stream")
	}
	t.Logf("plain %d bytes", plain.Body.Len())
}
