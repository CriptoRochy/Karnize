package regional

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Sandboxie driver protocol API_QUERY_DRIVER_INFO, class 0, as defined in
// Sandboxie/core/drv/api_defs.h and used by Sandboxie Plus GetFeatureFlags.
const (
	sandboxieQueryDriverInfo = 0x12340044
	sandboxieFeatureWFP      = 0x01
	sandboxieFeatureNetProxy = 0x100
)

func sandboxieKernelFeatures(starter string) (uint32, bool) {
	name := filepath.Join(filepath.Dir(starter), "SbieDll.dll")
	handle, err := windows.LoadLibraryEx(name, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return 0, false
	}
	defer windows.FreeLibrary(handle)
	dll := &windows.DLL{Name: "SbieDll.dll", Handle: handle}
	ioctl, err := dll.FindProc("SbieApi_Ioctl")
	if err != nil {
		return 0, false
	}
	var flags uint32
	var args [8]uint64
	var pin runtime.Pinner
	pin.Pin(&flags)
	pin.Pin(&args)
	defer pin.Unpin()
	args = [8]uint64{sandboxieQueryDriverInfo, 0, uint64(uintptr(unsafe.Pointer(&flags))), 4}
	status, _, _ := ioctl.Call(uintptr(unsafe.Pointer(&args[0])))
	return flags, uint32(status) == 0
}

func sandboxieWFPReady(starter string) bool {
	flags, ok := sandboxieKernelFeatures(starter)
	return ok && flags&sandboxieFeatureWFP != 0 && windowsServiceState("BFE") == "running"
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
	name := filepath.Join(filepath.Dir(starter), "SbieDll.dll")
	handle, err := windows.LoadLibraryEx(name, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return ErrSandboxOffline
	}
	defer windows.FreeLibrary(handle)
	dll := &windows.DLL{Name: "SbieDll.dll", Handle: handle}
	query, err := dll.FindProc("SbieApi_QueryConf")
	if err != nil {
		return ErrSandboxOffline
	}
	section, err := windows.UTF16PtrFromString(box)
	if err != nil {
		return ErrSandboxOffline
	}
	for _, setting := range sandboxOfflineSettings {
		key, _ := windows.UTF16PtrFromString(setting.key)
		foundEnd := false
		for i := 0; i < 32; i++ {
			var value [1024]uint16
			status, _, _ := query.Call(uintptr(unsafe.Pointer(section)), uintptr(unsafe.Pointer(key)), uintptr(i),
				uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)*2))
			switch uint32(status) {
			case uint32(windows.STATUS_RESOURCE_NAME_NOT_FOUND):
				foundEnd = i > 0
			case 0:
				if !strings.EqualFold(strings.TrimSpace(windows.UTF16ToString(value[:])), setting.value) {
					return ErrSandboxOffline
				}
				continue
			}
			break
		}
		if !foundEnd {
			return ErrSandboxOffline
		}
	}
	return nil
}
