package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds all Prometheus metric collectors for the application.
type Metrics struct {
	// Connection metrics
	ActiveConnections    prometheus.Gauge
	TotalConnections     prometheus.Counter
	ConnectionErrors     prometheus.Counter
	ConnectionDuration   prometheus.Histogram

	// Worker pool metrics
	WorkerPoolTasksSubmitted prometheus.Counter
	WorkerPoolTasksSuccess   prometheus.Counter
	WorkerPoolTasksFailed    prometheus.Counter
	WorkerPoolTasksRejected  prometheus.Counter
	WorkerPoolQueueDepth     prometheus.Gauge
	WorkerPoolActiveWorkers  prometheus.Gauge
	WorkerPoolTaskDuration   prometheus.Histogram

	// Device metrics
	OnlineDevices    prometheus.Gauge
	TotalDevices     prometheus.Gauge
	DeviceHeartbeats prometheus.Counter

	// P2P metrics
	P2PHolePunchAttempts prometheus.Counter
	P2PHolePunchSuccess  prometheus.Counter
	P2PHolePunchDuration prometheus.Histogram
	P2PRelayConnections  prometheus.Gauge

	// Port forwarding metrics
	PortForwardRules       prometheus.Gauge
	PortForwardConnections prometheus.Gauge
	PortForwardErrors      prometheus.Counter
	PortForwardBytesRx     prometheus.Counter
	PortForwardBytesTx     prometheus.Counter

	// HTTP metrics
	HTTPRequestTotal    *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec

	// Cache metrics
	CacheHits   prometheus.Counter
	CacheMisses prometheus.Counter
	CacheSize   prometheus.Gauge

	registry *prometheus.Registry
}

// New creates and registers all Prometheus metrics.
func New() *Metrics {
	reg := prometheus.NewRegistry()
	reg.MustRegister(prometheus.NewGoCollector())
	reg.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))

	m := &Metrics{
		// Connection metrics
		ActiveConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "connection",
			Name:      "active",
			Help:      "Number of active connections",
		}),
		TotalConnections: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "connection",
			Name:      "total",
			Help:      "Total number of connections",
		}),
		ConnectionErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "connection",
			Name:      "errors",
			Help:      "Total number of connection errors",
		}),
		ConnectionDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "nlink",
			Subsystem: "connection",
			Name:      "duration_seconds",
			Help:      "Connection duration in seconds",
			Buckets:   prometheus.ExponentialBuckets(0.1, 2, 10),
		}),

		// Worker pool metrics
		WorkerPoolTasksSubmitted: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "worker_pool",
			Name:      "tasks_submitted_total",
			Help:      "Total number of tasks submitted to the worker pool",
		}),
		WorkerPoolTasksSuccess: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "worker_pool",
			Name:      "tasks_success_total",
			Help:      "Total number of successfully completed tasks",
		}),
		WorkerPoolTasksFailed: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "worker_pool",
			Name:      "tasks_failed_total",
			Help:      "Total number of failed tasks",
		}),
		WorkerPoolTasksRejected: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "worker_pool",
			Name:      "tasks_rejected_total",
			Help:      "Total number of rejected tasks (queue full)",
		}),
		WorkerPoolQueueDepth: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "worker_pool",
			Name:      "queue_depth",
			Help:      "Current number of tasks in the worker pool queue",
		}),
		WorkerPoolActiveWorkers: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "worker_pool",
			Name:      "active_workers",
			Help:      "Number of currently active workers",
		}),
		WorkerPoolTaskDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "nlink",
			Subsystem: "worker_pool",
			Name:      "task_duration_seconds",
			Help:      "Task execution duration in seconds",
			Buckets:   prometheus.ExponentialBuckets(0.001, 2, 12),
		}),

		// Device metrics
		OnlineDevices: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "device",
			Name:      "online",
			Help:      "Number of online devices",
		}),
		TotalDevices: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "device",
			Name:      "total",
			Help:      "Total number of registered devices",
		}),
		DeviceHeartbeats: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "device",
			Name:      "heartbeats_total",
			Help:      "Total number of device heartbeats received",
		}),

		// P2P metrics
		P2PHolePunchAttempts: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "p2p",
			Name:      "hole_punch_attempts_total",
			Help:      "Total number of hole punch attempts",
		}),
		P2PHolePunchSuccess: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "p2p",
			Name:      "hole_punch_success_total",
			Help:      "Total number of successful hole punches",
		}),
		P2PHolePunchDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "nlink",
			Subsystem: "p2p",
			Name:      "hole_punch_duration_seconds",
			Help:      "Hole punch duration in seconds",
			Buckets:   prometheus.ExponentialBuckets(0.1, 2, 10),
		}),
		P2PRelayConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "p2p",
			Name:      "relay_connections",
			Help:      "Number of active relay connections",
		}),

		// Port forwarding metrics
		PortForwardRules: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "port_forward",
			Name:      "rules",
			Help:      "Number of active port forwarding rules",
		}),
		PortForwardConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "port_forward",
			Name:      "connections",
			Help:      "Number of active port forwarding connections",
		}),
		PortForwardErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "port_forward",
			Name:      "errors_total",
			Help:      "Total number of port forwarding errors",
		}),
		PortForwardBytesRx: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "port_forward",
			Name:      "bytes_received_total",
			Help:      "Total bytes received through port forwarding",
		}),
		PortForwardBytesTx: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "port_forward",
			Name:      "bytes_transmitted_total",
			Help:      "Total bytes transmitted through port forwarding",
		}),

		// HTTP metrics
		HTTPRequestTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of HTTP requests",
		}, []string{"method", "path", "status"}),
		HTTPRequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "nlink",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request duration in seconds",
			Buckets:   prometheus.DefBuckets,
		}, []string{"method", "path", "status"}),

		// Cache metrics
		CacheHits: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "cache",
			Name:      "hits_total",
			Help:      "Total number of cache hits",
		}),
		CacheMisses: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "nlink",
			Subsystem: "cache",
			Name:      "misses_total",
			Help:      "Total number of cache misses",
		}),
		CacheSize: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "nlink",
			Subsystem: "cache",
			Name:      "size",
			Help:      "Current number of items in cache",
		}),

		registry: reg,
	}

	// Register all metrics
	reg.MustRegister(
		m.ActiveConnections,
		m.TotalConnections,
		m.ConnectionErrors,
		m.ConnectionDuration,
		m.WorkerPoolTasksSubmitted,
		m.WorkerPoolTasksSuccess,
		m.WorkerPoolTasksFailed,
		m.WorkerPoolTasksRejected,
		m.WorkerPoolQueueDepth,
		m.WorkerPoolActiveWorkers,
		m.WorkerPoolTaskDuration,
		m.OnlineDevices,
		m.TotalDevices,
		m.DeviceHeartbeats,
		m.P2PHolePunchAttempts,
		m.P2PHolePunchSuccess,
		m.P2PHolePunchDuration,
		m.P2PRelayConnections,
		m.PortForwardRules,
		m.PortForwardConnections,
		m.PortForwardErrors,
		m.PortForwardBytesRx,
		m.PortForwardBytesTx,
		m.HTTPRequestTotal,
		m.HTTPRequestDuration,
		m.CacheHits,
		m.CacheMisses,
		m.CacheSize,
	)

	return m
}

// Handler returns an HTTP handler that serves Prometheus metrics.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})
}

// Registry returns the Prometheus registry.
func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}
