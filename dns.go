package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	dnsTypeA    = 1
	dnsTypeAAAA = 28
)

// dnsResolver 是一个零依赖的 DNS 客户端，支持系统解析器、UDP、TCP、DoT 和 DoH。
type dnsResolver struct {
	network string // system | udp | tcp | dot | doh
	server  string
	sni     string
	timeout time.Duration
	client  *http.Client
}

func newDNSResolver(server string, timeout time.Duration) *dnsResolver {
	r := &dnsResolver{timeout: timeout}
	s := strings.TrimSpace(server)
	if s == "" {
		r.network = "system"
		return r
	}
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "https://"):
		r.network = "doh"
		r.server = s
		r.client = &http.Client{Timeout: timeout}
	case strings.HasPrefix(lower, "tls://"), strings.HasPrefix(lower, "dot://"):
		u := s[strings.Index(s, "://")+3:]
		host, port := splitHostPortDefault(u, "853")
		r.network = "dot"
		r.sni = host
		r.server = net.JoinHostPort(host, port)
	case strings.HasPrefix(lower, "tcp://"):
		host, port := splitHostPortDefault(s[len("tcp://"):], "53")
		r.network = "tcp"
		r.server = net.JoinHostPort(host, port)
	case strings.HasPrefix(lower, "udp://"):
		host, port := splitHostPortDefault(s[len("udp://"):], "53")
		r.network = "udp"
		r.server = net.JoinHostPort(host, port)
	default:
		host, port := splitHostPortDefault(s, "53")
		r.network = "udp"
		r.server = net.JoinHostPort(host, port)
	}
	return r
}

func splitHostPortDefault(s, defaultPort string) (string, string) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") {
		if i := strings.Index(s, "]"); i >= 0 {
			host := s[1:i]
			rest := s[i+1:]
			if strings.HasPrefix(rest, ":") && len(rest) > 1 {
				return host, rest[1:]
			}
			return host, defaultPort
		}
	}
	if strings.Count(s, ":") == 1 {
		if i := strings.LastIndex(s, ":"); i >= 0 {
			return s[:i], s[i+1:]
		}
	}
	return s, defaultPort
}

func randomDNSID() uint16 {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return uint16(time.Now().UnixNano())
	}
	return binary.BigEndian.Uint16(b[:])
}

func buildDNSQuery(name string, qtype uint16, id uint16) []byte {
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, id)
	_ = binary.Write(buf, binary.BigEndian, uint16(0x0100)) // RD
	_ = binary.Write(buf, binary.BigEndian, uint16(1))      // QDCOUNT
	_ = binary.Write(buf, binary.BigEndian, uint16(0))      // ANCOUNT
	_ = binary.Write(buf, binary.BigEndian, uint16(0))      // NSCOUNT
	_ = binary.Write(buf, binary.BigEndian, uint16(0))      // ARCOUNT
	name = strings.TrimSuffix(strings.TrimSpace(name), ".")
	for _, label := range strings.Split(name, ".") {
		if label == "" {
			continue
		}
		if len(label) > 63 {
			label = label[:63]
		}
		buf.WriteByte(byte(len(label)))
		buf.WriteString(label)
	}
	buf.WriteByte(0)
	_ = binary.Write(buf, binary.BigEndian, qtype)
	_ = binary.Write(buf, binary.BigEndian, uint16(1)) // IN
	return buf.Bytes()
}

func skipDNSName(msg []byte, off int) (int, error) {
	for {
		if off >= len(msg) {
			return 0, errors.New("dns: name out of bounds")
		}
		l := int(msg[off])
		switch {
		case l == 0:
			return off + 1, nil
		case l&0xC0 == 0xC0:
			if off+1 >= len(msg) {
				return 0, errors.New("dns: bad name pointer")
			}
			return off + 2, nil
		case l <= 63:
			off += 1 + l
			if off > len(msg) {
				return 0, errors.New("dns: truncated name")
			}
		default:
			return 0, errors.New("dns: bad label length")
		}
	}
}

func parseDNSAnswers(msg []byte, wantType uint16) ([]string, error) {
	if len(msg) < 12 {
		return nil, errors.New("dns: response too short")
	}
	rcode := binary.BigEndian.Uint16(msg[2:4]) & 0x000F
	if rcode != 0 {
		return nil, fmt.Errorf("dns: rcode=%d", rcode)
	}
	qd := int(binary.BigEndian.Uint16(msg[4:6]))
	an := int(binary.BigEndian.Uint16(msg[6:8]))
	off := 12
	for i := 0; i < qd; i++ {
		var err error
		off, err = skipDNSName(msg, off)
		if err != nil {
			return nil, err
		}
		off += 4
		if off > len(msg) {
			return nil, errors.New("dns: truncated question")
		}
	}
	var out []string
	for i := 0; i < an; i++ {
		var err error
		off, err = skipDNSName(msg, off)
		if err != nil {
			return nil, err
		}
		if off+10 > len(msg) {
			return nil, errors.New("dns: truncated answer")
		}
		rtype := binary.BigEndian.Uint16(msg[off : off+2])
		rdlen := int(binary.BigEndian.Uint16(msg[off+8 : off+10]))
		off += 10
		if off+rdlen > len(msg) {
			return nil, errors.New("dns: truncated rdata")
		}
		rdata := msg[off : off+rdlen]
		if rtype == wantType {
			if wantType == dnsTypeA && len(rdata) == 4 {
				out = append(out, net.IP(rdata).String())
			} else if wantType == dnsTypeAAAA && len(rdata) == 16 {
				out = append(out, net.IP(rdata).String())
			}
		}
		off += rdlen
	}
	return out, nil
}

