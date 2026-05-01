package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "usop_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path", "status_code"})

	HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "usop_http_requests_total",
		Help: "Total number of HTTP requests.",
	}, []string{"method", "path", "status_code"})

	SMSSendTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "usop_sms_send_total",
		Help: "Total SMS send attempts.",
	}, []string{"provider", "status", "tenant"})

	SMSSendDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "usop_sms_send_duration_seconds",
		Help:    "Time to dispatch an SMS to provider.",
		Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
	}, []string{"provider"})

	ProviderHealthStatus = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "usop_provider_health_status",
		Help: "Provider health status: 1=healthy, 0=unhealthy.",
	}, []string{"provider", "tenant"})

	ProviderCreditBalance = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "usop_provider_credit_balance",
		Help: "Provider credit balance per tenant.",
	}, []string{"provider", "tenant"})

	QueueDepth = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "usop_queue_depth",
		Help: "Number of messages in each stream.",
	}, []string{"stream"})

	RetryAttemptsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "usop_retry_attempts_total",
		Help: "Total retry attempts.",
	}, []string{"provider", "reason"})

	DLQMessagesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "usop_dlq_messages_total",
		Help: "Total messages moved to dead-letter queue.",
	}, []string{"provider"})

	ActiveTenantsTotal = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "usop_active_tenants_total",
		Help: "Number of active tenants.",
	})
)
