package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBuildDNSQuery(t *testing.T) {
	q := buildDNSQuery("www.example.com", dnsTypeA, 0x1234)
	if len(q) < 17 {
		t.Fatalf("query too short: %d", len(q))
	}
	if got := binary.BigEndian.Uint16(q[0:2]); got != 0x1234 {
		t.Fatalf("id = %x", got)
	}
	if got := binary.BigEndian.Uint16(q[2:4]); got != 0x0100 {
		t.Fatalf("flags = %x", got)
	}
	expectedName := []byte{3, 'w', 'w', 'w', 7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0}
	if !bytes.Equal(q[12:12+len(expectedName)], expectedName) {
		t.Fatalf("qname = %v", q[12:12+len(expectedName)])
	}
	off := 12 + len(expectedName)
	if got := binary.BigEndian.Uint16(q[off : off+2]); got != dnsTypeA {
		t.Fatalf("qtype = %d", got)
	}
}

func TestParseDNSAnswers(t *testing.T) {
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, uint16(0x1234))
	_ = binary.Write(buf, binary.BigEndian, uint16(0x8180)) // QR + RA
	_ = binary.Write(buf, binary.BigEndian, uint16(1))      // QD
	_ = binary.Write(buf, binary.BigEndian, uint16(1))      // AN
	_ = binary.Write(buf, binary.BigEndian, uint16(0))
	_ = binary.Write(buf, binary.BigEndian, uint16(0))
	buf.Write([]byte{3, 'w', 'w', 'w', 7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0})
	_ = binary.Write(buf, binary.BigEndian, uint16(dnsTypeA))
	_ = binary.Write(buf, binary.BigEndian, uint16(1))
	// answer: compressed name pointer, A record, 1.2.3.4
	_ = binary.Write(buf, binary.BigEndian, uint16(0xC00C))
	_ = binary.Write(buf, binary.BigEndian, uint16(dnsTypeA))
	_ = binary.Write(buf, binary.BigEndian, uint16(1))
	_ = binary.Write(buf, binary.BigEndian, uint32(60))
	_ = binary.Write(buf, binary.BigEndian, uint16(4))
	buf.Write([]byte{1, 2, 3, 4})

	got, err := parseDNSAnswers(buf.Bytes(), dnsTypeA)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "1.2.3.4" {
		t.Fatalf("answers = %v", got)
	}
}

func TestDoHLookup(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/dns-message" {
			t.Errorf("content-type = %s", r.Header.Get("Content-Type"))
		}
		body, _ := io.ReadAll(r.Body)
		if len(body) < 12 {
			t.Errorf("query too short: %d", len(body))
		}
		id := binary.BigEndian.Uint16(body[:2])

		buf := new(bytes.Buffer)
		_ = binary.Write(buf, binary.BigEndian, id)
		_ = binary.Write(buf, binary.BigEndian, uint16(0x8180))
		_ = binary.Write(buf, binary.BigEndian, uint16(1))
		_ = binary.Write(buf, binary.BigEndian, uint16(1))
		_ = binary.Write(buf, binary.BigEndian, uint16(0))
		_ = binary.Write(buf, binary.BigEndian, uint16(0))
		buf.Write([]byte{7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0})
		_ = binary.Write(buf, binary.BigEndian, uint16(dnsTypeA))
		_ = binary.Write(buf, binary.BigEndian, uint16(1))
		_ = binary.Write(buf, binary.BigEndian, uint16(0xC00C))
		_ = binary.Write(buf, binary.BigEndian, uint16(dnsTypeA))
		_ = binary.Write(buf, binary.BigEndian, uint16(1))
		_ = binary.Write(buf, binary.BigEndian, uint32(60))
		_ = binary.Write(buf, binary.BigEndian, uint16(4))
		buf.Write([]byte{93, 184, 216, 34})
		w.Header().Set("Content-Type", "application/dns-message")
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	r := &dnsResolver{network: "doh", server: srv.URL, client: srv.Client(), timeout: time.Second}
	got, err := r.lookup(context.Background(), "example.com", dnsTypeA)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "93.184.216.34" {
		t.Fatalf("answers = %v", got)
	}
}

