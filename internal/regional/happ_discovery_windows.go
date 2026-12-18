package regional

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var getExtendedTCPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

func currentTCPListeners(ipv6 bool) ([]localTCPListener, error) {
	const ownerPIDListener = 3 // TCP_TABLE_OWNER_PID_LISTENER
	family := uintptr(windows.AF_INET)
	if ipv6 {
		family = windows.AF_INET6
	}
	var size uint32
	rc, _, _ := getExtendedTCPTable.Call(0, uintptr(unsafe.Pointer(&size)), 1, family, ownerPIDListener, 0)
	if windows.Errno(rc) != windows.ERROR_INSUFFICIENT_BUFFER {
		return nil, windows.Errno(rc)
	}
	for range 3 {
		if size < 4 || size > 16<<20 {
			return nil, errors.New("invalid Windows TCP table size")
		}
		buffer := make([]byte, size)
		rc, _, _ = getExtendedTCPTable.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)), 1, family, ownerPIDListener, 0)
		runtime.KeepAlive(buffer)
		switch windows.Errno(rc) {
		case 0:
			if size > uint32(len(buffer)) {
				return nil, errors.New("invalid Windows TCP table response")
			}
			return decodeTCPListeners(buffer[:size], ipv6)
		case windows.ERROR_INSUFFICIENT_BUFFER:
			continue
		default:
			return nil, windows.Errno(rc)
		}
	}
	return nil, errors.New("Windows TCP table changed during discovery")
}

func windowsProcessParents() (map[uint32]uint32, bool, error) {
	handle, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, false, err
	}
	defer windows.CloseHandle(handle)
	var process windows.ProcessEntry32
	process.Size = uint32(unsafe.Sizeof(process))
	parents := make(map[uint32]uint32)
	happRunning := false
	for err = windows.Process32First(handle, &process); err == nil; err = windows.Process32Next(handle, &process) {
		parents[process.ProcessID] = process.ParentProcessID
		name := windows.UTF16ToString(process.ExeFile[:])
		happRunning = happRunning || happImageName(name)
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, false, err
	}
	return parents, happRunning, nil
}

func DiscoverHappProxy(ctx context.Context) (HappDiscovery, error) {
	snapshotAt := time.Now()
	parents, running, err := windowsProcessParents()
	if err != nil {
		return HappDiscovery{}, err
	}
	ipv4, err4 := currentTCPListeners(false)
	ipv6, err6 := currentTCPListeners(true)
	if err4 != nil && err6 != nil {
		return HappDiscovery{}, errors.Join(err4, err6)
	}
	listeners := loopbackBindings(append(ipv4, ipv6...))
	identities := map[uint32]happProcessIdentity{}
	read := func(pid uint32) happProcessIdentity {
		if info, known := identities[pid]; known {
			return info
		}
		path, started := sandboxProcessIdentity(pid)
		info := happProcessIdentity{filepath.Base(path), started}
		identities[pid] = info
		return info
	}
	owners := map[uint32]string{}
	ownerPID := map[netip.AddrPort]uint32{}
	for _, listener := range listeners {
		if err := ctx.Err(); err != nil {
			return HappDiscovery{}, err
		}
		if name := happListenerProcess(listener.pid, snapshotAt, parents, read); name != "" {
			owners[listener.pid] = name
			ownerPID[listener.address] = listener.pid
		}
	}
	candidates := verifyHappListeners(ctx, listeners, owners, func(ctx context.Context, address netip.AddrPort) bool {
		// Either missing table can hide a competing wildcard binding.
		if err4 != nil || err6 != nil {
			return false
		}
		pid := ownerPID[address]
		_, started := sandboxProcessIdentity(pid)
		return started.Equal(identities[pid].started) && checkSOCKSListener(ctx, address)
	})
	incomplete := err4 != nil || err6 != nil || ctx.Err() != nil
	if len(candidates) != 0 {
		fresh4, freshErr4 := currentTCPListeners(false)
		fresh6, freshErr6 := currentTCPListeners(true)
		incomplete = incomplete || freshErr4 != nil || freshErr6 != nil || ctx.Err() != nil
		freshOwners := uniqueListenerOwners(loopbackBindings(append(fresh4, fresh6...)))
		verified := candidates[:0]
		for _, candidate := range candidates {
			address, err := netip.ParseAddrPort(candidate.Endpoint[len("socks5://"):])
			if err != nil || incomplete {
				continue
			}
			pid := freshOwners[address]
			if pid == 0 || pid != ownerPID[address] {
				continue
			}
			_, started := sandboxProcessIdentity(pid)
			if started.Equal(identities[pid].started) {
				verified = append(verified, candidate)
			}
		}
		candidates = verified
	}
	return HappDiscovery{
		Candidates: candidates, ProcessDetected: running, LoopbackDetected: len(owners) != 0,
		ScanIncomplete: incomplete,
	}, nil
}
