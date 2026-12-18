package regional

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	sandboxieFeatureWFP       = 0x01
	sandboxieFeatureNetProxy  = 0x100
	sandboxieFeatureCertified = 0x80000000
)

func sandboxieKernelFeatures(starter string) (uint32, string) {
	name := filepath.Join(filepath.Dir(starter), "SbieDll.dll")
	handle, err := windows.LoadLibraryEx(name, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		if errors.Is(err, windows.ERROR_BAD_EXE_FORMAT) || errors.Is(err, windows.ERROR_EXE_MACHINE_TYPE_MISMATCH) {
			return 0, "dll_incompatible"
		}
		return 0, "dll_load_failed"
	}
	defer windows.FreeLibrary(handle)
	dll := &windows.DLL{Name: "SbieDll.dll", Handle: handle}
	query, err := dll.FindProc("SbieApi_QueryDrvInfo")
	if err != nil {
		return 0, "driver_api_unavailable"
	}
	// Sandboxie Plus GetFeatureFlags queries information class 0 into a ULONG.
	var flags uint32
	status, _, _ := query.Call(0, uintptr(unsafe.Pointer(&flags)), unsafe.Sizeof(flags))
	runtime.KeepAlive(&flags)
	if uint32(status) != 0 {
		if uint32(status) == uint32(windows.STATUS_ACCESS_DENIED) {
			return 0, "driver_access_denied"
		}
		return 0, "driver_query_failed"
	}
	return flags, ""
}

func sandboxieWFPReady(starter string) bool {
	flags, issue := sandboxieKernelFeatures(starter)
	return issue == "" && flags&sandboxieFeatureWFP != 0 && windowsServiceState("BFE") == "running"
}

func ConfirmedOfflineLaunch(parent context.Context, target, box string) (NativeResult, error) {
	return confirmedNativeLaunch(parent, target, box, func(ctx context.Context, starter, selected string) error {
		ini := sandboxieIni(starter)
		if ini == "" || !sandboxieWFPReady(starter) {
			return ErrSandboxWFP
		}
		if err := verifySandboxOffline(ctx, selected, sandboxIniCommand(ini)); err != nil {
			return err
		}
		return verifyEffectiveOffline(starter, selected)
	})
}

// Query the effective configuration with templates included, unlike SbieIni's
// direct-setting query. Reject conflicting or per-image overrides.
func verifyEffectiveOffline(starter, box string) error {
	return verifyEffectiveSandbox(starter, box, sandboxOfflineSettings, ErrSandboxOffline)
}

func verifyEffectiveSandbox(starter, box string, settings []sandboxSetting, failure error) error {
	name := filepath.Join(filepath.Dir(starter), "SbieDll.dll")
	handle, err := windows.LoadLibraryEx(name, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return failure
	}
	defer windows.FreeLibrary(handle)
	dll := &windows.DLL{Name: "SbieDll.dll", Handle: handle}
	query, err := dll.FindProc("SbieApi_QueryConf")
	if err != nil {
		return failure
	}
	section, err := windows.UTF16PtrFromString(box)
	if err != nil {
		return failure
	}

	expected := make(map[string]map[string]int)
	for _, setting := range settings {
		if expected[setting.key] == nil {
			expected[setting.key] = make(map[string]int)
		}
		expected[setting.key][strings.ToLower(setting.value)]++
	}
	for name, values := range expected {
		key, _ := windows.UTF16PtrFromString(name)
		for index := 0; ; index++ {
			if index > 32 {
				return failure
			}
			var value [1024]uint16
			status, _, _ := query.Call(uintptr(unsafe.Pointer(section)), uintptr(unsafe.Pointer(key)), uintptr(index),
				uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)*2))
			if uint32(status) == uint32(windows.STATUS_RESOURCE_NAME_NOT_FOUND) {
				for _, count := range values {
					if count != 0 {
						return failure
					}
				}
				break
			}
			got := strings.ToLower(strings.TrimSpace(windows.UTF16ToString(value[:])))
			if uint32(status) != 0 || values[got] == 0 {
				return failure
			}
			values[got]--
		}
	}
	return nil
}
