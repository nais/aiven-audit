package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	EventLogsSyncCounter prometheus.Counter
	SyncsTotal           *prometheus.CounterVec
}

func SetupMetrics() *Metrics {
	m := &Metrics{
		EventLogsSyncCounter: promauto.NewCounter(prometheus.CounterOpts{
			Namespace: "aivenaudit",
			Name:      "event_logs_synced_total",
			Help:      "The total number of synchronized event logs",
		}),
		SyncsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Namespace: "aivenaudit",
			Name:      "syncs_total",
			Help:      "The total number of sync runs by status",
		}, []string{"status"}),
	}

	return m
}

func Handlers(mux *http.ServeMux) {
	mux.Handle("/metrics", promhttp.Handler())
}