func (r *dnsResolver) exchange(query []byte) ([]byte, error) {
	switch r.network {
	case "udp":
		conn, err := net.DialTimeout("udp", r.server, r.timeout)
		if err != nil {
			return nil, err
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(r.timeout))
		if _, err := conn.Write(query); err != nil {
			return nil, err
		}
		buf := make([]byte, 4096)
		n, err := conn.Read(buf)
		if err != nil {
			return nil, err
		}
		return buf[:n], nil
	case "tcp":
		conn, err := net.DialTimeout("tcp", r.server, r.timeout)
		if err != nil {
			return nil, err
		}
		return exchangeStream(conn, query, r.timeout)
	case "dot":
		dialer := &net.Dialer{Timeout: r.timeout}
		conn, err := tls.DialWithDialer(dialer, "tcp", r.server, &tls.Config{
			ServerName: r.sni,
			MinVersion: tls.VersionTLS12,
		})
		if err != nil {
			return nil, err
		}
		return exchangeStream(conn, query, r.timeout)
	case "doh":
		ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.server, bytes.NewReader(query))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/dns-message")
		req.Header.Set("Accept", "application/dns-message")
		resp, err := r.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("doh: HTTP %d", resp.StatusCode)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 65535))
	default:
		return nil, fmt.Errorf("dns: unsupported network %s", r.network)
	}
}

func exchangeStream(conn net.Conn, query []byte, timeout time.Duration) ([]byte, error) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	frame := make([]byte, 2+len(query))
	binary.BigEndian.PutUint16(frame[:2], uint16(len(query)))
	copy(frame[2:], query)
	if _, err := conn.Write(frame); err != nil {
		return nil, err
	}
	var lb [2]byte
	if _, err := io.ReadFull(conn, lb[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(lb[:]))
	resp := make([]byte, n)
	if _, err := io.ReadFull(conn, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (r *dnsResolver) lookup(ctx context.Context, host string, qtype uint16) ([]string, error) {
	if r.network == "system" {
		network := "ip4"
		if qtype == dnsTypeAAAA {
			network = "ip6"
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, network, host)
		if err != nil {
			return nil, err
		}
		out := make([]string, 0, len(ips))
		for _, ip := range ips {
			out = append(out, ip.String())
		}
		return out, nil
	}
	id := randomDNSID()
	query := buildDNSQuery(host, qtype, id)
	resp, err := r.exchange(query)
	if err != nil {
		return nil, err
	}
	if len(resp) < 2 {
		return nil, errors.New("dns: empty response")
	}
	if binary.BigEndian.Uint16(resp[:2]) != id {
		return nil, errors.New("dns: id mismatch")
	}
	return parseDNSAnswers(resp, qtype)
}

// resolveTarget 解析目标。auto 模式同时查询 A/AAAA，并优先选用 IPv4。
func resolveTarget(host string, family int, resolver *dnsResolver, dnsTimeout time.Duration, c *config) (string, error) {
	if ip := net.ParseIP(host); ip != nil {
		if family == 4 && ip.To4() == nil {
			return "", fmt.Errorf(c.tr("host %s is IPv6, conflicting with --ipv4", "主机 %s 是 IPv6 地址，与 --ipv4 冲突"), host)
		}
		if family == 6 && ip.To4() != nil {
			return "", fmt.Errorf(c.tr("host %s is IPv4, conflicting with --ipv6", "主机 %s 是 IPv4 地址，与 --ipv6 冲突"), host)
		}
		return ip.String(), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), dnsTimeout)
	defer cancel()
	types := []uint16{dnsTypeA, dnsTypeAAAA}
	if family == 4 {
		types = []uint16{dnsTypeA}
	}
	if family == 6 {
		types = []uint16{dnsTypeAAAA}
	}
	var addrs []string
	for _, t := range types {
		got, err := resolver.lookup(ctx, host, t)
		if err != nil {
			continue
		}
		addrs = append(addrs, got...)
	}
	if len(addrs) == 0 {
		return "", fmt.Errorf(c.tr(
			"unable to resolve %s (DNS timeout, no record or server unreachable)",
			"无法解析主机 %s（DNS 超时、无记录或服务器不可达）"), host)
	}
	for _, a := range addrs {
		if ip := net.ParseIP(a); ip != nil && ip.To4() != nil {
			return ip.String(), nil
		}
	}
	if ip := net.ParseIP(addrs[0]); ip != nil {
		return ip.String(), nil
	}
	return "", fmt.Errorf(c.tr("resolved %s to an invalid address", "解析 %s 得到无效地址"), host)
}
