package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func run(c *config, ip string, p painter) {
	addr := net.JoinHostPort(ip, strconv.Itoa(c.port))
	printHeader(c, c.host, ip, p)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)

	stats := newStatistics()
	stopped := false
	for seq := 0; ; seq++ {
		if c.count > 0 && seq >= c.count {
			break
		}

		start := time.Now()
		conn, err := net.DialTimeout("tcp", addr, c.timeout)
		latency := time.Since(start)
		r := probeResult{seq: seq, ok: err == nil, latency: latency, err: err}
		if err == nil {
			_ = conn.Close()
		}
		stats.add(r)
		printResult(c, r, ip, p)

		if c.count > 0 && seq+1 >= c.count {
			break
		}

		timer := time.NewTimer(c.interval)
		select {
		case <-sig:
			if !timer.Stop() {
				<-timer.C
			}
			stopped = true
		case <-timer.C:
		}
		if stopped {
			break
		}
	}

	if stopped {
		fmt.Println()
		fmt.Println(p.yellow(c.tr(
			"received interrupt signal, printing current statistics...",
			"收到中断信号，输出当前统计...")))
	}
	printSummary(c, c.host, ip, stats, p)
}
