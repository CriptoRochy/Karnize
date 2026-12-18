package main

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

func currentBox() (string, error) {
	name, _ := windows.UTF16PtrFromString("SbieDll.dll")
	var handle windows.Handle
	err := windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, name, &handle)
	if errors.Is(err, windows.ERROR_MOD_NOT_FOUND) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	dll := &windows.DLL{Name: "SbieDll.dll", Handle: handle}
	query, err := dll.FindProc("SbieApi_QueryProcess")
	if err != nil {
		return "", err
	}
	var box [128]uint16
	status, _, _ := query.Call(uintptr(os.Getpid()), uintptr(unsafe.Pointer(&box[0])), 0, 0, 0)
	if uint32(status) != 0 || box[0] == 0 {
		return "", errors.New("Sandboxie did not confirm the current box")
	}
	return windows.UTF16ToString(box[:]), nil
}
