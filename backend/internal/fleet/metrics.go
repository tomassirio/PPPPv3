package fleet

import "github.com/prometheus/client_golang/prometheus"

// Collectors are the gauges that read this fleet: viewers and linked workers (consoles by state: the
// workers' /metrics). Register once.
func (f *Fleet) Collectors() []prometheus.Collector {
	count := func(n func() int) func() float64 {
		return func() float64 {
			f.mu.Lock()
			defer f.mu.Unlock()
			return float64(n())
		}
	}
	return []prometheus.Collector{
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "pppp_viewers", Help: "Open play sockets."},
			count(func() int {
				n := 0
				for _, c := range f.consoles {
					n += len(c.viewers)
				}
				return n
			})),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "pppp_workers", Help: "Workers linked to the brain."},
			count(func() int { return len(f.links) })),
	}
}
