package regional

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

var sandboxCreationMu sync.Mutex

func sandboxieIni(starter string) string {
	name := filepath.Join(filepath.Dir(starter), "SbieIni.exe")
	if info, err := os.Stat(name); err == nil && info.Mode().IsRegular() {
		return name
	}
	return ""
}

func CreateSandbox(parent context.Context, name string, offline bool) error {
	if !validNewSandboxName(name) {
		return ErrSandboxName
	}
	sandboxCreationMu.Lock()
	defer sandboxCreationMu.Unlock()
	starter, err := sandboxieStarter()
	if err != nil || sandboxieServiceState() != "running" {
		return ErrSandboxTool
	}
	ini := sandboxieIni(starter)
	if ini == "" {
		return ErrSandboxTool
	}
	if offline && !sandboxieWFPReady(starter) {
		return ErrSandboxWFP
	}
	ctx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	return provisionSandbox(ctx, name, offline, sandboxIniCommand(ini), func() error {
		return verifyEffectiveOffline(starter, name)
	})
}

func sandboxIniCommand(ini string) sandboxCommand {
	return func(ctx context.Context, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, ini, args...)
		cmd.Dir = filepath.Dir(ini)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		return cmd.Output()
	}
}
