package main

import (
	"math"
	"time"
)

type probeResult struct {
	seq     int
	ok      bool
	latency time.Duration
	err     error
}

type statistics struct {
	sent      int
	received  int
	latencies []time.Duration
	start     time.Time
	end       time.Time
}

func newStatistics() *statistics {
	return &statistics{start: time.Now()}
}

func (s *statistics) add(r probeResult) {
	s.sent++
	s.end = time.Now()
	if r.ok {
		s.received++
		s.latencies = append(s.latencies, r.latency)
	}
}

func (s *statistics) lossPercent() float64 {
	if s.sent == 0 {
		return 0
	}
	return float64(s.sent-s.received) / float64(s.sent) * 100
}

func (s *statistics) minLatency() time.Duration {
	if len(s.latencies) == 0 {
		return 0
	}
	m := s.latencies[0]
	for _, d := range s.latencies {
		if d < m {
			m = d
		}
	}
	return m
}

func (s *statistics) maxLatency() time.Duration {
	if len(s.latencies) == 0 {
		return 0
	}
	m := s.latencies[0]
	for _, d := range s.latencies {
		if d > m {
			m = d
		}
	}
	return m
}

func (s *statistics) avgLatency() time.Duration {
	if len(s.latencies) == 0 {
		return 0
	}
	var sum time.Duration
	for _, d := range s.latencies {
		sum += d
	}
	return sum / time.Duration(len(s.latencies))
}

// stddev 为总体标准差，与 ping 输出的 stddev 口径一致。
func (s *statistics) stddev() time.Duration {
	if len(s.latencies) < 2 {
		return 0
	}
	avg := s.avgLatency()
	var sum float64
	for _, d := range s.latencies {
		diff := float64(d - avg)
		sum += diff * diff
	}
	return time.Duration(math.Sqrt(sum / float64(len(s.latencies))))
}

// jitter 采用相邻 RTT 差值绝对值的平均值，直观反映网络抖动。
func (s *statistics) jitter() time.Duration {
	if len(s.latencies) < 2 {
		return 0
	}
	var sum time.Duration
	for i := 1; i < len(s.latencies); i++ {
		d := s.latencies[i] - s.latencies[i-1]
		if d < 0 {
			d = -d
		}
		sum += d
	}
	return sum / time.Duration(len(s.latencies)-1)
}
