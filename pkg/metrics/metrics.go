// Package metrics
package metrics

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var (
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)
)

var once sync.Once

func Init() {
	once.Do(func() {
		registerOrIgnore(collectors.NewGoCollector())
		registerOrIgnore(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

		registerOrIgnore(HTTPRequestsTotal)
		registerOrIgnore(HTTPRequestDuration)
	})
}

func registerOrIgnore(c prometheus.Collector) {
	err := prometheus.Register(c)
	if err != nil {
		if _, ok := err.(prometheus.AlreadyRegisteredError); ok {
			return
		}
		panic(err)
	}
}
