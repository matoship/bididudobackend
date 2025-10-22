package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Recorder struct {
	RequestsTotal        *prometheus.CounterVec
	RequestLatency       *prometheus.HistogramVec
	PresenceWrites       prometheus.Counter
	CalendarVersionChurn *prometheus.CounterVec
}

func New(namespace, subsystem string) *Recorder {
	rec := &Recorder{
		RequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "requests_total",
			Help:      "Total API requests",
		}, []string{"path", "method", "status"}),
		RequestLatency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "request_latency_ms",
			Help:      "Request latency in milliseconds",
			Buckets:   prometheus.ExponentialBuckets(5, 1.5, 8),
		}, []string{"path", "method"}),
		PresenceWrites: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "presence_writes_total",
			Help:      "Presence writes per minute",
		}),
		CalendarVersionChurn: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "calendar_version_writes_total",
			Help:      "Number of calendar version writes",
		}, []string{"calendar_id"}),
	}

	prometheus.MustRegister(rec.RequestsTotal, rec.RequestLatency, rec.PresenceWrites, rec.CalendarVersionChurn)
	return rec
}
