package obs

import (
	"github.com/prometheus/client_golang/prometheus"
)

// Capped vec wrappers: the public methods take plain label values, run the
// tuple through the shared limiter and DROP the sample (counting the drop
// in testorama_metric_series_capped_total{metric}) when the cap is
// reached. A nil wrapper is valid and absorbs every call — call sites
// never nil-check. The capped_total warning series is a plain counter vec
// on purpose: it must never be capped itself, or the warning about the
// flood would drown in the flood.

// CappedCounterVec is a counter vec behind the cardinality cap.
type CappedCounterVec struct {
	vec    *prometheus.CounterVec
	name   string
	lim    *limiter
	capped *prometheus.CounterVec
}

func (c *CappedCounterVec) Add(delta float64, labelValues ...string) {
	if c == nil {
		return
	}
	if !c.lim.allow(c.name, labelValues) {
		c.capped.WithLabelValues(c.name).Inc()
		return
	}
	c.vec.WithLabelValues(labelValues...).Add(delta)
}

// Inc is Add(1).
func (c *CappedCounterVec) Inc(labelValues ...string) { c.Add(1, labelValues...) }

// CappedGaugeVec is a gauge vec behind the cardinality cap.
type CappedGaugeVec struct {
	vec    *prometheus.GaugeVec
	name   string
	lim    *limiter
	capped *prometheus.CounterVec
}

func (g *CappedGaugeVec) Set(v float64, labelValues ...string) {
	if g == nil {
		return
	}
	if !g.lim.allow(g.name, labelValues) {
		g.capped.WithLabelValues(g.name).Inc()
		return
	}
	g.vec.WithLabelValues(labelValues...).Set(v)
}

func (g *CappedGaugeVec) Add(delta float64, labelValues ...string) {
	if g == nil {
		return
	}
	if !g.lim.allow(g.name, labelValues) {
		g.capped.WithLabelValues(g.name).Inc()
		return
	}
	g.vec.WithLabelValues(labelValues...).Add(delta)
}

// CappedHistogramVec is a histogram vec behind the cardinality cap.
type CappedHistogramVec struct {
	vec    *prometheus.HistogramVec
	name   string
	lim    *limiter
	capped *prometheus.CounterVec
}

func (h *CappedHistogramVec) Observe(v float64, labelValues ...string) {
	if h == nil {
		return
	}
	if !h.lim.allow(h.name, labelValues) {
		h.capped.WithLabelValues(h.name).Inc()
		return
	}
	h.vec.WithLabelValues(labelValues...).Observe(v)
}
