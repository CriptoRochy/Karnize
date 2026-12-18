package regional

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
)

type HappCandidate struct {
	Endpoint string `json:"endpoint"`
	Process  string `json:"process"`
}

type HappDiscovery struct {
	Candidates       []HappCandidate `json:"candidates"`
	ProcessDetected  bool            `json:"processDetected"`
	LoopbackDetected bool            `json:"loopbackDetected"`
	ScanIncomplete   bool            `json:"scanIncomplete"`
}

type localTCPListener struct {
	address netip.AddrPort
	pid     uint32
}

func decodeTCPListeners(data []byte, ipv6 bool) ([]localTCPListener, error) {
	const listening = 2 // MIB_TCP_STATE_LISTEN
	bad := errors.New("invalid Windows TCP listener table")
	if len(data) < 4 {
		return nil, bad
	}
	size := 24 // MIB_TCPROW_OWNER_PID
	if ipv6 {
		size = 56 // MIB_TCP6ROW_OWNER_PID
	}
	count := uint64(binary.LittleEndian.Uint32(data))
	if count > uint64((len(data)-4)/size) {
		return nil, bad
	}
	listeners := make([]localTCPListener, 0)
	for i := 0; i < int(count); i++ {
		row := data[4+i*size:][:size]
		var ip netip.Addr
		var pid uint32
		var port uint16
		if ipv6 {
			if binary.LittleEndian.Uint32(row[48:52]) != listening || binary.LittleEndian.Uint32(row[16:20]) != 0 {
				continue
			}
			ip = netip.AddrFrom16([16]byte(row[:16]))
			port = binary.BigEndian.Uint16(row[20:22])
			pid = binary.LittleEndian.Uint32(row[52:56])
		} else {
			if binary.LittleEndian.Uint32(row[:4]) != listening {
				continue
			}
			ip = netip.AddrFrom4([4]byte(row[4:8]))
			port = binary.BigEndian.Uint16(row[8:10])
			pid = binary.LittleEndian.Uint32(row[20:24])
		}
		ip = ip.Unmap()
		if ip.IsLoopback() && port != 0 && pid != 0 {
			listeners = append(listeners, localTCPListener{netip.AddrPortFrom(ip, port), pid})
		}
	}
	return listeners, nil
}

func happImageName(name string) bool {
	switch strings.ToLower(name) {
	case "happ.exe", "happ desktop.exe", "happ-desktop.exe":
		return true
	default:
		return false
	}
}

func checkSOCKSListener(ctx context.Context, address netip.AddrPort) bool {
	// Never contact a non-loopback listener, even if Windows reports it.
	if !address.Addr().IsLoopback() || address.Port() == 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", address.String())
	if err != nil {
		return false
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if conn.SetDeadline(deadline) != nil {
		return false
	}
	// The method negotiation is local. No CONNECT or external probe is issued.
	if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
		return false
	}
	var reply [2]byte
	_, err = io.ReadFull(conn, reply[:])
	return err == nil && reply == [2]byte{5, 0}
}

func verifyHappListeners(ctx context.Context, listeners []localTCPListener, owners map[uint32]string,
	check func(context.Context, netip.AddrPort) bool) []HappCandidate {
	const limit = 24
	type candidate struct {
		address netip.AddrPort
		process string
	}
	ownerByAddress := map[netip.AddrPort]uint32{}
	for _, item := range listeners {
		if pid, present := ownerByAddress[item.address]; present && pid != item.pid {
			ownerByAddress[item.address] = 0
		} else if !present {
			ownerByAddress[item.address] = item.pid
		}
	}
	var candidates []candidate
	seen := map[netip.AddrPort]bool{}
	for _, item := range listeners {
		owner := owners[item.pid]
		if owner == "" || ownerByAddress[item.address] != item.pid || seen[item.address] || !item.address.Addr().IsLoopback() {
			continue
		}
		seen[item.address] = true
		candidates = append(candidates, candidate{item.address, owner})
	}
	slices.SortFunc(candidates, func(a, b candidate) int { return a.address.Compare(b.address) })
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	verified := make([]bool, len(candidates))
	for i, item := range candidates {
		wg.Go(func() {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
				verified[i] = check(ctx, item.address)
			case <-ctx.Done():
			}
		})
	}
	wg.Wait()
	result := make([]HappCandidate, 0)
	for i, ok := range verified {
		if ok {
			item := candidates[i]
			result = append(result, HappCandidate{"socks5://" + item.address.String(), item.process})
		}
	}
	return result
}
