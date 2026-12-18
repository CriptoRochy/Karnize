package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"strings"
	"time"
)

const (
	exitInvalid      = 40
	exitReachable    = 41
	exitUnreachable  = 42
	exitBadPlacement = 43
	exitUnexpectedIP = 44
	exitInconclusive = 45
	probeTimeout     = 2500 * time.Millisecond
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 1 && args[0] == "version" {
		fmt.Println("karnize-regional-probe 1")
		return 0
	}
	if len(args) == 0 || (args[0] != "serve" && args[0] != "probe") {
		fmt.Fprintln(os.Stderr, "usage: regional-probe serve|probe -endpoint IP:PORT -token 32_HEX_DIGITS [-protocol tcp|udp] [-box NAME|-outside] [-expected-peer IP]")
		return exitInvalid
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	endpoint := flags.String("endpoint", "", "literal address and port")
	token := flags.String("token", "", "shared 16-byte challenge in hexadecimal")
	protocol := flags.String("protocol", "tcp", "tcp or udp")
	box := flags.String("box", "", "require this Sandboxie box")
	outside := flags.Bool("outside", false, "require an unsandboxed process")
	expected := flags.String("expected-peer", "", "require the destination to observe this source IP")
	if flags.Parse(args[1:]) != nil || flags.NArg() != 0 || (*box != "" && *outside) {
		return exitInvalid
	}
	address, err := netip.ParseAddrPort(*endpoint)
	if err != nil || address.Port() == 0 || address.Addr().IsUnspecified() ||
		address.Addr().IsMulticast() || address.Addr().Zone() != "" ||
		(*protocol != "tcp" && *protocol != "udp") {
		return exitInvalid
	}
	challenge, err := hex.DecodeString(*token)
	if err != nil || len(challenge) != 16 {
		return exitInvalid
	}
	var expectedPeer netip.Addr
	if *expected != "" {
		expectedPeer, err = netip.ParseAddr(*expected)
		if err != nil || expectedPeer.IsUnspecified() || expectedPeer.Zone() != "" {
			return exitInvalid
		}
	}
	address = netip.AddrPortFrom(address.Addr().Unmap(), address.Port())
	if args[0] == "serve" {
		if *box != "" || *outside || expectedPeer.IsValid() {
			return exitInvalid
		}
		if err := serve(context.Background(), *protocol, address.String(), challenge); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitInvalid
		}
		return 0
	}
	if *box != "" || *outside {
		current, err := currentBox()
		if err != nil || (*outside && current != "") || (*box != "" && !strings.EqualFold(current, *box)) {
			return exitBadPlacement
		}
	}
	return probe(context.Background(), *protocol, address.String(), challenge, expectedPeer)
}

func probe(parent context.Context, network, endpoint string, challenge []byte, expected netip.Addr) int {
	ctx, cancel := context.WithTimeout(parent, probeTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, network, endpoint)
	if err != nil {
		return exitUnreachable
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	deadline, _ := ctx.Deadline()
	if conn.SetDeadline(deadline) != nil {
		return exitInconclusive
	}
	if _, err := conn.Write(challenge); err != nil {
		if network == "udp" {
			return exitUnreachable
		}
		return exitInconclusive
	}
	var response []byte
	if network == "tcp" {
		response, err = bufio.NewReaderSize(io.LimitReader(conn, 80), 80).ReadBytes('\n')
	} else {
		var buffer [81]byte
		var n int
		n, err = conn.Read(buffer[:])
		response = buffer[:n]
	}
	if err != nil {
		if network == "udp" {
			return exitUnreachable
		}
		return exitInconclusive
	}
	if len(response) <= len(challenge)+1 || len(response) > 80 || response[len(response)-1] != '\n' ||
		!bytes.Equal(response[:len(challenge)], challenge) {
		return exitInconclusive
	}
	peer, err := netip.ParseAddr(string(response[len(challenge) : len(response)-1]))
	if err != nil || peer.Zone() != "" {
		return exitInconclusive
	}
	if expected.IsValid() && peer.Unmap() != expected.Unmap() {
		return exitUnexpectedIP
	}
	return exitReachable
}

func reply(challenge []byte, peer net.Addr) ([]byte, bool) {
	address, err := netip.ParseAddrPort(peer.String())
	if err != nil {
		return nil, false
	}
	out := make([]byte, 0, 80)
	out = append(out, challenge...)
	out = append(out, address.Addr().WithZone("").Unmap().String()...)
	out = append(out, '\n')
	return out, true
}

func serve(ctx context.Context, network, endpoint string, challenge []byte) error {
	switch network {
	case "tcp":
		l, err := (&net.ListenConfig{}).Listen(ctx, "tcp", endpoint)
		if err != nil {
			return err
		}
		defer l.Close()
		return serveTCP(ctx, l, challenge)
	case "udp":
		l, err := (&net.ListenConfig{}).ListenPacket(ctx, "udp", endpoint)
		if err != nil {
			return err
		}
		defer l.Close()
		return serveUDP(ctx, l, challenge)
	default:
		return errors.New("invalid listener protocol")
	}
}

func serveTCP(ctx context.Context, listener net.Listener, challenge []byte) error {
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	slots := make(chan struct{}, 32)
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		select {
		case slots <- struct{}{}:
			go func() {
				defer func() { <-slots }()
				defer conn.Close()
				conn.SetDeadline(time.Now().Add(probeTimeout))
				var request [16]byte
				if _, err := io.ReadFull(conn, request[:]); err == nil && bytes.Equal(request[:], challenge) {
					if data, ok := reply(challenge, conn.RemoteAddr()); ok {
						conn.Write(data)
					}
				}
			}()
		default:
			conn.Close()
		}
	}
}

func serveUDP(ctx context.Context, listener net.PacketConn, challenge []byte) error {
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	var buf [17]byte
	for {
		n, sender, err := listener.ReadFrom(buf[:])
		if err != nil {
			return err
		}
		if bytes.Equal(buf[:n], challenge) {
			if data, ok := reply(challenge, sender); ok {
				listener.SetWriteDeadline(time.Now().Add(probeTimeout))
				listener.WriteTo(data, sender)
			}
		}
	}
}
