package main

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// ---- Metrics ứng dụng (expose ở GET /metrics, chỉ Prometheus nội bộ đọc được) ----
var (
	httpRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "notes",
		Subsystem: "http",
		Name:      "requests_total",
		Help:      "Tổng số request HTTP theo method, route và status code.",
	}, []string{"method", "route", "status"})

	httpDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "notes",
		Subsystem: "http",
		Name:      "request_duration_seconds",
		Help:      "Thời gian xử lý request HTTP (giây).",
		Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
	}, []string{"method", "route"})

	notesTotal = prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: "notes",
		Name:      "total",
		Help:      "Tổng số ghi chú hiện có trong database.",
	})

	notesCreated = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "notes",
		Name:      "created_total",
		Help:      "Tổng số ghi chú đã tạo.",
	})

	notesUpdated = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "notes",
		Name:      "updated_total",
		Help:      "Tổng số lần cập nhật ghi chú.",
	})

	notesDeleted = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "notes",
		Name:      "deleted_total",
		Help:      "Tổng số ghi chú đã xoá.",
	})
)

func init() {
	prometheus.MustRegister(httpRequests, httpDuration, notesTotal, notesCreated, notesUpdated, notesDeleted)
}

// metricsMiddleware ghi nhận số request + thời gian xử lý cho từng route.
func metricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		status := strconv.Itoa(c.Writer.Status())
		httpRequests.WithLabelValues(c.Request.Method, route, status).Inc()
		httpDuration.WithLabelValues(c.Request.Method, route).Observe(time.Since(start).Seconds())
	}
}

// metricsHandler trả về Prometheus text format tại /metrics.
func metricsHandler() gin.HandlerFunc {
	h := promhttp.Handler()
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
