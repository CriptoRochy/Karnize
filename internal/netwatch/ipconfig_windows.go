package netwatch

import (
	"context"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// WatchIPConfig requests a fresh external check on local address changes.
// A failed or timed-out command leaves the previous observation intact.
func WatchIPConfig(ctx context.Context, changed func()) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return
	}
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		var previous string
		var initialized bool
		for ctx.Err() == nil {
			probe, cancel := context.WithTimeout(ctx, 3*time.Second)
			cmd := exec.CommandContext(probe, filepath.Join(dir, "ipconfig.exe"))
			cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
			output, err := cmd.Output()
			cancel()
			if err == nil && len(output) > 0 {
				state := ipconfigState(string(output))
				if initialized && state != previous {
					changed()
				}
				previous, initialized = state, true
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}
