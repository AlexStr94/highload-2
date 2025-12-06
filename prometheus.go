package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	TotalRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status"},
	)

	ResponseSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "Size of responses",
			Buckets: prometheus.ExponentialBuckets(100, 2, 10), // от 100 B до 50 KB
		},
		[]string{"method", "endpoint", "status"},
	)
)

func init() {
	prometheus.MustRegister(TotalRequests)
	prometheus.MustRegister(RequestDuration)
	prometheus.MustRegister(ResponseSize)
}

// ---- Writer wrapper для перехвата статуса и размера ----

type metricsResponseWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (w *metricsResponseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *metricsResponseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.size += n
	return n, err
}

// ---- Middleware ----

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Время начала
		start := time.Now()

		// Обёртка
		mw := &metricsResponseWriter{ResponseWriter: w}

		// Получение шаблона маршрута, а НЕ фактического URL
		route := mux.CurrentRoute(r)
		endpoint, err := route.GetPathTemplate()
		if err != nil {
			endpoint = "unknown"
		}

		// Вызов следующего хендлера
		next.ServeHTTP(mw, r)

		// Метки
		method := r.Method
		status := strconv.Itoa(mw.status)

		// Метрики
		TotalRequests.WithLabelValues(method, endpoint, status).Inc()
		RequestDuration.WithLabelValues(method, endpoint, status).Observe(time.Since(start).Seconds())
		ResponseSize.WithLabelValues(method, endpoint, status).Observe(float64(mw.size))
	})
}

// ---- Handler для /metrics ----

func MetricsHandler() http.Handler {
	return promhttp.Handler()
}
