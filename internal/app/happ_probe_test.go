package app

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
)

func TestManualHappProbeRunsBeforeNextInterval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := config.Default()
	cfg.HappProxy = "http://127.0.0.1:8080"
	runner := NewRunner(ctx, cfg, false)
	runner.probeHapp = func(_ context.Context, endpoint *url.URL, _ time.Duration) (netwatch.IPResult, error) {
		return netwatch.IPResult{IP: "203.0.113.1"}, nil
	}
	go runner.watchHapp()
	for range 2 {
		runner.CheckHapp()
		select {
		case result := <-runner.happResults:
			if result.proxy != cfg.HappProxy || len(result.ips) != 1 {
				t.Fatalf("invalid result: %+v", result)
			}
		case <-time.After(750 * time.Millisecond):
			t.Fatal("manual probe waited for scheduler")
		}
	}
}
