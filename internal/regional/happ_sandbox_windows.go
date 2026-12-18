package regional

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
)

func nativeHappAvailable(starter string) bool {
	flags, issue := sandboxieKernelFeatures(starter)
	required := uint32(sandboxieFeatureWFP | sandboxieFeatureNetProxy | sandboxieFeatureCertified)
	return issue == "" && flags&required == required && windowsServiceState("BFE") == "running"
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
			return netwatch.HappIPForFamily(ctx, endpoint, timeout, expected.Is6())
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
	launch := func(ctx context.Context) (NativeResult, error) {
		return confirmedNativeLaunch(ctx, target, box, func(_ context.Context, path, selected string) error {
			if selected != box || !strings.EqualFold(path, starter) {
				return ErrSandboxHappPolicy
			}
			return checkPolicy()
		})
	}
	result, err := launch(request)
	if err != nil {
		disableHappSandbox(starter, box, policy, run)
		return NativeResult{}, err
	}

	var lifecyclePolicy []sandboxSetting
	for _, setting := range policy {
		switch setting.key {
		case "NetworkUseProxy", "AutoDelete", "AutoRemove":
			lifecyclePolicy = append(lifecyclePolicy, setting)
		}
	}
	verifyLifecycle := func() error {
		return verifyEffectiveSandbox(starter, box, lifecyclePolicy, ErrSandboxHappPolicy)
	}
	entry := &happSessionEntry{
		session: HappSession{Box: box, App: filepath.Base(target), PID: result.PID, ExpectedIP: expected.String()},
		gate:    gate,
		verify:  verifyLifecycle,
		stop: func(ctx context.Context) error {
			// A second ownership check immediately before the scoped command
			// keeps these controls limited to the sandbox we provisioned.
			if err := verifyLifecycle(); err != nil {
				return err
			}
			return terminateHappSandbox(ctx, starter, box)
		},
		launch: launch,
	}
	handedOff = true
	h.register(box, entry)
	go h.watchHappSandbox(entry, starter, box, policy, run)
	return result, nil
}

func terminateHappSandbox(parent context.Context, starter, box string) error {
	if !boxName.MatchString(box) || !strings.HasPrefix(box, "KarnizeH_") {
		return ErrSandboxHappPolicy
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, starter, "/box:"+box, "/terminate")
	cmd.Dir = filepath.Dir(starter)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Run(); err != nil {
		return ErrHappStopUnconfirmed
	}
	// Start.exe can return zero before all processes have exited.
	for ctx.Err() == nil {
		pids, err := sandboxPIDs(ctx, starter, box)
		if err == nil && len(pids) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(150 * time.Millisecond):
		}
	}
	return ErrHappStopUnconfirmed
}

func (h *HappSandboxes) watchHappSandbox(entry *happSessionEntry, starter, box string, policy []sandboxSetting, run sandboxCommand) {
	gate := entry.gate
	defer h.active.Add(-1)
	defer h.register(box, nil)
	defer func() {
		entry.op.Lock()
		defer entry.op.Unlock()
		gate.close()
		disableHappSandbox(starter, box, policy, run)
	}()
	timer := time.NewTicker(5 * time.Second)
	defer timer.Stop()
	empty, failures := 0, 0
	for {
		select {
		case <-gate.ctx.Done():
			return
		case <-timer.C:
			if !entry.op.TryLock() {
				empty, failures = 0, 0
				continue
			}
			pids, err := sandboxPIDs(gate.ctx, starter, box)
			switch {
			case err != nil:
				failures++
			case len(pids) != 0:
				empty, failures = 0, 0
			default:
				empty++
				failures = 0
			}
			if empty >= 3 || failures >= 3 {
				gate.close()
				entry.op.Unlock()
				return
			}
			entry.op.Unlock()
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
