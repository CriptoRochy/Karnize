package regional

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/proxy"
)

type blockedDestinations []netip.Prefix

var socksCarrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")

func parseBlockedDestinations(raw string) (blockedDestinations, error) {
	entries := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	if len(entries) > 64 {
		return nil, errors.New("enter at most 64 blocked IP addresses or CIDR ranges")
	}
	rules := make(blockedDestinations, 0, len(entries))
	for _, entry := range entries {
		if ip, err := netip.ParseAddr(entry); err == nil && ip.Zone() == "" {
			ip = ip.Unmap()
			rules = append(rules, netip.PrefixFrom(ip, ip.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			return nil, errors.New("blocked destinations must be IPv4, IPv6 or CIDR ranges")
		}
		if prefix.Addr().Is4In6() {
			if prefix.Bits() < 96 {
				return nil, errors.New("use an IPv4 CIDR range for mapped IPv4 addresses")
			}
			prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
		}
		rules = append(rules, prefix.Masked())
	}
	return rules, nil
}

func (rules blockedDestinations) permits(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.Zone() != "" || !ip.IsGlobalUnicast() || ip.IsPrivate() || socksCarrierGradeNAT.Contains(ip) {
		return false
	}
	for _, rule := range rules {
		if rule.Contains(ip) {
			return false
		}
	}
	return true
}

type proxyConnection func(context.Context, net.Conn) (upstream net.Conn, ready func() error, err error)

type socksCredentials struct{ login, password string }

func filteredSOCKSConnection(upstream string, rules blockedDestinations) (proxyConnection, error) {
	return makeSOCKSConnection(upstream, rules, nil)
}

func makeSOCKSConnection(upstream string, rules blockedDestinations, credentials *socksCredentials) (proxyConnection, error) {
	dialer, err := proxy.SOCKS5("tcp", upstream, nil, &net.Dialer{Timeout: webProbeTimeout})
	if err != nil {
		return nil, err
	}
	dialContext, ok := dialer.(proxy.ContextDialer)
	if !ok {
		return nil, errors.New("SOCKS5 connection cancellation is unavailable")
	}
	return socksPolicyConnectionWithAuth(rules, dialContext.DialContext, proxyDNS(dialContext.DialContext), credentials), nil
}

func socksPolicyConnection(rules blockedDestinations, dial proxyDial, resolve func(context.Context, string) ([]netip.Addr, error)) proxyConnection {
	return socksPolicyConnectionWithAuth(rules, dial, resolve, nil)
}

func socksPolicyConnectionWithAuth(rules blockedDestinations, dial proxyDial, resolve func(context.Context, string) ([]netip.Addr, error), credentials *socksCredentials) proxyConnection {
	return func(ctx context.Context, client net.Conn) (net.Conn, func() error, error) {
		ctx, cancel := context.WithTimeout(ctx, 2*webProbeTimeout)
		defer cancel()
		deadline, _ := ctx.Deadline()
		if err := client.SetDeadline(deadline); err != nil {
			return nil, nil, err
		}
		host, port, err := readSOCKSRequest(client, credentials)
		if err != nil {
			return nil, nil, err
		}
		ip, err := netip.ParseAddr(host)
		addresses := []netip.Addr{ip}
		if err != nil {
			addresses, err = resolve(ctx, host)
			if err != nil || len(addresses) == 0 {
				writeSOCKSReply(client, 4)
				return nil, nil, errors.New("hostname could not be resolved via the proxy")
			}
		}
		for _, address := range addresses {
			if !rules.permits(address) {
				writeSOCKSReply(client, 2)
				return nil, nil, errors.New("destination denied by IP policy")
			}
		}
		for _, ip := range addresses {
			// Pin the actual connection to one of the checked addresses.
			conn, err := dial(ctx, "tcp", net.JoinHostPort(ip.Unmap().String(), strconv.Itoa(int(port))))
			if err == nil {
				return conn, func() error {
					if err := writeSOCKSReply(client, 0); err != nil {
						return err
					}
					return client.SetDeadline(time.Time{})
				}, nil
			}
		}
		writeSOCKSReply(client, 1)
		return nil, nil, errors.New("upstream SOCKS5 connection failed")
	}
}

func readSOCKSRequest(conn net.Conn, credentials *socksCredentials) (string, uint16, error) {
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:2]); err != nil {
		return "", 0, err
	}
	if header[0] != 5 || header[1] == 0 {
		return "", 0, errors.New("invalid SOCKS5 greeting")
	}
	var methods [255]byte
	if _, err := io.ReadFull(conn, methods[:header[1]]); err != nil {
		return "", 0, err
	}
	method := byte(0)
	if credentials != nil {
		method = 2
	}
	if !bytes.Contains(methods[:header[1]], []byte{method}) {
		conn.Write([]byte{5, 255})
		return "", 0, errors.New("required SOCKS5 authentication method was not offered")
	}
	if _, err := conn.Write([]byte{5, method}); err != nil {
		return "", 0, err
	}
	if credentials != nil {
		if err := authenticateSOCKS(conn, *credentials); err != nil {
			return "", 0, err
		}
	}
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return "", 0, err
	}
	if header[0] != 5 || header[2] != 0 || header[1] != 1 {
		writeSOCKSReply(conn, 7)
		return "", 0, errors.New("only SOCKS5 TCP CONNECT is supported")
	}
	var host string
	switch header[3] {
	case 1, 4:
		size := 4
		if header[3] == 4 {
			size = 16
		}
		var address [16]byte
		if _, err := io.ReadFull(conn, address[:size]); err != nil {
			return "", 0, err
		}
		ip, _ := netip.AddrFromSlice(address[:size])
		host = ip.String()
	case 3:
		if _, err := io.ReadFull(conn, header[:1]); err != nil {
			return "", 0, err
		}
		var name [255]byte
		if _, err := io.ReadFull(conn, name[:header[0]]); err != nil {
			return "", 0, err
		}
		host = string(name[:header[0]])
	default:
		writeSOCKSReply(conn, 8)
		return "", 0, errors.New("unsupported SOCKS5 address type")
	}
	if _, err := io.ReadFull(conn, header[:2]); err != nil {
		return "", 0, err
	}
	port := binary.BigEndian.Uint16(header[:2])
	if port == 0 {
		writeSOCKSReply(conn, 2)
		return "", 0, errors.New("invalid destination port")
	}
	return host, port, nil
}

func writeSOCKSReply(conn net.Conn, status byte) error {
	_, err := conn.Write([]byte{5, status, 0, 1, 0, 0, 0, 0, 0, 0})
	return err
}

func authenticateSOCKS(conn net.Conn, credentials socksCredentials) error {
	var header [2]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return err
	}
	if header[0] != 1 || header[1] == 0 {
		conn.Write([]byte{1, 1})
		return errors.New("invalid SOCKS5 credential header")
	}
	var username, password [255]byte
	login := username[:header[1]]
	if _, err := io.ReadFull(conn, login); err != nil {
		return err
	}
	if _, err := io.ReadFull(conn, header[:1]); err != nil {
		return err
	}
	pass := password[:header[0]]
	if _, err := io.ReadFull(conn, pass); err != nil {
		return err
	}
	match := subtle.ConstantTimeCompare(login, []byte(credentials.login)) &
		subtle.ConstantTimeCompare(pass, []byte(credentials.password))
	if match != 1 {
		conn.Write([]byte{1, 1})
		return errors.New("invalid SOCKS5 credentials")
	}
	_, err := conn.Write([]byte{1, 0})
	return err
}
