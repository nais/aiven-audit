package aivensync

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type AivenEvent struct {
	ID          string         `json:"log_entry_id"`
	Actor       string         `json:"actor"`
	ActorUserID string         `json:"actor_user_id"`
	EventType   string         `json:"event_type"`
	Summary     string         `json:"summary"`
	ServiceID   string         `json:"service_id"`
	ProjectID   string         `json:"project_id"`
	CreateTime  time.Time      `json:"create_time"`
	Metadata    map[string]any `json:"metadata"`
}

type AivenEventLogs struct {
	Events []*AivenEvent `json:"events"`
	Next   string        `json:"next"`
}

// cursor is mutually exclusive with order_by and from_time in the Aiven API
type eventLogsRequest struct {
	Limit    int    `json:"limit"`
	OrderBy  string `json:"order_by,omitempty"`
	FromTime string `json:"from_time,omitempty"`
	Cursor   string `json:"cursor,omitempty"`
}

type AivenTransport struct {
	aivenToken string
}

func (at AivenTransport) Client() *http.Client {
	return &http.Client{Transport: at}
}

func (at AivenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+at.aivenToken)
	return http.DefaultTransport.RoundTrip(req)
}

type AivenClient interface {
	GetProjectEventLogs(fromTime, cursor string) (*AivenEventLogs, error)
}

type aivenClient struct {
	client         *http.Client
	organizationID string
	projectName    string
}

func closeResponseBody(body io.ReadCloser) {
	err := body.Close()
	if err != nil {
		slog.With("subsystem", "app").Warn("Unable to close response body", "error", err)
	}
}

func (a *aivenClient) GetProjectEventLogs(fromTime, cursor string) (*AivenEventLogs, error) {
	requestBody := eventLogsRequest{Limit: 1000}
	if cursor != "" {
		requestBody.Cursor = cursor
	} else {
		requestBody.OrderBy = "create_time:asc"
		if fromTime != "" {
			requestBody.FromTime = fromTime
		}
	}

	payload, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://api.aiven.io/v1/organization/%s/project/%s/event-logs", a.organizationID, a.projectName)
	response, err := a.client.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}

	defer closeResponseBody(response.Body)

	err = checkForHttpError(response)
	if err != nil {
		return nil, err
	}

	eventLogs := &AivenEventLogs{}
	err = json.NewDecoder(response.Body).Decode(eventLogs)
	if err != nil {
		return nil, err
	}

	return eventLogs, nil
}

func NewAivenClient(token, organizationID, projectName string) AivenClient {
	client := &http.Client{
		Transport: AivenTransport{
			aivenToken: token,
		},
	}

	return &aivenClient{
		client:         client,
		organizationID: organizationID,
		projectName:    projectName,
	}
}

func checkForHttpError(response *http.Response) error {
	if response.StatusCode == http.StatusCreated || response.StatusCode == http.StatusOK || response.StatusCode == http.StatusAccepted {
		return nil
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("parse http error response body: %s", err)
	}

	return fmt.Errorf("http response: %d, message: %s", response.StatusCode, string(body))
}