func TestParseArgs(t *testing.T) {
	cases := []struct {
		args     []string
		wantHost string
		wantPort int
		wantCnt  int
		wantFam  int
		wantVerb bool
	}{
		{[]string{"example.com"}, "example.com", 80, -1, 0, false},
		{[]string{"-c", "5", "-p", "443", "example.com"}, "example.com", 443, 5, 0, false},
		{[]string{"--count=3", "--port=8080", "127.0.0.1"}, "127.0.0.1", 8080, 3, 0, false},
		{[]string{"-c5", "-p443", "-vD", "example.com"}, "example.com", 443, 5, 0, true},
		{[]string{"-6", "-n", "2", "example.com", "53"}, "example.com", 53, 2, 6, false},
		{[]string{"-4", "-c", "0", "example.com"}, "example.com", 80, -1, 4, false},
	}
	for _, tc := range cases {
		c, err := parseArgs(tc.args)
		if err != nil {
			t.Errorf("parseArgs(%v): %v", tc.args, err)
			continue
		}
		if c.host != tc.wantHost || c.port != tc.wantPort || c.count != tc.wantCnt || c.family != tc.wantFam || c.verbose != tc.wantVerb {
			t.Errorf("parseArgs(%v) = %+v", tc.args, c)
		}
	}
}

func TestDNSInfoLine(t *testing.T) {
	if got := dnsInfoLine(&config{host: "example.com", dnsServer: "8.8.8.8"}, "1.2.3.4"); got != "Resolved example.com to 1.2.3.4 using DNS server 8.8.8.8" {
		t.Errorf("dnsInfoLine = %q", got)
	}
	if got := dnsInfoLine(&config{host: "example.com", dnsServer: "8.8.8.8", chinese: true}, "1.2.3.4"); got != "使用 DNS 服务器 8.8.8.8 将 example.com 解析为 1.2.3.4" {
		t.Errorf("dnsInfoLine (zh) = %q", got)
	}
	if got := dnsInfoLine(&config{host: "1.2.3.4", dnsServer: "8.8.8.8"}, "1.2.3.4"); got != "" {
		t.Errorf("expected no line for IP literal, got %q", got)
	}
	if got := dnsInfoLine(&config{host: "example.com"}, "1.2.3.4"); got != "" {
		t.Errorf("expected no line without custom DNS, got %q", got)
	}
}

func TestDNSServerFlagAliases(t *testing.T) {
	for _, args := range [][]string{
		{"-s", "8.8.8.8", "example.com"},
		{"-s8.8.8.8", "example.com"},
		{"--dns-server", "8.8.8.8", "example.com"},
		{"--dns-server=8.8.8.8", "example.com"},
	} {
		c, err := parseArgs(args)
		if err != nil {
			t.Errorf("parseArgs(%v): %v", args, err)
			continue
		}
		if c.dnsServer != "8.8.8.8" {
			t.Errorf("parseArgs(%v).dnsServer = %q, want 8.8.8.8", args, c.dnsServer)
		}
	}
}

func TestLanguageFlags(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"example.com"}, false},
		{[]string{"--chinese", "example.com"}, true},
		{[]string{"--cn", "example.com"}, true},
		{[]string{"--lang", "zh", "example.com"}, true},
		{[]string{"--lang=en", "example.com"}, false},
		{[]string{"-Lzh", "example.com"}, true},
		{[]string{"-L", "en", "example.com"}, false},
		{[]string{"--cn", "--lang", "en", "example.com"}, false},
	}
	for _, tc := range cases {
		c, err := parseArgs(tc.args)
		if err != nil {
			t.Errorf("parseArgs(%v): %v", tc.args, err)
			continue
		}
		if c.chinese != tc.want {
			t.Errorf("parseArgs(%v).chinese = %v, want %v", tc.args, c.chinese, tc.want)
		}
	}
}

