package browser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/oxhq/canio/runtime/stagehand/internal/config"
)

func TestRemoteCDPEndpointRequest(t *testing.T) {
	for _, tc := range []struct {
		name        string
		scheme      string
		endpoint    string
		wantRequest string
		wantUpgrade string
	}{
		{"HTTP discovery", "http", "", "/json/version", ""},
		{"bare WebSocket discovery", "ws", "", "/json/version", ""},
		{"direct WebSocket", "ws", "/session/remote?key=fixture", "/session/remote?key=fixture", "websocket"},
		{"query-only WebSocket", "ws", "/?key=fixture", "/?key=fixture", "websocket"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type observedRequest struct{ target, upgrade string }
			requests := make(chan observedRequest, 4)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- observedRequest{r.URL.RequestURI(), strings.ToLower(r.Header.Get("Upgrade"))}
				http.Error(w, "probe only", http.StatusServiceUnavailable)
			}))
			defer server.Close()

			cfg := config.Default()
			cfg.RendererDriver = rendererDriverRemoteCDP
			cfg.RemoteCDPEndpoint = tc.scheme + strings.TrimPrefix(server.URL, "http") + tc.endpoint
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if _, err := (processFactory{config: cfg}).Start(ctx, 1); err == nil {
				t.Fatal("expected the probe to reject the connection")
			}
			select {
			case got := <-requests:
				if got.target != tc.wantRequest || got.upgrade != tc.wantUpgrade {
					t.Errorf("request (%q, %q), want (%q, %q)", got.target, got.upgrade, tc.wantRequest, tc.wantUpgrade)
				}
			default:
				t.Fatal("no request reached the probe")
			}
		})
	}
}
