package regional

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"reflect"
	"testing"
	"time"
)

func TestDecodeWindowsTCPListeners(t *testing.T) {
	for _, ipv6 := range []bool{false, true} {
		size := 24
		if ipv6 {
			size = 56
		}
		data := make([]byte, 4+2*size)
		binary.LittleEndian.PutUint32(data, 2)
		for i := 0; i < 2; i++ {
			row := data[4+i*size:][:size]
			if ipv6 {
				row[15] = 1
				binary.BigEndian.PutUint16(row[20:], 10808)
				binary.LittleEndian.PutUint32(row[48:], 2)
				binary.LittleEndian.PutUint32(row[52:], uint32(200+i))
				if i == 1 {
					row[0] = 0xfe
				}
			} else {
				copy(row[4:], []byte{127, 0, 0, 1})
				binary.BigEndian.PutUint16(row[8:], 10808)
				binary.LittleEndian.PutUint32(row, 2)
				binary.LittleEndian.PutUint32(row[20:], uint32(200+i))
				if i == 1 {
					row[4] = 0
				}
			}
		}
		addr := "127.0.0.1:10808"
		if ipv6 {
			addr = "[::1]:10808"
		}
		expected := []localTCPListener{{netip.MustParseAddrPort(addr), 200}}
		listeners, err := decodeTCPListeners(data, ipv6)
		if err != nil || !reflect.DeepEqual(listeners, expected) {
			t.Fatalf("IPv6=%t: listeners %v, error %v", ipv6, listeners, err)
		}
		if _, err := decodeTCPListeners(data[:len(data)-1], ipv6); err == nil {
			t.Fatal("accepted a truncated TCP table")
		}
	}
}

func TestHappServiceWildcardOwnership(t *testing.T) {
	now := time.Now()
	parents := map[uint32]uint32{20: 10, 30: 40, 50: 10}
	processes := map[uint32]happProcessIdentity{
		10: {"happd.exe", now.Add(-time.Minute)},
		20: {"xray.exe", now.Add(-time.Second)},
		30: {"xray.exe", now.Add(-time.Second)},
		40: {"happd.exe", now},
	}
	read := func(pid uint32) happProcessIdentity { return processes[pid] }
	if got := happListenerProcess(20, now, parents, read); got != "xray.exe" {
		t.Fatalf("Happ service child = %q", got)
	}
	for _, pid := range []uint32{30, 50} {
		if got := happListenerProcess(pid, now, parents, read); got != "" {
			t.Fatalf("unverified owner %d accepted as %q", pid, got)
		}
	}
	raw := []localTCPListener{{netip.MustParseAddrPort("[::]:10808"), 20}}
	owners := uniqueListenerOwners(loopbackBindings(raw))
	ipv4 := netip.MustParseAddrPort("127.0.0.1:10808")
	ipv6 := netip.MustParseAddrPort("[::1]:10808")
	if owners[ipv4] != 20 || owners[ipv6] != 20 {
		t.Fatalf("wildcard targets = %v", owners)
	}
	raw = append(raw, localTCPListener{ipv4, 30})
	result := verifyHappListeners(context.Background(), loopbackBindings(raw), map[uint32]string{20: "xray.exe"},
		func(_ context.Context, address netip.AddrPort) bool {
			if address != ipv6 {
				t.Errorf("probed ambiguous address %s", address)
			}
			return true
		})
	if len(result) != 1 || result[0].Endpoint != "socks5://[::1]:10808" {
		t.Fatalf("ambiguous wildcard targets = %v", result)
	}
}

func TestHappDiscoveryProbesOnlyUnambiguousOwnedLoopback(t *testing.T) {
	one := netip.MustParseAddrPort("127.0.0.1:10808")
	duplicate := netip.MustParseAddrPort("127.0.0.1:10809")
	listeners := []localTCPListener{
		{one, 1}, {one, 1}, {duplicate, 1}, {duplicate, 2},
		{netip.MustParseAddrPort("127.0.0.1:11000"), 2},
		{netip.MustParseAddrPort("192.0.2.1:10808"), 1},
	}
	results := verifyHappListeners(context.Background(), listeners, map[uint32]string{1: "Happ.exe"},
		func(_ context.Context, address netip.AddrPort) bool {
			if address != one {
				t.Errorf("unexpected probe of %s", address)
			}
			return true
		})
	if len(results) != 1 || results[0].Endpoint != "socks5://127.0.0.1:10808" {
		t.Fatalf("unexpected discovery results: %v", results)
	}
}

func TestSOCKSDiscoveryOnlyNegotiatesLocally(t *testing.T) {
	for _, method := range []byte{0, 2} {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		result := make(chan [4]byte, 1)
		go func() {
			defer listener.Close()
			conn, err := listener.Accept()
			var observed [4]byte
			if err == nil {
				defer conn.Close()
				if _, err := io.ReadFull(conn, observed[:3]); err == nil {
					conn.Write([]byte{5, method})
					n, _ := conn.Read(observed[3:])
					observed[3] = byte(n)
				}
			}
			result <- observed
		}()
		if got := checkSOCKSListener(context.Background(), listener.Addr().(*net.TCPAddr).AddrPort()); got != (method == 0) {
			t.Fatalf("method %d produced result %t", method, got)
		}
		if observed := <-result; observed != [4]byte{5, 1, 0, 0} {
			t.Fatalf("sent more than SOCKS5 method negotiation: %v", observed)
		}
	}
}