func TestColorFlags(t *testing.T) {
	cases := []struct {
		args        []string
		wantColor   bool
		wantColorSet bool
	}{
		{[]string{"example.com"}, defaultColorEnabled(), false},
		{[]string{"--color", "example.com"}, true, true},
		{[]string{"--no-color", "example.com"}, false, true},
		{[]string{"--no-color", "--color", "example.com"}, true, true},
	}
	for _, tc := range cases {
		c, err := parseArgs(tc.args)
		if err != nil {
			t.Errorf("parseArgs(%v): %v", tc.args, err)
			continue
		}
		if c.color != tc.wantColor || c.colorSet != tc.wantColorSet {
			t.Errorf("parseArgs(%v): color=%v colorSet=%v, want %v/%v",
				tc.args, c.color, c.colorSet, tc.wantColor, tc.wantColorSet)
		}
	}
}

func TestStddev(t *testing.T) {
	s := newStatistics()
	for _, d := range []time.Duration{10, 20, 10, 20} {
		s.add(probeResult{ok: true, latency: d * time.Millisecond})
	}
	if got := s.stddev(); got != 5*time.Millisecond {
		t.Fatalf("stddev = %v, want 5ms", got)
	}
}

func TestHelpVersionWithoutHost(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"--help"}, {"-V"}, {"--version"}} {
		c, err := parseArgs(args)
		if err != nil || (!c.showHelp && !c.showVersion) {
			t.Errorf("parseArgs(%v): c=%+v err=%v", args, c, err)
		}
	}
}

func TestParseArgsInvalid(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"--bogus", "example.com"},
		{"-p", "70000", "example.com"},
		{"-c", "-1", "example.com"},
		{"example.com", "80", "extra"},
	} {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestResolveTargetIPLiteral(t *testing.T) {
	r := newDNSResolver("", time.Second)
	c := &config{}
	got, err := resolveTarget("8.8.8.8", 4, r, time.Second, c)
	if err != nil || got != "8.8.8.8" {
		t.Fatalf("got %q, err %v", got, err)
	}
	if _, err := resolveTarget("::1", 4, r, time.Second, c); err == nil {
		t.Fatal("expected conflict error for IPv6 address with --ipv4")
	}
}

func TestJitterKeepsChronologicalOrder(t *testing.T) {
	s := newStatistics()
	for _, d := range []time.Duration{10, 20, 10, 20} {
		s.add(probeResult{ok: true, latency: d * time.Millisecond})
	}
	if got := s.jitter(); got != 10*time.Millisecond {
		t.Fatalf("jitter = %v, want 10ms", got)
	}
	if got := s.minLatency(); got != 10*time.Millisecond {
		t.Fatalf("min = %v", got)
	}
	if got := s.maxLatency(); got != 20*time.Millisecond {
		t.Fatalf("max = %v", got)
	}
}

func TestSplitHostPortDefault(t *testing.T) {
	for _, tc := range []struct{ in, host, port string }{
		{"1.1.1.1", "1.1.1.1", "53"},
		{"8.8.8.8:5353", "8.8.8.8", "5353"},
		{"[2606:4700:4700::1111]:853", "2606:4700:4700::1111", "853"},
		{"2606:4700:4700::1111", "2606:4700:4700::1111", "53"},
	} {
		h, p := splitHostPortDefault(tc.in, "53")
		if h != tc.host || p != tc.port {
			t.Errorf("splitHostPortDefault(%q) = %q,%q", tc.in, h, p)
		}
	}
	if _, err := net.ResolveIPAddr("ip", "8.8.8.8"); err != nil {
		t.Fatal(err)
	}
}
