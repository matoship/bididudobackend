package middleware

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bididudobackend/server/internal/metrics"
)

type MetricsMiddleware struct {
	recorder *metrics.Recorder
}

func NewMetricsMiddleware(recorder *metrics.Recorder) *MetricsMiddleware {
	return &MetricsMiddleware{recorder: recorder}
}

func (m *MetricsMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := c.Writer.Status()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		m.recorder.RequestsTotal.WithLabelValues(path, c.Request.Method, httpStatusLabel(status)).Inc()
		m.recorder.RequestLatency.WithLabelValues(path, c.Request.Method).Observe(float64(time.Since(start).Milliseconds()))
	}
}

func httpStatusLabel(status int) string {
	switch {
	case status >= 500:
		return "5xx"
	case status >= 400:
		return "4xx"
	case status >= 300:
		return "3xx"
	case status >= 200:
		return "2xx"
	default:
		return "1xx"
	}
}
