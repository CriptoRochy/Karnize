package regional

import (
	"os"
	"strings"

	"github.com/CriptoRochy/Karnize/internal/procs"
	"golang.org/x/sys/windows/registry"
)

// DiscoverApplications only uses registered executable paths. The caller still
// has to select a sandbox and save or launch the entry explicitly.
func DiscoverApplications() []Application {
	candidates := []Application{
		{Name: "Google Chrome", Path: "chrome.exe"},
		{Name: "Microsoft Edge", Path: "msedge.exe"},
		{Name: "Mozilla Firefox", Path: "firefox.exe"},
	}
	for _, preset := range procs.Presets {
		for _, name := range preset.Windows.Names {
			if strings.ContainsAny(name, `\/:*?"<>|`) {
				continue
			}
			if !strings.HasSuffix(strings.ToLower(name), ".exe") {
				name += ".exe"
			}
			candidates = append(candidates, Application{Name: preset.Name, Path: name})
		}
	}
	found := []Application{}
	seen := map[string]bool{}
	for _, entry := range candidates {
		key := `Software\Microsoft\Windows\CurrentVersion\App Paths\` + entry.Path
		for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
			rk, err := registry.OpenKey(root, key, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			value, kind, err := rk.GetStringValue("")
			rk.Close()
			if err != nil {
				continue
			}
			if kind == registry.EXPAND_SZ {
				value, err = registry.ExpandString(value)
				if err != nil {
					continue
				}
			}
			args, err := NativeArgs(value, "Karnize")
			if err != nil {
				continue
			}
			path := args[1]
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			id := strings.ToLower(path)
			if !seen[id] {
				seen[id] = true
				found = append(found, Application{Name: entry.Name, Path: path})
			}
		}
	}
	return found
}
