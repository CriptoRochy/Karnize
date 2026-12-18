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

func CreateSandbox(parent context.Context, name string) error {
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
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	defer cancel()
	return createSandboxSection(ctx, name, func(ctx context.Context, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, ini, args...)
		cmd.Dir = filepath.Dir(ini)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		return cmd.Output()
	})
}
