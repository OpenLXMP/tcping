package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var version = "1.0.0"

type config struct {
	host        string
	port        int
	family      int // 0=auto, 4=IPv4, 6=IPv6
	count       int // -1 = unlimited
	interval    time.Duration
	timeout     time.Duration
	dnsTimeout  time.Duration
	dnsServer   string
	color       bool
	colorSet    bool // whether --color/--no-color was explicitly given
	verbose     bool
	timestamp   bool
	chinese     bool
	showVersion bool
	showHelp    bool
}

func (c *config) tr(en, zh string) string {
	if c.chinese {
		return zh
	}
	return en
}

func (c *config) dnsServerLabel() string {
	if strings.TrimSpace(c.dnsServer) == "" {
		return c.tr("system default", "系统默认")
	}
	return c.dnsServer
}

var valueFlags = map[string]string{
	"--count": "count", "-c": "count", "-n": "count",
	"--port": "port", "-p": "port",
	"--interval": "interval", "-t": "interval",
	"--timeout": "timeout", "-w": "timeout",
	"--dns-timeout": "dnstimeout",
	"--dns-server":  "dnsserver", "-s": "dnsserver",
	"--lang":        "lang", "-L": "lang",
}

var boolFlags = map[string]string{
	"--help": "help", "-h": "help",
	"--version": "version", "-V": "version",
	"--ipv4": "ipv4", "-4": "ipv4",
	"--ipv6": "ipv6", "-6": "ipv6",
	"--color": "color", "--no-color": "nocolor",
	"--verbose": "verbose", "-v": "verbose",
	"--timestamp": "timestamp", "-D": "timestamp",
	"--chinese": "chinese", "--cn": "chinese",
}

const helpTextEN = `tcping - lightweight TCP connectivity tester (v1.0.0)

Usage:
  tcping [options] <host> [port]

Options:
  -4, --ipv4              force IPv4
  -6, --ipv6              force IPv6
  -c, -n, --count N       number of requests, 0 means unlimited (default: unlimited)
  -p, --port PORT         target port 1-65535 (default: 80)
  -t, --interval MS       interval between requests (default: 1000)
  -w, --timeout MS        connection timeout (default: 1000)
      --dns-timeout MS    DNS resolution timeout (default: 1500)
  -s, --dns-server S      DNS server: 1.1.1.1, 8.8.8.8:53, udp://,
                          tcp://, tls:// (DoT), https:// (DoH)
      --color             force colored output on
      --no-color          disable colored output (or set NO_COLOR)
                          (auto-detected: off on legacy Windows console)
      --chinese, --cn     print output in Chinese (default: English)
  -L, --lang LANG         output language: en or zh (default: en)
  -v, --verbose           verbose mode (jitter and connection details)
  -D, --timestamp         prefix each result with yyyy-mm-dd hh:mm:ss
  -V, --version           show version
  -h, --help              show this help

Examples:
  tcping -c 3 example.com
  tcping 8.8.8.8 53
  tcping -c 5 -t 500 -w 800 example.com 443
  tcping -6 -v -D --dns-server 1.1.1.1 ipv6.google.com
  tcping --dns-server https://cloudflare-dns.com/dns-query -c 3 example.com

Notes:
  Auto mode queries both A and AAAA records and prefers IPv4.
  Press Ctrl+C to stop and print the current statistics.
`

