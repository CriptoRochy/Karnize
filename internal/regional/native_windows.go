package regional

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type openFileName struct {
	size                         uint32
	owner, instance              windows.Handle
	filter, customFilter         *uint16
	maxCustomFilter, filterIndex uint32
	file                         *uint16
	maxFile                      uint32
	fileTitle                    *uint16
	maxFileTitle                 uint32
	initialDir, title            *uint16
	flags                        uint32
	fileOffset, extensionOffset  uint16
	defaultExtension             *uint16
	data, hook                   uintptr
	templateName                 *uint16
	reserved                     uintptr
	reservedFlags, extendedFlags uint32
}

var pickerMu sync.Mutex

func PickExecutable() (string, error) {
	if !pickerMu.TryLock() {
		return "", errors.New("the file dialog is already open")
	}
	defer pickerMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	pick := dll.NewProc("GetOpenFileNameW")
	errorCode := dll.NewProc("CommDlgExtendedError")
	filter := []uint16{'E', 'X', 'E', 0, '*', '.', 'e', 'x', 'e', 0, 0}
	file := make([]uint16, 32768)
	dialog := openFileName{filter: &filter[0], file: &file[0], maxFile: uint32(len(file)),
		flags: 0x00080000 | 0x00001000 | 0x00000800 | 0x00000008 | 0x02000000}
	dialog.size = uint32(unsafe.Sizeof(dialog))
	if result, _, _ := pick.Call(uintptr(unsafe.Pointer(&dialog))); result == 0 {
		if code, _, _ := errorCode.Call(); code != 0 {
			return "", fmt.Errorf("file dialog failed (0x%x)", code)
		}
		return "", nil
	}
	target := windows.UTF16ToString(file)
	if _, err := NativeArgs(target, "DefaultBox"); err != nil {
		return "", err
	}
	return target, nil
}

func ListSandboxes() ([]string, error) {
	starter, err := sandboxieStarter()
	if err != nil {
		return nil, err
	}
	return listSandboxes(starter)
}

func listSandboxes(starter string) ([]string, error) {
	name := filepath.Join(filepath.Dir(starter), "SbieDll.dll")
	handle, err := windows.LoadLibraryEx(name, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil, fmt.Errorf("could not load Sandboxie API: %w", err)
	}
	defer windows.FreeLibrary(handle)
	library := &windows.DLL{Name: "SbieDll.dll", Handle: handle}
	enumerate, err := library.FindProc("SbieApi_EnumBoxes")
	if err != nil {
		return nil, err
	}
	index := int32(-1)
	boxes := []string{}
	for range 4096 {
		var name [128]uint16
		next, _, _ := enumerate.Call(uintptr(uint32(index)), uintptr(unsafe.Pointer(&name[0])))
		if int32(next) < 0 {
			return boxes, nil
		}
		if int32(next) <= index {
			return nil, errors.New("Sandboxie returned an invalid enumeration index")
		}
		index = int32(next)
		if box := windows.UTF16ToString(name[:]); boxName.MatchString(box) {
			boxes = append(boxes, box)
		}
	}
	return nil, errors.New("Sandboxie returned too many entries")
}

func sandboxPIDs(ctx context.Context, starter, box string) (map[uint32]bool, error) {
	query, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	output, err := exec.CommandContext(query, starter, "/box:"+box, "/listpids").Output()
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(string(output))
	if len(fields) == 0 {
		return nil, errors.New("Sandboxie did not return process IDs")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n != len(fields)-1 {
		return nil, errors.New("Sandboxie returned an invalid process list")
	}
	pids := make(map[uint32]bool, n)
	for _, field := range fields[1:] {
		pid, err := strconv.ParseUint(field, 10, 32)
		if err != nil || pid == 0 {
			return nil, errors.New("Sandboxie returned an invalid process ID")
		}
		pids[uint32(pid)] = true
	}
	return pids, nil
}

func sandboxProcessPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	path := make([]uint16, 32768)
	size := uint32(len(path))
	if err := windows.QueryFullProcessImageName(h, 0, &path[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(path[:size])
}

func ConfirmedNativeLaunch(parent context.Context, target, box string) (NativeResult, error) {
	args, err := NativeArgs(target, box)
	if err != nil {
		return NativeResult{}, err
	}
	target = args[1]
	starter, err := sandboxieStarter()
	if err != nil {
		return NativeResult{}, err
	}
	boxes, err := listSandboxes(starter)
	if err != nil {
		return NativeResult{}, fmt.Errorf("cannot verify the selected sandbox: %w", err)
	}
	found := false
	for _, available := range boxes {
		if strings.EqualFold(available, box) {
			box, found = available, true
			break
		}
	}
	if !found {
		return NativeResult{}, errors.New("the selected sandbox is unavailable")
	}
	before, queryErr := sandboxPIDs(parent, starter, box)
	if err := launchNative(parent, starter, target, box); err != nil {
		return NativeResult{}, err
	}
	result := NativeResult{Box: box, Status: "unconfirmed"}
	if queryErr != nil {
		return result, nil
	}
	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		pids, err := sandboxPIDs(ctx, starter, box)
		if err != nil {
			return result, nil
		}
		var match uint32
		for pid := range pids {
			if !before[pid] && strings.EqualFold(filepath.Clean(target), sandboxProcessPath(pid)) {
				if match != 0 {
					return result, nil
				}
				match = pid
			}
		}
		if match != 0 {
			return NativeResult{Box: box, Status: "confirmed", PID: match}, nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(150 * time.Millisecond):
		}
	}
	return result, nil
}

func replaceProfileFile(source, target string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}
