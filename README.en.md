# tcping

A lightweight, high-performance TCP connectivity tester. It measures connectivity and latency through the TCP three-way handshake instead of ICMP.

- Zero external dependencies — a single, ready-to-run executable
- IPv4 / IPv6 support with smart domain resolution
- Custom DNS servers: UDP / TCP / DoT / DoH
- Colored output, verbose mode, timestamps, and jitter statistics
- **English output by default**; use `--chinese` / `--cn` / `--lang zh` for Chinese
- Output styled after the system `ping` command
- Cross-platform and multi-architecture

## Quick Start

```bash
make build
./bin/tcping -c 3 openlxmp.com
./bin/tcping --cn -c 3 openlxmp.com     # Chinese output
```

## Options

| Short | Long | Description | Default |
| --- | --- | --- | --- |
| `-4` | `--ipv4` | Force IPv4 | auto |
| `-6` | `--ipv6` | Force IPv6 | auto |
| `-c` / `-n` | `--count` | Number of requests; `0` means unlimited | unlimited |
| `-p` | `--port` | Target port, 1-65535 | 80 |
| `-t` | `--interval` | Interval between requests (ms) | 1000 |
| `-w` | `--timeout` | Connection timeout (ms) | 1000 |
| | `--dns-timeout` | DNS resolution timeout (ms) | 1500 |
| `-s` | `--dns-server` | DNS server to use | system default |
| | `--color` | Force colored output on | auto-detected |
| | `--no-color` | Disable colored output | — |
| | `--chinese` / `--cn` | Print output in Chinese | off |
| `-L` | `--lang` | Output language: `en` or `zh` | `en` |
| `-v` | `--verbose` | Verbose mode (jitter and connection details) | off |
| `-D` | `--timestamp` | Prefix each result with `yyyy-mm-dd hh:mm:ss` | off |
| `-V` | `--version` | Show version | — |
| `-h` | `--help` | Show help (follows the language setting) | — |

## DNS Server Formats

| Form | Example | Protocol |
| --- | --- | --- |
| Bare IP / hostname | `1.1.1.1`, `dns.example.com` | UDP :53 |
| `IP:PORT` | `8.8.8.8:53` | UDP |
| `udp://` | `udp://1.1.1.1:53` | UDP |
| `tcp://` | `tcp://8.8.8.8:53` | TCP |
| `tls://` / `dot://` | `tls://1.1.1.1:853` | DNS over TLS |
| `https://` | `https://cloudflare-dns.com/dns-query` | DNS over HTTPS |

## Examples

```bash
# Default English output, ping-style
tcping -c 3 openlxmp.com

# Chinese output
tcping --cn -c 3 openlxmp.com
tcping --lang zh -c 3 openlxmp.com

# Verbose mode with timestamps and no color
tcping -v -D --no-color -c 10 example.com 443

# High-frequency probing: 200ms interval, 300ms timeout
tcping -t 200 -w 300 -c 20 127.0.0.1 8080

# Resolve via Cloudflare DoH
tcping --dns-server https://cloudflare-dns.com/dns-query -c 3 example.com

# Short form for DNS server
tcping -s 8.8.8.8 -c 3 example.com

# Run continuously; press Ctrl+C to stop and print statistics
tcping example.com 443
```

## Sample Output (English, default)

```
TCPING openlxmp.com (1.2.3.4) on port 443
TCP reply from 1.2.3.4:443 tcp_seq=0 time=23.931 ms
TCP reply from 1.2.3.4:443 tcp_seq=1 time=21.432 ms
TCP reply from 1.2.3.4:443 tcp_seq=2 time=23.641 ms

--- openlxmp.com tcping statistics ---
3 packets transmitted, 3 packets received, 0.0% packet loss
round-trip min/avg/max/stddev = 21.432/23.001/23.931/1.116 ms
```

## Sample Output (Chinese, `--cn`)

```
TCPING openlxmp.com (1.2.3.4) 使用 TCP 端口 443
来自 1.2.3.4:443 的 TCP 响应 tcp_seq=0 time=23.931 ms

--- openlxmp.com tcping 统计 ---
已发送 3 个数据包，已接收 3 个数据包，丢包率 0.0%
往返时间 最小/平均/最大/标准差 = 21.432/23.001/23.931/1.116 毫秒
```

## Environment Variables

- `NO_COLOR`: when set, colored output is disabled (equivalent to `--no-color`); an explicit `--color` overrides it.

## Cross-Compilation

```bash
make release     # writes all platform binaries into bin/
```

Targets: Linux (amd64 / arm64 / 386 / arm / loong64), Windows (amd64 / arm64 / 386), macOS (amd64 / arm64).

Binaries are named `tcping-<os>-<arch>` (with `.exe` on Windows). The unsuffixed `tcping` file is the native build of the machine that produced it and will **not** run on other operating systems. Always pick the file that matches your OS and CPU architecture:
- Linux x86_64 → `tcping-linux-amd64`
- Windows x86_64 → `tcping-windows-amd64.exe`
- macOS Apple Silicon → `tcping-darwin-arm64`

## Notes

- Output is English by default. Chinese is printed only when `--chinese`, `--cn`, `--lang zh`, or `-L zh` is given.
- Auto mode queries both A and AAAA records and prefers IPv4 for the widest compatibility. Use `-4` / `-6` to force a protocol.
- `stddev` is the population standard deviation of the RTT samples, matching the convention used by `ping`. `jitter` is the mean absolute difference between consecutive RTTs and is shown in verbose mode (`-v`).
- When the target is a domain name and a custom DNS server is specified, a resolution notice (DNS server and resolved IP) is printed before probing begins.
- Colored output uses ANSI escape sequences and is auto-detected: enabled on Unix terminals; on the legacy Windows `cmd.exe` the tool tries to enable virtual terminal mode and falls back to no color if unsupported, so stray escape-code boxes never appear. Modern terminals (Windows Terminal, PowerShell 7, iTerm2) show colors correctly. Use `--color` to force on or `--no-color` to force off.

[中文文档](README.md)
