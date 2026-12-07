package fleet

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	crashesTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "pppp_console_crashes_total", Help: "Console processes that ended without being asked to.",
	})
	writeFailures = promauto.NewCounter(prometheus.CounterOpts{
		Name: "pppp_write_failures_total", Help: "States that could not be written.",
	})
	streamBytes = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "pppp_stream_bytes_total", Help: "Bytes consoles sent, before the fan-out to viewers.",
	}, []string{"kind"})
)

// Collectors are the gauges that read this fleet: consoles by state, and viewers. Register once.
func (f *Fleet) Collectors() []prometheus.Collector {
	count := func(pick func(c *console) int) func() float64 {
		return func() float64 {
			f.mu.Lock()
			defer f.mu.Unlock()
			n := 0
			for _, c := range f.consoles {
				c.mu.Lock()
				n += pick(c)
				c.mu.Unlock()
			}
			return float64(n)
		}
	}
	b := func(x bool) int {
		if x {
			return 1
		}
		return 0
	}
	return []prometheus.Collector{
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "pppp_consoles", Help: "Consoles by state.", ConstLabels: prometheus.Labels{"state": "running"}},
			count(func(c *console) int { return b(c.conn != nil && !c.paused) })),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "pppp_consoles", Help: "Consoles by state.", ConstLabels: prometheus.Labels{"state": "paused"}},
			count(func(c *console) int { return b(c.conn != nil && c.paused) })),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "pppp_consoles", Help: "Consoles by state.", ConstLabels: prometheus.Labels{"state": "starting"}},
			count(func(c *console) int { return b(c.conn == nil) })),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "pppp_viewers", Help: "Open play sockets."},
			count(func(c *console) int { return len(c.viewers) })),
	}
}
