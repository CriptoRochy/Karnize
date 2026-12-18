package regional

import (
	"os"
	"os/exec"
	"path/filepath"
)

type SetupStatus struct {
	SandboxieInterception  bool     `json:"sandboxieInterception"`
	SandboxieWFP           bool     `json:"sandboxieWFP"`
	WindowsFiltering       string   `json:"windowsFiltering,omitempty"`
	SandboxieDriverIssue   string   `json:"sandboxieDriverIssue,omitempty"`
	SandboxieWFPReported   bool     `json:"sandboxieWFPReported"`
	SandboxieWFPSetting    string   `json:"sandboxieWFPSetting,omitempty"`
	SandboxieProxyReported bool     `json:"sandboxieProxyReported"`
	SandboxieCanCreate     bool     `json:"sandboxieCanCreate"`
	SandboxieFound         bool     `json:"sandboxieFound"`
	SandboxieService       string   `json:"sandboxieService"`
	SandboxieBoxes         []string `json:"sandboxieBoxes"`
	SandboxieError         string   `json:"sandboxieError,omitempty"`
	NodeAvailable          bool     `json:"nodeAvailable"`
	BrowserFiles           bool     `json:"browserFiles"`
}

func RegionalSetup() SetupStatus {
	status := sandboxieSetup()
	_, err := exec.LookPath("node.exe")
	status.NodeAvailable = err == nil
	exe, err := os.Executable()
	if err != nil {
		return status
	}
	dir := filepath.Join(filepath.Dir(exe), "regional")
	status.BrowserFiles = true
	for _, name := range []string{
		"launcher.mjs",
		filepath.Join("node_modules", "playwright", "package.json"),
		filepath.Join("node_modules", "playwright-core", "package.json"),
	} {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || !info.Mode().IsRegular() {
			status.BrowserFiles = false
			break
		}
	}
	return status
}
