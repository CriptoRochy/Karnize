package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
)

// Superseding a probe also releases its in-flight network requests.
func TestCancelProbeStopsHTTPRequest(t *testing.T) {
	t.Setenv("KARNIZE_DIR", t.TempDir())
	started, stopped := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
		close(started)
		<-req.Context().Done()
		close(stopped)
	}))
	defer server.Close()
	cfg := config.Default()
	cfg.CheckIPv6, cfg.RouteCheck, cfg.DNSCheck = false, false, "off"
	cfg.IPServices = []string{server.URL}
	r := NewRunner(t.Context(), cfg, false)
	cancel := r.probe(1, cfg)
	defer cancel()
	ctx, stopWaiting := context.WithTimeout(t.Context(), time.Second*2)
	defer stopWaiting()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("local IP check did not start")
	}
	cancel()
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("local IP check still running after cancellation")
	}
}
