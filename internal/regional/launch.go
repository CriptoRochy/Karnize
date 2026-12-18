package regional

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
)

type LaunchResult struct {
	HTTPStatus int      `json:"httpStatus,omitempty"`
	Observed   *Profile `json:"observed,omitempty"`
	Error      string   `json:"error,omitempty"`
}

type Browser struct {
	mu     sync.Mutex
	active bool
	gate   *webGate
}

// NetworkStatus reports the state of the relay for the current Edge session.
func (b *Browser) NetworkStatus() string {
	b.mu.Lock()
	gate := b.gate
	b.mu.Unlock()
	if gate == nil {
		return ""
	}
	status, _ := gate.status()
	if status == "closed" {
		return ""
	}
	return status
}

func (b *Browser) Launch(lifetime context.Context, directory, target, proxy, expectedExit, blockedIPs string, p Profile) (LaunchResult, error) {
	if runtime.GOOS != "windows" {
		return LaunchResult{}, errors.New("regional launch is available on Windows")
	}
	if err := WebURL(target); err != nil {
		return LaunchResult{}, err
	}
	u, err := config.ParseHappProxy(proxy)
	if err != nil || u == nil {
		return LaunchResult{}, errors.New("configure the local Happ proxy in Karnize settings")
	}
	rules, err := parseBlockedDestinations(blockedIPs)
	if err != nil {
		return LaunchResult{}, err
	}
	var connect proxyConnection
	if len(rules) != 0 {
		if u.Scheme != "socks5" || expectedExit == "" {
			return LaunchResult{}, errors.New("destination IP filtering requires Happ SOCKS5 and an allowed public exit IP")
		}
		connect, err = filteredSOCKSConnection(u.Host, rules)
		if err != nil {
			return LaunchResult{}, err
		}
	}
	var expected netip.Addr
	if expectedExit != "" {
		expected, err = parseExpectedExit(expectedExit)
		if err != nil {
			return LaunchResult{}, err
		}
	} else {
		conn, err := net.DialTimeout("tcp", u.Host, 2*time.Second)
		if err != nil {
			return LaunchResult{}, errors.New("Happ proxy is unavailable")
		}
		conn.Close()
	}

	exe, err := os.Executable()
	if err != nil {
		return LaunchResult{}, err
	}
	launcher := filepath.Join(filepath.Dir(exe), "regional", "launcher.mjs")
	if _, err := os.Stat(launcher); err != nil {
		return LaunchResult{}, errors.New("regional browser files are missing beside Karnize")
	}
	for _, pkg := range []string{"playwright", "playwright-core"} {
		if _, err := os.Stat(filepath.Join(filepath.Dir(launcher), "node_modules", pkg, "package.json")); err != nil {
			return LaunchResult{}, errors.New("regional browser dependencies are missing; reinstall Karnize with the Windows installer")
		}
	}
	node, err := exec.LookPath("node.exe")
	if err != nil {
		return LaunchResult{}, errors.New("install Node.js and add it to PATH")
	}
	p = p.canonical()
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return LaunchResult{}, err
	}

	b.mu.Lock()
	if b.active {
		b.mu.Unlock()
		return LaunchResult{}, errors.New("close the open regional browser before launching again")
	}
	b.active = true
	b.mu.Unlock()
	reset := func() {
		b.mu.Lock()
		b.active = false
		b.gate = nil
		b.mu.Unlock()
	}
	ctx, cancel := context.WithCancel(lifetime)
	endpoint := u.String()
	if expected.IsValid() {
		gate, err := startProxyGate(ctx, u, expected, func(ctx context.Context, proxy *url.URL, timeout time.Duration) (netwatch.IPResult, error) {
			return netwatch.HappIPForFamily(ctx, proxy, timeout, expected.Is6())
		}, connect)
		if err != nil {
			cancel()
			reset()
			return LaunchResult{}, err
		}
		b.mu.Lock()
		b.gate = gate
		b.mu.Unlock()
		endpoint = gate.endpoint()
	}
	input, err := json.Marshal(map[string]any{"directory": directory, "target": target, "proxy": endpoint, "profile": p})
	if err != nil {
		cancel()
		reset()
		return LaunchResult{}, err
	}
	cmd := exec.CommandContext(ctx, node, launcher)
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		cancel()
		reset()
		return LaunchResult{}, err
	}
	results := make(chan LaunchResult, 1)
	go func() {
		defer reset()
		defer cancel()
		scanner := bufio.NewScanner(output)
		var result LaunchResult
		if !scanner.Scan() || json.Unmarshal(scanner.Bytes(), &result) != nil {
			result.Error = "The browser launcher did not respond. Check the installed Node.js and Edge."
		}
		results <- result
		_ = output.Close()
		_ = cmd.Wait()
	}()
	timer := time.NewTimer(35 * time.Second)
	defer timer.Stop()
	select {
	case result := <-results:
		if result.Error != "" {
			return LaunchResult{}, errors.New(result.Error)
		}
		if result.Observed == nil {
			return LaunchResult{}, errors.New("browser returned no regional diagnostics")
		}
		return result, nil
	case <-timer.C:
		cancel()
		return LaunchResult{}, errors.New("regional browser startup timed out")
	case <-lifetime.Done():
		return LaunchResult{}, lifetime.Err()
	}
}

func LaunchNative(target, box string) error {
	if runtime.GOOS != "windows" {
		return errors.New("Sandboxie launch is available on Windows")
	}
	starter, err := sandboxieStarter()
	if err != nil {
		return err
	}
	return launchNative(context.Background(), starter, target, box)
}

func launchNative(parent context.Context, starter, target, box string) error {
	args, err := NativeArgs(target, box)
	if err != nil {
		return err
	}
	target = args[1]
	info, err := os.Stat(target)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("EXE file was not found")
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, starter, args...)
	cmd.Dir = filepath.Dir(target)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Sandboxie did not accept launch: %w", err)
	}
	return nil
}

type NativeResult struct {
	started           time.Time
	Box               string `json:"box"`
	Status            string `json:"status"`
	PID               uint32 `json:"pid,omitempty"`
	ConfirmationIssue string `json:"confirmationIssue,omitempty"`
}
