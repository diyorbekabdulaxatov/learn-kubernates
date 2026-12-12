package main

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Registered once, at program start. promauto adds them to the default
// registry, which /metrics serves together with Go runtime metrics.
var (
	httpRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "HTTP requests handled, by route, method and status code.",
		},
		[]string{"handler", "method", "code"},
	)

	httpDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Time spent handling HTTP requests, by route.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"handler", "method", "code"},
	)

	appInfo = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "app_info",
			Help: "Always 1. The version label tells which build is running.",
		},
		[]string{"version"},
	)
)

func init() {
	appInfo.WithLabelValues(version).Set(1)
}

// instrument wraps a handler so every request is counted and timed
// under the given route name.
func instrument(route string, h http.HandlerFunc) http.Handler {
	labels := prometheus.Labels{"handler": route}
	return promhttp.InstrumentHandlerDuration(
		httpDuration.MustCurryWith(labels),
		promhttp.InstrumentHandlerCounter(httpRequests.MustCurryWith(labels), h),
	)
}

func metricsHandler() http.Handler {
	return promhttp.Handler()
}
