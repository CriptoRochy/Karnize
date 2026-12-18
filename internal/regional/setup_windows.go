package regional

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const sandboxieService = "SbieSvc"

func sandboxieStarter() (string, error) {
	dirs := []string{registeredSandboxieDirectory()}
	for _, base := range []string{os.Getenv("ProgramW6432"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if base != "" {
			dirs = append(dirs, filepath.Join(base, "Sandboxie-Plus"), filepath.Join(base, "Sandboxie"))
		}
	}
	for _, dir := range dirs {
		if !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\`) {
			continue
		}
		starter := filepath.Join(dir, "Start.exe")
		if info, err := os.Stat(starter); err == nil && info.Mode().IsRegular() {
			return starter, nil
		}
	}
	return "", errors.New("Sandboxie Start.exe was not found")
}

// ImagePath is the installed Windows service's machine-wide configuration.
func registeredSandboxieDirectory() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+sandboxieService, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	value, kind, err := key.GetStringValue("ImagePath")
	if err != nil {
		return ""
	}
	if kind == registry.EXPAND_SZ {
		value, err = registry.ExpandString(value)
		if err != nil {
			return ""
		}
	}
	// SCM permits unquoted paths containing spaces. For that format only
	// accept a complete absolute path ending in the exact service binary name.
	raw := strings.TrimSpace(value)
	if !strings.HasPrefix(raw, `"`) && filepath.IsAbs(raw) && strings.EqualFold(filepath.Base(raw), "SbieSvc.exe") {
		return filepath.Dir(raw)
	}
	args, err := windows.DecomposeCommandLine(raw)
	if err != nil || len(args) == 0 || !filepath.IsAbs(args[0]) || !strings.EqualFold(filepath.Base(args[0]), "SbieSvc.exe") {
		return ""
	}
	return filepath.Dir(args[0])
}

func sandboxieSetup() SetupStatus {
	status := SetupStatus{SandboxieService: sandboxieServiceState(), SandboxieBoxes: []string{}}
	starter, err := sandboxieStarter()
	if err != nil {
		return status
	}
	status.SandboxieFound = true
	status.WindowsFiltering = windowsServiceState("BFE")
	flags, issue := sandboxieKernelFeatures(starter)
	status.SandboxieDriverIssue = issue
	status.SandboxieWFPReported = flags&sandboxieFeatureWFP != 0
	status.SandboxieProxyReported = flags&sandboxieFeatureNetProxy != 0
	status.SandboxieWFP = status.SandboxieWFPReported && status.WindowsFiltering == "running"
	status.SandboxieInterception = status.SandboxieProxyReported && flags&sandboxieFeatureCertified != 0
	ini := sandboxieIni(starter)
	status.SandboxieCanCreate = status.SandboxieService == "running" && ini != ""
	if status.SandboxieCanCreate && issue == "" && !status.SandboxieWFPReported {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if output, err := sandboxIniCommand(ini)(ctx, "query", "GlobalSettings", "NetworkEnableWFP"); err == nil {
			switch strings.ToLower(strings.TrimSpace(string(output))) {
			case "y":
				status.SandboxieWFPSetting = "enabled"
			case "", "n":
				status.SandboxieWFPSetting = "disabled"
			}
		}
	}
	boxes, err := listSandboxes(starter)
	if err != nil {
		status.SandboxieError = err.Error()
	} else {
		status.SandboxieBoxes = boxes
	}
	return status
}

func sandboxieServiceState() string { return windowsServiceState(sandboxieService) }

func windowsServiceState(serviceName string) string {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(manager)
	name, _ := windows.UTF16PtrFromString(serviceName)
	service, err := windows.OpenService(manager, name, windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return "missing"
	}
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(service)
	var status windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(service, &status); err != nil {
		return "unknown"
	}
	switch status.CurrentState {
	case windows.SERVICE_RUNNING:
		return "running"
	case windows.SERVICE_STOPPED:
		return "stopped"
	default:
		return "transitioning"
	}
}
