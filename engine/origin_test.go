package zztgo

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"nhooyr.io/websocket"
)

// A native client names its server in Origin without the port, so a local
// server on any port accepts that. Another site's page is still refused, and
// so is an opaque origin or a name that only begins like a local one.
func TestSocketOrigins(t *testing.T) {
	server := NewWebSocketServer(testSoakWorld(t), 1)
	socket := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, server.acceptOptions(r))
		if err != nil {
			return
		}
		conn.Close(websocket.StatusNormalClosure, "")
	}))
	defer socket.Close()

	for _, tc := range []struct {
		host, origin string
		want         int
	}{
		{"127.0.0.1:8080", "", http.StatusSwitchingProtocols},
		{"127.0.0.1:8080", "http://127.0.0.1", http.StatusSwitchingProtocols},
		{"localhost:8080", "http://localhost", http.StatusSwitchingProtocols},
		{"127.0.0.1:8080", "http://127.0.0.1:5173", http.StatusSwitchingProtocols},
		{"play.example", "https://play.example", http.StatusSwitchingProtocols},
		{"play.example", "http://play.example", http.StatusSwitchingProtocols},
		{"127.0.0.1:8080", "https://other.example", http.StatusForbidden},
		{"play.example", "https://other.example", http.StatusForbidden},
		{"127.0.0.1:8080", "http://127.0.0.1.other.example", http.StatusForbidden},
		{"localhost:8080", "http://localhost.other.example", http.StatusForbidden},
		{"127.0.0.1:8080", "null", http.StatusForbidden},
	} {
		req, err := http.NewRequest(http.MethodGet, socket.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = tc.host
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "websocket")
		req.Header.Set("Sec-WebSocket-Version", "13")
		req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		resp, err := http.DefaultTransport.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("host %q origin %q: status %d, want %d", tc.host, tc.origin, resp.StatusCode, tc.want)
		}
	}
}
