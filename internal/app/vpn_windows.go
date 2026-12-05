package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// Read only the chosen phone book. The profile name is data, never PowerShell source.
func vpnStatus(ctx context.Context, system, profile string, all bool) string {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	script := `$ErrorActionPreference='Stop'; $p=Get-VpnConnection -AllUserConnection:($env:KARNIZE_VPN_SCOPE -eq 'all') | Where-Object Name -eq $env:KARNIZE_VPN_NAME; if($null -eq $p){'missing'}else{$p.ConnectionStatus.ToString()}`
	cmd := hidden(exec.CommandContext(ctx, filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script))
	scope := "user"
	if all {
		scope = "all"
	}
	cmd.Env = append(os.Environ(), "KARNIZE_VPN_NAME="+profile, "KARNIZE_VPN_SCOPE="+scope)
	out, err := cmd.Output()
	if err == nil {
		status := strings.ToLower(strings.TrimSpace(string(out)))
		switch status {
		case "connected", "disconnected", "connecting", "disconnecting", "missing":
			return status
		}
	}
	return "unknown"
}

// Windows signals this auto-reset event on RAS connect and disconnect.
func vpnChangeEvent() windows.Handle {
	notify := windows.NewLazySystemDLL("rasapi32.dll").NewProc("RasConnectionNotificationW")
	if notify.Find() != nil {
		return 0
	}
	event, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return 0
	}
	const connectionAndDisconnection = 3
	code, _, _ := notify.Call(^uintptr(0), uintptr(event), connectionAndDisconnection)
	if code != 0 {
		windows.CloseHandle(event)
		return 0
	}
	return event
}

func (r *Runner) watchWindowsVPN() {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		Logf("Windows VPN: %v", err)
		return
	}
	event := vpnChangeEvent()
	if event != 0 {
		defer windows.CloseHandle(event)
	}
	startup := true
	var prev string
	var prevAll bool
	var checked time.Time
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		name, all, auto, interval := r.G.VPNSettings()
		changed := false
		if event != 0 {
			result, err := windows.WaitForSingleObject(event, 0)
			changed = err == nil && result == windows.WAIT_OBJECT_0
		}
		if name != "" && (changed || name != prev || all != prevAll || time.Since(checked) >= time.Duration(interval)*time.Second) {
			status := vpnStatus(r.ctx, system, name, all)
			current, scope, enabled, _ := r.G.VPNSettings()
			if startup && auto && enabled && current == name && scope == all && status == "disconnected" {
				r.G.SetVPNStatus(name, all, "connecting")
				root := os.Getenv("APPDATA")
				if all {
					root = os.Getenv("ProgramData")
				}
				ctx, cancel := context.WithTimeout(r.ctx, 60*time.Second)
				err := hidden(exec.CommandContext(ctx, filepath.Join(system, "rasdial.exe"), name, "/phonebook:"+filepath.Join(root, "Microsoft", "Network", "Connections", "Pbk", "rasphone.pbk"))).Run()
				cancel()
				if err != nil {
					status = "failed"
					Logf("Windows VPN rasdial: %v", err)
				} else {
					status = vpnStatus(r.ctx, system, name, all)
				}
			}
			r.G.SetVPNStatus(name, all, status)
			checked = time.Now()
		}
		startup = false
		prev, prevAll = name, all
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