const helpTextZH = `tcping - 轻量级 TCP 连接测试工具 (v1.0.0)

用法:
  tcping [选项] <主机> [端口]

选项:
  -4, --ipv4              强制使用 IPv4
  -6, --ipv6              强制使用 IPv6
  -c, -n, --count N       发送请求次数，0 表示无限（默认无限）
  -p, --port PORT         目标端口 1-65535（默认 80）
  -t, --interval MS       请求间隔（毫秒），默认 1000
  -w, --timeout MS        连接超时（毫秒），默认 1000
      --dns-timeout MS    DNS 解析超时（毫秒），默认 1500
  -s, --dns-server S      DNS 服务器；支持 1.1.1.1、8.8.8.8:53、
                          udp://、tcp://、tls://(DoT)、https://(DoH)
      --color             强制启用彩色输出
      --no-color          关闭彩色输出（也可用 NO_COLOR 环境变量）
                          （自动检测：传统 Windows 控制台下默认关闭）
      --chinese, --cn     以中文输出（默认英文）
  -L, --lang LANG         输出语言：en 或 zh（默认 en）
  -v, --verbose           详细模式（含抖动与连接信息）
  -D, --timestamp         每条结果前显示 yyyy-mm-dd hh:mm:ss
  -V, --version           显示版本信息
  -h, --help              显示帮助信息

示例:
  tcping --cn -c 3 example.com
  tcping 8.8.8.8 53
  tcping -c 5 -t 500 -w 800 example.com 443
  tcping -6 -v -D --dns-server 1.1.1.1 ipv6.google.com
  tcping --dns-server https://cloudflare-dns.com/dns-query -c 3 example.com

说明:
  auto 模式会同时查询 A / AAAA 记录，并优先选用 IPv4。
  按 Ctrl+C 可随时停止并输出当前统计。
`

func detectChinese(args []string) bool {
	zh := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--chinese", "--cn":
			zh = true
		case "--lang=zh":
			zh = true
		case "--lang=en":
			zh = false
		case "--lang", "-L":
			if i+1 < len(args) {
				v := strings.ToLower(args[i+1])
				zh = v == "zh" || v == "zh-cn" || v == "cn"
				i++
			}
		}
	}
	return zh
}

func main() {
	c, err := parseArgs(os.Args[1:])
	if err != nil {
		fallback := &config{chinese: detectChinese(os.Args[1:])}
		fmt.Fprintln(os.Stderr, fallback.tr("error:", "参数错误:"), err)
		fmt.Fprintln(os.Stderr, fallback.tr("use -h for help", "使用 -h 查看帮助"))
		os.Exit(2)
	}
	if c.showVersion {
		fmt.Printf("tcping %s\n", version)
		return
	}
	if c.showHelp {
		if c.chinese {
			fmt.Print(helpTextZH)
		} else {
			fmt.Print(helpTextEN)
		}
		return
	}

	// An explicit --color always wins; otherwise NO_COLOR disables colors.
	colorOn := c.color
	if !c.colorSet && os.Getenv("NO_COLOR") != "" {
		colorOn = false
	}
	p := painter{enabled: colorOn}
	resolver := newDNSResolver(c.dnsServer, c.dnsTimeout)
	ip, err := resolveTarget(c.host, c.family, resolver, c.dnsTimeout, c)
	if err != nil {
		fmt.Fprintln(os.Stderr, p.red(err.Error()))
		os.Exit(1)
	}
	printDNSInfo(c, ip, p)
	run(c, ip, p)
}

