package regional

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
)

func nativeHappAvailable(starter string) bool {
	flags, ok := sandboxieKernelFeatures(starter)
	required := uint32(sandboxieFeatureWFP | sandboxieFeatureNetProxy | sandboxieFeatureCertified)
	return ok && flags&required == required && windowsServiceState("BFE") == "running"
}

func (h *HappSandboxes) Launch(lifetime, request context.Context, target, proxy, expectedExit, blockedIPs string) (NativeResult, error) {
	if h.active.Add(1) > 8 {
		h.active.Add(-1)
		return NativeResult{}, ErrSandboxHappLimit
	}
	handedOff := false
	defer func() {
		if !handedOff {
			h.active.Add(-1)
		}
	}()
	id := strings.ReplaceAll(newUUID(), "-", "")
	box := "KarnizeH_" + id[:20]
	args, err := NativeArgs(target, box)
	if err != nil {
		return NativeResult{}, err
	}
	target = args[1]
	if info, err := os.Stat(target); err != nil || !info.Mode().IsRegular() {
		return NativeResult{}, errors.New("EXE file was not found")
	}
	upstream, err := config.ParseHappProxy(proxy)
	if err != nil || upstream == nil || upstream.Scheme != "socks5" {
		return NativeResult{}, errors.New("native_happ_socks_required")
	}
	expected, err := parseExpectedExit(expectedExit)
	if err != nil {
		return NativeResult{}, err
	}
	rules, err := parseBlockedDestinations(blockedIPs)
	if err != nil {
		return NativeResult{}, err
	}
	starter, err := sandboxieStarter()
	if err != nil || !nativeHappAvailable(starter) || sandboxieServiceState() != "running" {
		return NativeResult{}, ErrSandboxHappFeatures
	}
	ini := sandboxieIni(starter)
	if ini == "" {
		return NativeResult{}, ErrSandboxTool
	}
	auth := socksCredentials{login: "karnize", password: newUUID()}
	connect, err := makeSOCKSConnection(upstream.Host, rules, &auth)
	if err != nil {
		return NativeResult{}, err
	}

	var armPolicy atomic.Bool
	var policy []sandboxSetting
	checkPolicy := func() error {
		if !nativeHappAvailable(starter) {
			return ErrSandboxHappFeatures
		}
		return verifyEffectiveSandbox(starter, box, policy, ErrSandboxHappPolicy)
	}
	gate, err := startProxyGate(lifetime, upstream, expected,
		func(ctx context.Context, endpoint *url.URL, timeout time.Duration) (netwatch.IPResult, error) {
			if armPolicy.Load() {
				if err := checkPolicy(); err != nil {
					return netwatch.IPResult{}, err
				}
			}
			return netwatch.HappIP(ctx, endpoint, timeout)
		}, connect)
	if err != nil {
		return NativeResult{}, err
	}
	defer func() {
		if !handedOff {
			gate.close()
		}
	}()

	port := uint16(gate.listener.Addr().(*net.TCPAddr).Port)
	policy = happSandboxSettings(port, auth)
	run := sandboxIniCommand(ini)
	provisionContext, cancel := context.WithTimeout(request, 15*time.Second)
	defer cancel()
	if err := provisionSandboxSettings(provisionContext, box, policy, run, checkPolicy); err != nil {
		disableHappSandbox(starter, box, policy, run)
		return NativeResult{}, err
	}
	armPolicy.Store(true)
	result, err := confirmedNativeLaunch(request, target, box, func(_ context.Context, path, selected string) error {
		if selected != box || !strings.EqualFold(path, starter) {
			return ErrSandboxHappPolicy
		}
		return checkPolicy()
	})
	if err != nil {
		disableHappSandbox(starter, box, policy, run)
		return NativeResult{}, err
	}
	handedOff = true
	h.setGate(HappSession{Box: box, App: filepath.Base(target), PID: result.PID, ExpectedIP: expected.String()}, gate)
	go h.watchHappSandbox(gate, starter, box, policy, run)
	return result, nil
}

func (h *HappSandboxes) watchHappSandbox(gate *webGate, starter, box string, policy []sandboxSetting, run sandboxCommand) {
	defer h.active.Add(-1)
	defer h.setGate(HappSession{Box: box}, nil)
	defer disableHappSandbox(starter, box, policy, run)
	defer gate.close()
	timer := time.NewTicker(5 * time.Second)
	defer timer.Stop()
	empty, failures := 0, 0
	for {
		select {
		case <-gate.ctx.Done():
			return
		case <-timer.C:
			pids, err := sandboxPIDs(gate.ctx, starter, box)
			if err != nil {
				failures++
				if failures >= 3 {
					return
				}
				continue
			}
			failures = 0
			if len(pids) != 0 {
				empty = 0
			} else {
				empty++
				if empty >= 3 {
					return
				}
			}
		}
	}
}

func disableHappSandbox(starter, box string, policy []sandboxSetting, run sandboxCommand) {
	// The unique proxy credential is an ownership marker. Changes to other
	// settings must not prevent disabling an owned sandbox on shutdown.
	for _, setting := range policy {
		if setting.key != "NetworkUseProxy" {
			continue
		}
		if verifyEffectiveSandbox(starter, box, []sandboxSetting{setting}, ErrSandboxHappPolicy) == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_, _ = run(ctx, "set", box, "Enabled", "n")
		}
		return
	}
}
