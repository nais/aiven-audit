package aivensync

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/nais/aiven-audit/pkg/metrics"
)

// without a marker we would replay the full 30 day retention window on every restart
const coldStartWindow = 10 * time.Minute

type AivenSync struct {
	lastAckedTime time.Time
	ackedIDs      map[string]struct{}
	client        AivenClient
	metrics       *metrics.Metrics
}

func NewAivenSync(aivenToken, organizationID, projectName string, m *metrics.Metrics) AivenSync {
	return AivenSync{
		ackedIDs: make(map[string]struct{}),
		client:   NewAivenClient(aivenToken, organizationID, projectName),
		metrics:  m,
	}
}

func (as *AivenSync) Synchronize() error {
	status := "success"
	defer func() {
		as.metrics.SyncsTotal.WithLabelValues(status).Inc()
	}()

	fromTime := time.Now().Add(-coldStartWindow).UTC().Format(time.RFC3339)
	if !as.lastAckedTime.IsZero() {
		fromTime = as.lastAckedTime.UTC().Format(time.RFC3339Nano)
	}

	cursor := ""
	for {
		eventLogs, err := as.client.GetProjectEventLogs(fromTime, cursor)
		if err != nil {
			status = "error"
			return fmt.Errorf("get project event logs: %w", err)
		}

		for _, event := range eventLogs.Events {
			if !as.shouldEmit(event) {
				continue
			}

			slog.With("subsystem", "audit").Info(
				event.Summary,
				"actor", event.Actor,
				"actorUserId", event.ActorUserID,
				"eventType", event.EventType,
				"projectName", event.ProjectID,
				"serviceName", event.ServiceID,
				"time", event.CreateTime,
			)
			as.ack(event)
			as.metrics.EventLogsSyncCounter.Inc()
		}

		if eventLogs.Next == "" {
			return nil
		}
		cursor = eventLogs.Next
	}
}

func (as *AivenSync) shouldEmit(event *AivenEvent) bool {
	if as.lastAckedTime.IsZero() {
		return true
	}

	if event.CreateTime.Before(as.lastAckedTime) {
		return false
	}

	if event.CreateTime.Equal(as.lastAckedTime) {
		_, seen := as.ackedIDs[event.ID]
		return !seen
	}

	return true
}

func (as *AivenSync) ack(event *AivenEvent) {
	if event.CreateTime.After(as.lastAckedTime) {
		as.lastAckedTime = event.CreateTime
		as.ackedIDs = make(map[string]struct{})
	}

	as.ackedIDs[event.ID] = struct{}{}
}