func parseArgs(args []string) (*config, error) {
	c := &config{
		port:       80,
		family:     0,
		count:      -1,
		interval:   1000 * time.Millisecond,
		timeout:    1000 * time.Millisecond,
		dnsTimeout: 1500 * time.Millisecond,
		color:      defaultColorEnabled(),
		chinese:    detectChinese(args),
	}
	var positional []string

	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--") {
			if eq := strings.IndexByte(a, '='); eq >= 0 {
				name, val := a[:eq], a[eq+1:]
				key, ok := valueFlags[name]
				if !ok {
					return nil, fmt.Errorf(c.tr("unknown option %s", "未知选项 %s"), name)
				}
				if err := applyValue(c, key, val); err != nil {
					return nil, err
				}
				continue
			}
			if key, ok := valueFlags[a]; ok {
				if i+1 >= len(args) {
					return nil, fmt.Errorf(c.tr("option %s requires a value", "选项 %s 缺少参数"), a)
				}
				i++
				if err := applyValue(c, key, args[i]); err != nil {
					return nil, err
				}
				continue
			}
			if key, ok := boolFlags[a]; ok {
				applyBool(c, key)
				continue
			}
			return nil, fmt.Errorf(c.tr("unknown option %s", "未知选项 %s"), a)
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			name := a[:2]
			if key, ok := valueFlags[name]; ok {
				val := ""
				if len(a) > 2 {
					val = a[2:]
				} else {
					if i+1 >= len(args) {
						return nil, fmt.Errorf(c.tr("option %s requires a value", "选项 %s 缺少参数"), name)
					}
					i++
					val = args[i]
				}
				if err := applyValue(c, key, val); err != nil {
					return nil, err
				}
				continue
			}
			if key, ok := boolFlags[name]; ok {
				applyBool(c, key)
				for _, ch := range a[2:] {
					k, ok := boolFlags["-"+string(ch)]
					if !ok {
						return nil, fmt.Errorf(c.tr("unknown option -%c", "未知选项 -%c"), ch)
					}
					applyBool(c, k)
				}
				continue
			}
			return nil, fmt.Errorf(c.tr("unknown option %s", "未知选项 %s"), a)
		}
		positional = append(positional, a)
	}

	if c.showHelp || c.showVersion {
		return c, nil
	}
	if len(positional) == 0 {
		return nil, fmt.Errorf(c.tr("missing target host", "缺少目标主机"))
	}
	if len(positional) > 2 {
		return nil, fmt.Errorf(c.tr("too many arguments: %s", "参数过多: %s"), strings.Join(positional[2:], " "))
	}
	c.host = positional[0]
	if len(positional) == 2 {
		port, err := strconv.Atoi(positional[1])
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf(c.tr("invalid port: %s", "无效端口: %s"), positional[1])
		}
		c.port = port
	}
	return c, nil
}

func applyValue(c *config, key, val string) error {
	switch key {
	case "count":
		n, err := strconv.Atoi(val)
		if err != nil || n < 0 {
			return fmt.Errorf(c.tr("invalid count: %s", "无效次数: %s"), val)
		}
		if n == 0 {
			c.count = -1
		} else {
			c.count = n
		}
	case "port":
		p, err := strconv.Atoi(val)
		if err != nil || p < 1 || p > 65535 {
			return fmt.Errorf(c.tr("invalid port: %s", "无效端口: %s"), val)
		}
		c.port = p
	case "interval":
		n, err := strconv.Atoi(val)
		if err != nil || n < 0 {
			return fmt.Errorf(c.tr("invalid interval: %s", "无效间隔: %s"), val)
		}
		c.interval = time.Duration(n) * time.Millisecond
	case "timeout":
		n, err := strconv.Atoi(val)
		if err != nil || n <= 0 {
			return fmt.Errorf(c.tr("invalid timeout: %s", "无效超时: %s"), val)
		}
		c.timeout = time.Duration(n) * time.Millisecond
	case "dnstimeout":
		n, err := strconv.Atoi(val)
		if err != nil || n <= 0 {
			return fmt.Errorf(c.tr("invalid DNS timeout: %s", "无效 DNS 超时: %s"), val)
		}
		c.dnsTimeout = time.Duration(n) * time.Millisecond
	case "dnsserver":
		c.dnsServer = val
	case "lang":
		v := strings.ToLower(val)
		if v == "zh" || v == "zh-cn" || v == "cn" {
			c.chinese = true
		} else if v == "en" || v == "en-us" {
			c.chinese = false
		} else {
			return fmt.Errorf(c.tr("invalid language: %s (use en or zh)", "无效语言: %s（使用 en 或 zh）"), val)
		}
	}
	return nil
}

func applyBool(c *config, key string) {
	switch key {
	case "help":
		c.showHelp = true
	case "version":
		c.showVersion = true
	case "ipv4":
		c.family = 4
	case "ipv6":
		c.family = 6
	case "color":
		c.color = true
		c.colorSet = true
	case "nocolor":
		c.color = false
		c.colorSet = true
	case "verbose":
		c.verbose = true
	case "timestamp":
		c.timestamp = true
	case "chinese":
		c.chinese = true
	}
}
