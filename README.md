# tcping

[English documentation](README.en.md)

轻量级、高效的 TCP 连接测试工具。通过 TCP 三次握手耗时衡量连通性与延迟，不依赖 ICMP。

- 零外部依赖，单个可执行文件，开箱即用
- 支持 IPv4 / IPv6、域名智能解析
- 支持自定义 DNS 服务器：UDP / TCP / DoT / DoH
- 彩色输出、详细模式、时间戳、抖动统计
- **默认英文输出**，加 `--chinese` / `--cn` / `--lang zh` 切换为中文
- 输出样式参考系统 `ping`
- 跨平台、多架构

## 快速开始

```bash
make build
./bin/tcping -c 3 openlxmp.com
./bin/tcping --cn -c 3 openlxmp.com     # 中文输出
```

## 命令行选项

| 短选项 | 长选项 | 描述 | 默认值 |
| --- | --- | --- | --- |
| `-4` | `--ipv4` | 强制使用 IPv4 | 自动检测 |
| `-6` | `--ipv6` | 强制使用 IPv6 | 自动检测 |
| `-c` / `-n` | `--count` | 发送请求次数，`0` 表示无限 | 无限 |
| `-p` | `--port` | 目标端口 1-65535 | 80 |
| `-t` | `--interval` | 请求间隔（毫秒） | 1000 |
| `-w` | `--timeout` | 连接超时（毫秒） | 1000 |
| | `--dns-timeout` | DNS 解析超时（毫秒） | 1500 |
| `-s` | `--dns-server` | 指定 DNS 服务器 | 系统默认 |
| | `--color` | 强制启用彩色输出 | 自动检测 |
| | `--no-color` | 关闭彩色输出 | — |
| | `--chinese` / `--cn` | 以中文输出 | 关闭 |
| `-L` | `--lang` | 输出语言：`en` 或 `zh` | `en` |
| `-v` | `--verbose` | 详细模式（含抖动与连接信息） | 关闭 |
| `-D` | `--timestamp` | 每条结果前显示时间戳 | 关闭 |
| `-V` | `--version` | 显示版本信息 | — |
| `-h` | `--help` | 显示帮助信息（跟随语言设置） | — |

## DNS 服务器格式

| 形式 | 示例 | 协议 |
| --- | --- | --- |
| 裸 IP / 域名 | `1.1.1.1`、`dns.example.com` | UDP :53 |
| `IP:PORT` | `8.8.8.8:53` | UDP |
| `udp://` | `udp://1.1.1.1:53` | UDP |
| `tcp://` | `tcp://8.8.8.8:53` | TCP |
| `tls://` / `dot://` | `tls://1.1.1.1:853` | DNS over TLS |
| `https://` | `https://cloudflare-dns.com/dns-query` | DNS over HTTPS |

## 使用示例

```bash
# 类似 ping 的默认英文输出
tcping -c 3 openlxmp.com

# 中文输出
tcping --cn -c 3 openlxmp.com
tcping --lang zh -c 3 openlxmp.com

# 详细模式 + 时间戳 + 关闭颜色
tcping -v -D --no-color -c 10 example.com 443

# 每 200ms 一次，超时 300ms，高频探测
tcping -t 200 -w 300 -c 20 127.0.0.1 8080

# 通过 Cloudflare DoH 解析域名
tcping --dns-server https://cloudflare-dns.com/dns-query -c 3 example.com

# 无限测试，Ctrl+C 停止并输出统计
tcping example.com 443
```

## 输出示例（默认英文）

```
TCPING openlxmp.com (1.2.3.4) on port 443
TCP reply from 1.2.3.4:443 tcp_seq=0 time=23.931 ms
TCP reply from 1.2.3.4:443 tcp_seq=1 time=21.432 ms
TCP reply from 1.2.3.4:443 tcp_seq=2 time=23.641 ms

--- openlxmp.com tcping statistics ---
3 packets transmitted, 3 packets received, 0.0% packet loss
round-trip min/avg/max/stddev = 21.432/23.001/23.931/1.116 ms
```

## 输出示例（中文，`--cn`）

```
TCPING openlxmp.com (1.2.3.4) 使用 TCP 端口 443
来自 1.2.3.4:443 的 TCP 响应 tcp_seq=0 time=23.931 ms
来自 1.2.3.4:443 的 TCP 响应 tcp_seq=1 time=21.432 ms
来自 1.2.3.4:443 的 TCP 响应 tcp_seq=2 time=23.641 ms

--- openlxmp.com tcping 统计 ---
已发送 3 个数据包，已接收 3 个数据包，丢包率 0.0%
往返时间 最小/平均/最大/标准差 = 21.432/23.001/23.931/1.116 毫秒
```

## 环境变量

- `NO_COLOR`：设置后自动关闭彩色输出，等价于 `--no-color`（显式加 `--color` 可覆盖它）。

## 交叉编译

```bash
make release     # 输出 bin/ 下全部平台与架构的二进制
```

覆盖 Linux（amd64 / arm64 / 386 / arm / loong64）、Windows（amd64 / arm64 / 386）、macOS（amd64 / arm64）。

二进制命名规则为 `tcping-<系统>-<架构>`（Windows 额外带 `.exe`）。不带后缀的 `tcping` 是构建机器本机的版本，**不能**在其他系统上运行。请务必选择与自己系统和 CPU 匹配的文件：
- Linux x86_64 → `tcping-linux-amd64`
- Windows x86_64 → `tcping-windows-amd64.exe`
- macOS Apple Silicon → `tcping-darwin-arm64`

## 说明

- 默认输出英文；只有显式添加 `--chinese`、`--cn`、`--lang zh`（或 `-L zh`）才输出中文。
- `auto` 模式同时查询 A 与 AAAA 记录，优先选用 IPv4 以获得最广泛的兼容性；如需指定协议请使用 `-4` / `-6`。
- `stddev` 为延迟总体标准差，与系统 `ping` 口径一致；`jitter` 为相邻 RTT 差值绝对值的平均值，在详细模式（`-v`）下显示。
- 当目标是域名且指定了自定义 DNS 服务器时，测试开始前会提示所用的 DNS 服务器与解析出的 IP。
- 彩色输出使用 ANSI 转义序列。颜色会自动检测：Unix 终端默认开启；传统 Windows `cmd.exe` 会尝试启用虚拟终端模式，失败则自动关闭，避免输出乱码方框。在 Windows Terminal、PowerShell 7、iTerm2 等现代终端下可正常显示颜色；如需强制开启用 `--color`，关闭用 `--no-color`。
