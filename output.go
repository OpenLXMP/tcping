package main

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

type painter struct{ enabled bool }

func (p painter) wrap(code, s string) string {
	if !p.enabled || s == "" {
		return s
	}
	return code + s + "\033[0m"
}
func (p painter) bold(s string) string   { return p.wrap("\033[1m", s) }
func (p painter) red(s string) string    { return p.wrap("\033[31m", s) }
func (p painter) green(s string) string  { return p.wrap("\033[32m", s) }
func (p painter) yellow(s string) string { return p.wrap("\033[33m", s) }
func (p painter) cyan(s string) string   { return p.wrap("\033[36m", s) }
func (p painter) gray(s string) string   { return p.wrap("\033[90m", s) }

func ms(d time.Duration) string {
	return fmt.Sprintf("%.3f", float64(d)/float64(time.Millisecond))
}

func protocolOf(ip string) string {
	if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() != nil {
		return "IPv4"
	}
	return "IPv6"
}

func stamp(c *config) string {
	if !c.timestamp {
		return ""
	}
	return "[" + time.Now().Format("2006-01-02 15:04:05") + "] "
}

func printHeader(c *config, host, ip string, p painter) {
	fmt.Println(p.bold(c.tr(
		fmt.Sprintf("TCPING %s (%s) on port %d", host, ip, c.port),
		fmt.Sprintf("TCPING %s (%s) 使用 TCP 端口 %d", host, ip, c.port))))
}

// dnsInfoLine 在目标为域名且指定了自定义 DNS 服务器时生成解析提示。
func dnsInfoLine(c *config, ip string) string {
	if net.ParseIP(c.host) != nil || strings.TrimSpace(c.dnsServer) == "" {
		return ""
	}
	return c.tr(
		fmt.Sprintf("Resolved %s to %s using DNS server %s", c.host, ip, c.dnsServer),
		fmt.Sprintf("使用 DNS 服务器 %s 将 %s 解析为 %s", c.dnsServer, c.host, ip))
}

func printDNSInfo(c *config, ip string, p painter) {
	if line := dnsInfoLine(c, ip); line != "" {
		fmt.Println(p.gray(line))
	}
}

func printResult(c *config, r probeResult, ip string, p painter) {
	target := fmt.Sprintf("%s:%d", ip, c.port)
	if r.ok {
		line := c.tr(
			fmt.Sprintf("TCP reply from %s tcp_seq=%d time=%s ms", target, r.seq, ms(r.latency)),
			fmt.Sprintf("来自 %s 的 TCP 响应 tcp_seq=%d time=%s ms", target, r.seq, ms(r.latency)))
		fmt.Printf("%s%s\n", stamp(c), p.green(line))
		if c.verbose {
			fmt.Printf("%s    %s\n", stamp(c), p.gray(c.tr(
				"TCP handshake completed; connection closed immediately",
				"TCP 三次握手完成，连接已立即关闭")))
		}
		return
	}
	line := c.tr(
		fmt.Sprintf("TCP connect to %s failed: %s", target, friendlyError(c, r.err, c.timeout)),
		fmt.Sprintf("到 %s 的 TCP 连接失败: %s", target, friendlyError(c, r.err, c.timeout)))
	fmt.Printf("%s%s\n", stamp(c), p.red(line))
}

func friendlyError(c *config, err error, timeout time.Duration) string {
	if err == nil {
		return ""
	}
	timeoutEN := fmt.Sprintf("request timed out (>%dms)", timeout.Milliseconds())
	timeoutZH := fmt.Sprintf("请求超时 (>%d毫秒)", timeout.Milliseconds())
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return c.tr(timeoutEN, timeoutZH)
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "connection refused"):
		return c.tr("connection refused", "连接被拒绝")
	case strings.Contains(msg, "no route to host"):
		return c.tr("no route to host", "无路由到主机")
	case strings.Contains(msg, "network is unreachable"):
		return c.tr("network is unreachable", "网络不可达")
	case strings.Contains(msg, "i/o timeout"):
		return c.tr(timeoutEN, timeoutZH)
	default:
		return msg
	}
}

func stability(c *config, j time.Duration) string {
	v := float64(j) / float64(time.Millisecond)
	switch {
	case v < 1:
		return c.tr("network very stable", "网络非常稳定")
	case v < 5:
		return c.tr("network fairly stable", "网络较稳定")
	default:
		return c.tr("high network jitter", "网络抖动较大")
	}
}

func printSummary(c *config, host, ip string, s *statistics, p painter) {
	fmt.Println()
	fmt.Println(p.bold(fmt.Sprintf("--- %s tcping %s ---", host, c.tr("statistics", "统计"))))

	packetLine := c.tr(
		fmt.Sprintf("%d packets transmitted, %d packets received, %.1f%% packet loss", s.sent, s.received, s.lossPercent()),
		fmt.Sprintf("已发送 %d 个数据包，已接收 %d 个数据包，丢包率 %.1f%%", s.sent, s.received, s.lossPercent()))
	switch {
	case s.lossPercent() == 0:
		fmt.Println(p.green(packetLine))
	case s.lossPercent() < 10:
		fmt.Println(p.yellow(packetLine))
	default:
		fmt.Println(p.red(packetLine))
	}

	if s.received > 0 {
		values := fmt.Sprintf("%s/%s/%s/%s", ms(s.minLatency()), ms(s.avgLatency()), ms(s.maxLatency()), ms(s.stddev()))
		fmt.Println(c.tr(
			"round-trip min/avg/max/stddev = "+values+" ms",
			"往返时间 最小/平均/最大/标准差 = "+values+" 毫秒"))
		if c.verbose {
			fmt.Println(c.tr(
				fmt.Sprintf("jitter = %s ms [%s]", ms(s.jitter()), stability(c, s.jitter())),
				fmt.Sprintf("抖动 = %s 毫秒 [%s]", ms(s.jitter()), stability(c, s.jitter()))))
			fmt.Println(p.gray(c.tr(
				fmt.Sprintf("protocol: %s | timeout: %dms | interval: %dms | DNS: %s",
					protocolOf(ip), c.timeout.Milliseconds(), c.interval.Milliseconds(), c.dnsServerLabel()),
				fmt.Sprintf("协议: %s | 超时: %d毫秒 | 间隔: %d毫秒 | DNS: %s",
					protocolOf(ip), c.timeout.Milliseconds(), c.interval.Milliseconds(), c.dnsServerLabel()))))
		}
		return
	}
	fmt.Println(p.red(c.tr(
		"no successful connections; check target, port and network connectivity",
		"未收到任何成功连接，请检查目标、端口与网络连通性")))
}
