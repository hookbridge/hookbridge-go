package hookbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.hookbridge.io"
	defaultSendURL = "https://send.hookbridge.io"
	defaultTimeout = 30 * time.Second
	defaultRetries = 3
	// Version is the SDK version, sent in the User-Agent header.
	Version   = "3.0.0"
	userAgent = "hookbridge-go/" + Version
)

// Client is the HookBridge API client.
type Client struct {
	tokens     TokenSource
	baseURL    string
	sendURL    string
	httpClient *http.Client
	retries    int
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets a custom base URL for the management API.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimSuffix(baseURL, "/")
	}
}

// WithSendURL sets a custom base URL for the webhook send API.
func WithSendURL(sendURL string) Option {
	return func(c *Client) {
		c.sendURL = strings.TrimSuffix(sendURL, "/")
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithTimeout sets the request timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithRetries sets the number of retry attempts.
func WithRetries(retries int) Option {
	return func(c *Client) {
		c.retries = retries
	}
}

// NewClient creates a new HookBridge client.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, &ValidationError{APIError: &APIError{
			Code:    "VALIDATION_ERROR",
			Message: "api_key is required",
		}}
	}

	return newClient(staticTokenSource(apiKey), opts), nil
}

func newClient(tokens TokenSource, opts []Option) *Client {
	baseURL := strings.TrimSuffix(envOrDefault("HOOKBRIDGE_BASE_URL", defaultBaseURL), "/")
	sendURL := strings.TrimSuffix(envOrDefault("HOOKBRIDGE_SEND_URL", defaultSendURL), "/")

	c := &Client{
		tokens:  tokens,
		baseURL: baseURL,
		sendURL: sendURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		retries: defaultRetries,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

// Send sends a webhook to the specified endpoint.
func (c *Client) Send(ctx context.Context, req SendRequest) (*SendResponse, error) {
	var resp apiResponse[SendResponse]
	if err := c.doSend(ctx, http.MethodPost, "/v1/webhooks/send", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// SendEvent sends a typed event. Without an endpoint ID it is fanned out to every
// endpoint whose subscriptions match.
func (c *Client) SendEvent(ctx context.Context, req SendEventRequest) (*SendEventResponse, error) {
	var resp apiResponse[SendEventResponse]
	if err := c.doSend(ctx, http.MethodPost, "/v1/webhooks/send", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateEventType registers an event type in the project's catalog.
func (c *Client) CreateEventType(ctx context.Context, req CreateEventTypeRequest) (*EventType, error) {
	var resp apiResponse[EventType]
	if err := c.do(ctx, http.MethodPost, "/v1/event-types", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListEventTypes retrieves event types ordered by name.
func (c *Client) ListEventTypes(ctx context.Context, filter *EventTypesFilter) (*ListEventTypesResponse, error) {
	path := appendQuery("/v1/event-types", func(query url.Values) {
		if filter == nil {
			return
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
		setString(query, "group", filter.Group)
		setString(query, "name_prefix", filter.NamePrefix)
		if filter.IncludeArchived != nil {
			query.Set("include_archived", strconv.FormatBool(*filter.IncludeArchived))
		}
	})

	var resp apiResponse[[]EventType]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	out := &ListEventTypesResponse{EventTypes: resp.Data}
	if resp.Meta.NextCursor != nil && *resp.Meta.NextCursor != "" {
		out.HasMore = true
		out.NextCursor = resp.Meta.NextCursor
	}
	return out, nil
}

// GetEventType retrieves an event type by name. Archived types are returned too.
func (c *Client) GetEventType(ctx context.Context, name string) (*EventType, error) {
	return c.eventTypeCall(ctx, http.MethodGet, name, "", nil)
}

// UpdateEventType updates an event type. A type cannot be renamed.
func (c *Client) UpdateEventType(ctx context.Context, name string, req UpdateEventTypeRequest) (*EventType, error) {
	return c.eventTypeCall(ctx, http.MethodPatch, name, "", req)
}

// ArchiveEventType archives an event type. Nothing is deleted.
func (c *Client) ArchiveEventType(ctx context.Context, name string) (*EventType, error) {
	return c.eventTypeCall(ctx, http.MethodDelete, name, "", nil)
}

// UnarchiveEventType restores an archived event type.
func (c *Client) UnarchiveEventType(ctx context.Context, name string) (*EventType, error) {
	return c.eventTypeCall(ctx, http.MethodPost, name, "/unarchive", nil)
}

// ListEventTypeGroups retrieves the group names in use with their active type counts.
func (c *Client) ListEventTypeGroups(ctx context.Context) ([]EventTypeGroup, error) {
	var resp apiResponse[[]EventTypeGroup]
	if err := c.do(ctx, http.MethodGet, "/v1/event-type-groups", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ListEvents retrieves events created by typed sends, newest first.
func (c *Client) ListEvents(ctx context.Context, filter *EventsFilter) (*ListEventsResponse, error) {
	path := appendQuery("/v1/events", func(query url.Values) {
		if filter == nil {
			return
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
		setString(query, "event_type", filter.EventType)
		setTime(query, "since", filter.Since)
		setTime(query, "until", filter.Until)
	})

	var resp apiResponse[[]Event]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &ListEventsResponse{Events: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// GetEvent retrieves an event with a page of its fanned-out messages.
func (c *Client) GetEvent(ctx context.Context, eventID string, params *GetEventParams) (*EventDetail, error) {
	path := appendQuery("/v1/events/"+url.PathEscape(eventID), func(query url.Values) {
		if params == nil {
			return
		}
		setInt(query, "messages_limit", params.MessagesLimit)
		setString(query, "messages_cursor", params.MessagesCursor)
	})

	var resp apiResponse[EventDetail]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteEvent deletes an event and all of its messages.
func (c *Client) DeleteEvent(ctx context.Context, eventID string) error {
	return c.do(ctx, http.MethodDelete, "/v1/events/"+url.PathEscape(eventID), nil, nil)
}

// RecoverEndpoint starts a job that gives the endpoint the events it missed in a time window.
func (c *Client) RecoverEndpoint(ctx context.Context, endpointID string, req RecoverRequest) (*RecoverResponse, error) {
	var resp apiResponse[RecoverResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/endpoints/"+url.PathEscape(endpointID)+"/recover", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetRecoverJob retrieves the state of a recover job.
func (c *Client) GetRecoverJob(ctx context.Context, endpointID, jobID string) (*RecoverJob, error) {
	var resp apiResponse[RecoverJob]
	if err := c.do(ctx, http.MethodGet, "/v1/endpoints/"+url.PathEscape(endpointID)+"/recover/"+url.PathEscape(jobID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// SendTestEvent sends one test message of an existing event type to an endpoint.
func (c *Client) SendTestEvent(ctx context.Context, endpointID string, req SendTestEventRequest) (*SendTestEventResponse, error) {
	var resp apiResponse[SendTestEventResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/endpoints/"+url.PathEscape(endpointID)+"/test", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *Client) eventTypeCall(ctx context.Context, method, name, suffix string, body any) (*EventType, error) {
	var resp apiResponse[EventType]
	if err := c.do(ctx, method, "/v1/event-types/"+url.PathEscape(name)+suffix, body, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetMessage retrieves a message by ID.
func (c *Client) GetMessage(ctx context.Context, messageID string) (*Message, error) {
	var resp apiResponse[Message]
	if err := c.do(ctx, http.MethodGet, "/v1/messages/"+messageID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetMessageAttempts retrieves delivery attempts for a message.
func (c *Client) GetMessageAttempts(ctx context.Context, messageID string) (*AttemptsResponse, error) {
	var resp apiResponse[[]AttemptRecord]
	if err := c.do(ctx, http.MethodGet, "/v1/messages/"+messageID+"/attempts", nil, &resp); err != nil {
		return nil, err
	}
	return &AttemptsResponse{Attempts: resp.Data, HasMore: resp.Meta.HasMore}, nil
}

// Replay replays a single outbound message.
func (c *Client) Replay(ctx context.Context, messageID string) (*ReplayResponse, error) {
	var resp apiResponse[ReplayResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/messages/"+messageID+"/replay", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ReplayAll replays matching outbound messages.
func (c *Client) ReplayAll(ctx context.Context, req ReplayAllMessagesRequest) (*ReplayAllMessagesResponse, error) {
	path := "/v1/messages/replay-all?" + buildReplayAllQuery(req, "endpoint_id")
	var resp ReplayAllMessagesResponse
	if err := c.do(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ReplayAllDryRun counts the outbound messages ReplayAll would attempt without replaying any.
func (c *Client) ReplayAllDryRun(ctx context.Context, req ReplayAllMessagesRequest) (*ReplayAllDryRunResponse, error) {
	path := "/v1/messages/replay-all?" + buildReplayAllQuery(req, "endpoint_id") + "&dry_run=true"
	var resp ReplayAllDryRunResponse
	if err := c.do(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListMessageActions lists the actions taken on an outbound message, newest first.
func (c *Client) ListMessageActions(ctx context.Context, messageID string, params ListMessageActionsParams) (*ListMessageActionsResponse, error) {
	return c.listActions(ctx, "/v1/messages/"+url.PathEscape(messageID)+"/actions", params)
}

// ReplayBatch replays specific outbound messages.
func (c *Client) ReplayBatch(ctx context.Context, messageIDs []string) (*ReplayBatchMessagesResponse, error) {
	var resp ReplayBatchMessagesResponse
	if err := c.do(ctx, http.MethodPost, "/v1/messages/replay-batch", ReplayBatchRequest{MessageIDs: messageIDs}, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetryNow triggers an immediate retry of a message.
func (c *Client) RetryNow(ctx context.Context, messageID string) (*Message, error) {
	var resp apiResponse[messageActionResult]
	if err := c.do(ctx, http.MethodPost, "/v1/messages/"+messageID+"/retry-now", nil, &resp); err != nil {
		return nil, err
	}
	return &Message{ID: resp.Data.MessageID, Status: resp.Data.Status}, nil
}

// CancelRetry cancels a pending retry.
func (c *Client) CancelRetry(ctx context.Context, messageID string) (*Message, error) {
	var resp apiResponse[messageActionResult]
	if err := c.do(ctx, http.MethodPost, "/v1/messages/"+messageID+"/cancel", nil, &resp); err != nil {
		return nil, err
	}
	return &Message{ID: resp.Data.MessageID, Status: resp.Data.Status}, nil
}

// GetLogs retrieves delivery logs with optional filtering.
func (c *Client) GetLogs(ctx context.Context, filter *LogsFilter) (*LogsResponse, error) {
	path := appendQuery("/v1/logs", func(query url.Values) {
		if filter == nil {
			return
		}
		if filter.Status != nil {
			query.Set("status", string(*filter.Status))
		}
		setString(query, "endpoint_id", filter.EndpointID)
		if filter.StartTime != nil {
			query.Set("start_time", filter.StartTime.Format(time.RFC3339))
		}
		if filter.EndTime != nil {
			query.Set("end_time", filter.EndTime.Format(time.RFC3339))
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})

	var resp apiResponse[[]MessageSummary]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &LogsResponse{Messages: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// GetMetrics retrieves aggregated delivery metrics.
func (c *Client) GetMetrics(ctx context.Context, window MetricsWindow) (*Metrics, error) {
	return c.GetEndpointMetrics(ctx, window, nil)
}

// GetEndpointMetrics retrieves aggregated delivery metrics, optionally filtered to one endpoint.
func (c *Client) GetEndpointMetrics(ctx context.Context, window MetricsWindow, endpointID *string) (*Metrics, error) {
	path := buildWindowPath("/v1/metrics", window, endpointID, "endpoint_id")
	var resp apiResponse[Metrics]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetTimeSeriesMetrics retrieves chartable outbound metrics.
func (c *Client) GetTimeSeriesMetrics(ctx context.Context, window MetricsWindow, endpointID *string) (*TimeSeriesMetrics, error) {
	path := buildWindowPath("/v1/metrics/timeseries", window, endpointID, "endpoint_id")
	var resp apiResponse[TimeSeriesMetrics]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetDLQMessages retrieves messages from the Dead Letter Queue.
func (c *Client) GetDLQMessages(ctx context.Context, filter *DLQFilter) (*DLQResponse, error) {
	path := appendQuery("/v1/dlq/messages", func(query url.Values) {
		if filter == nil {
			return
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})

	var resp apiResponse[dlqDataResponse]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	messages := resp.Data.Messages
	if messages == nil {
		messages = []DLQMessage{}
	}
	return &DLQResponse{
		Messages:   messages,
		HasMore:    resp.Data.HasMore,
		NextCursor: resp.Data.NextCursor,
	}, nil
}

// ReplayFromDLQ replays a message from the Dead Letter Queue.
func (c *Client) ReplayFromDLQ(ctx context.Context, messageID string) (*ReplayResponse, error) {
	var resp apiResponse[ReplayResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/dlq/replay/"+messageID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Health checks that the API service is up. It does not require authentication.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var resp HealthResponse
	if err := c.doPublic(ctx, http.MethodGet, "/health", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAPIKeys retrieves all API keys for the project.
func (c *Client) ListAPIKeys(ctx context.Context) ([]APIKey, error) {
	var resp apiResponse[[]APIKey]
	if err := c.do(ctx, http.MethodGet, "/v1/api-keys", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// CreateAPIKey creates a new API key.
func (c *Client) CreateAPIKey(ctx context.Context, mode APIKeyMode, label *string) (*APIKeyWithSecret, error) {
	var resp apiResponse[APIKeyWithSecret]
	if err := c.do(ctx, http.MethodPost, "/v1/api-keys", CreateAPIKeyRequest{Mode: mode, Label: label}, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteAPIKey deletes an API key.
func (c *Client) DeleteAPIKey(ctx context.Context, keyID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodDelete, "/v1/api-keys/"+keyID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateEndpoint creates a new webhook endpoint.
func (c *Client) CreateEndpoint(ctx context.Context, req CreateEndpointRequest) (*CreateEndpointResponse, error) {
	var resp apiResponse[CreateEndpointResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/endpoints", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetEndpoint retrieves an endpoint by ID.
func (c *Client) GetEndpoint(ctx context.Context, endpointID string) (*Endpoint, error) {
	var resp apiResponse[Endpoint]
	if err := c.do(ctx, http.MethodGet, "/v1/endpoints/"+endpointID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListEndpoints retrieves all endpoints for the project.
func (c *Client) ListEndpoints(ctx context.Context, filter *EndpointsFilter) (*ListEndpointsResponse, error) {
	path := appendQuery("/v1/endpoints", func(query url.Values) {
		if filter == nil {
			return
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
		setString(query, "event_type", filter.EventType)
	})

	var resp apiResponse[[]EndpointSummary]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &ListEndpointsResponse{Endpoints: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// UpdateEndpoint updates an existing endpoint.
func (c *Client) UpdateEndpoint(ctx context.Context, endpointID string, req UpdateEndpointRequest) (*UpdateResourceResponse, error) {
	var resp apiResponse[UpdateResourceResponse]
	if err := c.do(ctx, http.MethodPatch, "/v1/endpoints/"+endpointID, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteEndpoint deletes an endpoint (soft-delete).
func (c *Client) DeleteEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodDelete, "/v1/endpoints/"+endpointID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// PauseEndpoint pauses an outbound endpoint.
func (c *Client) PauseEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/endpoints/"+endpointID+"/pause", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ResumeEndpoint resumes an outbound endpoint.
func (c *Client) ResumeEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/endpoints/"+endpointID+"/resume", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateEndpointSigningKey creates a new signing key for an endpoint.
func (c *Client) CreateEndpointSigningKey(ctx context.Context, endpointID string) (*CreateSigningKeyResponse, error) {
	var resp apiResponse[CreateSigningKeyResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/endpoints/"+endpointID+"/signing-keys", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListEndpointSigningKeys lists the signing keys for an endpoint.
func (c *Client) ListEndpointSigningKeys(ctx context.Context, endpointID string) ([]SigningKey, error) {
	var resp apiResponse[[]SigningKey]
	if err := c.do(ctx, http.MethodGet, "/v1/endpoints/"+endpointID+"/signing-keys", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// DeleteEndpointSigningKey deletes a signing key.
func (c *Client) DeleteEndpointSigningKey(ctx context.Context, endpointID, keyID string) error {
	var resp apiResponse[struct{}]
	return c.do(ctx, http.MethodDelete, "/v1/endpoints/"+endpointID+"/signing-keys/"+keyID, nil, &resp)
}

// CreatePullEndpoint creates a new pull endpoint.
func (c *Client) CreatePullEndpoint(ctx context.Context, req CreatePullEndpointRequest) (*CreatePullEndpointResponse, error) {
	var resp apiResponse[CreatePullEndpointResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/pull-endpoints", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListPullEndpoints lists pull endpoints.
func (c *Client) ListPullEndpoints(ctx context.Context, filter *PullEndpointsFilter) (*ListPullEndpointsResponse, error) {
	path := appendQuery("/v1/pull-endpoints", func(query url.Values) {
		if filter == nil {
			return
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})
	var resp apiResponse[[]PullEndpointSummary]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &ListPullEndpointsResponse{Endpoints: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// GetPullEndpoint retrieves a pull endpoint.
func (c *Client) GetPullEndpoint(ctx context.Context, endpointID string) (*PullEndpoint, error) {
	var resp apiResponse[PullEndpoint]
	if err := c.do(ctx, http.MethodGet, "/v1/pull-endpoints/"+endpointID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdatePullEndpoint updates a pull endpoint.
func (c *Client) UpdatePullEndpoint(ctx context.Context, endpointID string, req UpdatePullEndpointRequest) (*PullEndpoint, error) {
	var resp apiResponse[PullEndpoint]
	if err := c.do(ctx, http.MethodPatch, "/v1/pull-endpoints/"+endpointID, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeletePullEndpoint deletes a pull endpoint.
func (c *Client) DeletePullEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodDelete, "/v1/pull-endpoints/"+endpointID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// PausePullEndpoint pauses a pull endpoint.
func (c *Client) PausePullEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/pull-endpoints/"+endpointID+"/pause", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ResumePullEndpoint resumes a pull endpoint.
func (c *Client) ResumePullEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/pull-endpoints/"+endpointID+"/resume", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListPullEvents lists events for a pull endpoint.
func (c *Client) ListPullEvents(ctx context.Context, endpointID string, filter *PullEventsFilter) (*ListPullEventsResponse, error) {
	path := appendQuery("/v1/pull-endpoints/"+endpointID+"/events", func(query url.Values) {
		if filter == nil {
			return
		}
		setString(query, "status", filter.Status)
		setString(query, "event_type", filter.EventType)
		if filter.Since != nil {
			query.Set("since", filter.Since.Format(time.RFC3339))
		}
		if filter.Before != nil {
			query.Set("before", filter.Before.Format(time.RFC3339))
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})
	var resp apiResponse[[]PullEventSummary]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &ListPullEventsResponse{Events: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// GetPullEvent retrieves a pull event including payload.
// If preview is true, the payload is returned without transitioning the status to fetched.
func (c *Client) GetPullEvent(ctx context.Context, endpointID, eventID string, preview bool) (*PullEventDetail, error) {
	path := "/v1/pull-endpoints/" + endpointID + "/events/" + eventID
	if preview {
		path += "?preview=true"
	}
	var resp apiResponse[PullEventDetail]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// AckPullEvents acknowledges pull events as delivered.
func (c *Client) AckPullEvents(ctx context.Context, endpointID string, eventIDs []string) (*AckPullEventsResponse, error) {
	var resp apiResponse[AckPullEventsResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/pull-endpoints/"+endpointID+"/events/ack", AckPullEventsRequest{EventIDs: eventIDs}, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetPullLogs retrieves pull logs.
func (c *Client) GetPullLogs(ctx context.Context, filter *PullLogsFilter) (*PullLogsResponse, error) {
	path := appendQuery("/v1/pull-logs", func(query url.Values) {
		if filter == nil {
			return
		}
		setString(query, "pull_endpoint_id", filter.PullEndpointID)
		setString(query, "status", filter.Status)
		setString(query, "event_type", filter.EventType)
		if filter.StartTime != nil {
			query.Set("start_time", filter.StartTime.Format(time.RFC3339))
		}
		if filter.EndTime != nil {
			query.Set("end_time", filter.EndTime.Format(time.RFC3339))
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})
	var resp apiResponse[[]PullLogEntry]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &PullLogsResponse{Entries: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// GetPullMetrics retrieves aggregated pull metrics.
func (c *Client) GetPullMetrics(ctx context.Context, window MetricsWindow, pullEndpointID *string) (*Metrics, error) {
	path := buildWindowPath("/v1/pull-metrics", window, pullEndpointID, "pull_endpoint_id")
	var resp apiResponse[Metrics]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetPullTimeSeriesMetrics retrieves chartable pull metrics.
func (c *Client) GetPullTimeSeriesMetrics(ctx context.Context, window MetricsWindow, pullEndpointID *string) (*PullTimeSeriesMetrics, error) {
	path := buildWindowPath("/v1/pull-metrics/timeseries", window, pullEndpointID, "pull_endpoint_id")
	var resp apiResponse[PullTimeSeriesMetrics]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetSubscription retrieves subscription details.
func (c *Client) GetSubscription(ctx context.Context) (*Subscription, error) {
	var resp apiResponse[Subscription]
	if err := c.do(ctx, http.MethodGet, "/v1/billing/subscription", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetUsageHistory retrieves usage history.
func (c *Client) GetUsageHistory(ctx context.Context, limit, offset *int) (*UsageHistoryResponse, error) {
	path := appendQuery("/v1/billing/usage-history", func(query url.Values) {
		setInt(query, "limit", limit)
		setInt(query, "offset", offset)
	})
	var resp apiResponse[[]UsageHistoryRow]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &UsageHistoryResponse{
		Rows:    resp.Data,
		Total:   resp.Meta.Total,
		Limit:   resp.Meta.Limit,
		Offset:  resp.Meta.Offset,
		HasMore: resp.Meta.HasMore,
	}, nil
}

// GetInvoices retrieves invoice history.
func (c *Client) GetInvoices(ctx context.Context) (*InvoicesResponse, error) {
	return c.ListInvoices(ctx, nil)
}

// ListInvoices retrieves invoice history with optional pagination.
func (c *Client) ListInvoices(ctx context.Context, filter *InvoicesFilter) (*InvoicesResponse, error) {
	path := appendQuery("/v1/billing/invoices", func(query url.Values) {
		if filter == nil {
			return
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "starting_after", filter.StartingAfter)
	})

	var resp apiResponse[[]Invoice]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &InvoicesResponse{Invoices: resp.Data, HasMore: resp.Meta.HasMore}, nil
}

// CreateInboundEndpoint creates a new inbound endpoint.
func (c *Client) CreateInboundEndpoint(ctx context.Context, req CreateInboundEndpointRequest) (*CreateInboundEndpointResponse, error) {
	var resp apiResponse[CreateInboundEndpointResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/inbound-endpoints", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListInboundEndpoints lists inbound endpoints.
func (c *Client) ListInboundEndpoints(ctx context.Context, filter *InboundEndpointsFilter) (*ListInboundEndpointsResponse, error) {
	path := appendQuery("/v1/inbound-endpoints", func(query url.Values) {
		if filter == nil {
			return
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})
	var resp apiResponse[[]InboundEndpointSummary]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &ListInboundEndpointsResponse{Endpoints: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// GetInboundEndpoint retrieves an inbound endpoint.
func (c *Client) GetInboundEndpoint(ctx context.Context, endpointID string) (*InboundEndpoint, error) {
	var resp apiResponse[InboundEndpoint]
	if err := c.do(ctx, http.MethodGet, "/v1/inbound-endpoints/"+endpointID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateInboundEndpoint updates an inbound endpoint.
func (c *Client) UpdateInboundEndpoint(ctx context.Context, endpointID string, req UpdateInboundEndpointRequest) (*UpdateResourceResponse, error) {
	var resp apiResponse[UpdateResourceResponse]
	if err := c.do(ctx, http.MethodPatch, "/v1/inbound-endpoints/"+endpointID, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteInboundEndpoint deletes an inbound endpoint.
func (c *Client) DeleteInboundEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodDelete, "/v1/inbound-endpoints/"+endpointID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// PauseInboundEndpoint pauses an inbound endpoint.
func (c *Client) PauseInboundEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/inbound-endpoints/"+endpointID+"/pause", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ResumeInboundEndpoint resumes an inbound endpoint.
func (c *Client) ResumeInboundEndpoint(ctx context.Context, endpointID string) (*ToggleResourceResponse, error) {
	var resp apiResponse[ToggleResourceResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/inbound-endpoints/"+endpointID+"/resume", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateInboundSigningKey creates a new delivery signing key for an inbound endpoint.
func (c *Client) CreateInboundSigningKey(ctx context.Context, endpointID string) (*CreateSigningKeyResponse, error) {
	var resp apiResponse[CreateSigningKeyResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/inbound-endpoints/"+endpointID+"/signing-keys", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListInboundSigningKeys lists the signing keys for an inbound endpoint.
func (c *Client) ListInboundSigningKeys(ctx context.Context, endpointID string) ([]SigningKey, error) {
	var resp apiResponse[[]SigningKey]
	if err := c.do(ctx, http.MethodGet, "/v1/inbound-endpoints/"+endpointID+"/signing-keys", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// DeleteInboundSigningKey deletes a signing key from an inbound endpoint.
func (c *Client) DeleteInboundSigningKey(ctx context.Context, endpointID, keyID string) error {
	var resp apiResponse[struct{}]
	return c.do(ctx, http.MethodDelete, "/v1/inbound-endpoints/"+endpointID+"/signing-keys/"+keyID, nil, &resp)
}

// ListenInboundEndpoint polls for inbound messages on a cli-mode endpoint.
func (c *Client) ListenInboundEndpoint(ctx context.Context, endpointID string, filter *ListenFilter) (*ListenInboundEndpointResponse, error) {
	path := appendQuery("/v1/inbound-endpoints/"+endpointID+"/listen", func(query url.Values) {
		if filter == nil {
			return
		}
		setString(query, "after", filter.After)
	})
	var resp apiResponse[[]ListenMessage]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &ListenInboundEndpointResponse{Messages: resp.Data, NextCursor: resp.Meta.NextCursor}, nil
}

// GetInboundMessage retrieves an inbound message by ID.
func (c *Client) GetInboundMessage(ctx context.Context, messageID string) (*InboundMessage, error) {
	var resp apiResponse[InboundMessage]
	if err := c.do(ctx, http.MethodGet, "/v1/inbound-messages/"+messageID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetInboundMessageAttempts retrieves delivery attempts for an inbound message.
func (c *Client) GetInboundMessageAttempts(ctx context.Context, messageID string) (*AttemptsResponse, error) {
	var resp apiResponse[[]AttemptRecord]
	if err := c.do(ctx, http.MethodGet, "/v1/inbound-messages/"+messageID+"/attempts", nil, &resp); err != nil {
		return nil, err
	}
	return &AttemptsResponse{Attempts: resp.Data, HasMore: resp.Meta.HasMore}, nil
}

// ReplayInboundMessage replays a single inbound message.
func (c *Client) ReplayInboundMessage(ctx context.Context, messageID string) (*ReplayBatchMessagesResponse, error) {
	var resp struct {
		Message string              `json:"message"`
		Data    messageActionResult `json:"data"`
	}
	if err := c.do(ctx, http.MethodPost, "/v1/inbound-messages/"+messageID+"/replay", nil, &resp); err != nil {
		return nil, err
	}
	return &ReplayBatchMessagesResponse{
		Message: resp.Message,
		Data: ReplayBatchResult{
			Replayed: 1,
			Results:  []ReplayResult{{MessageID: resp.Data.MessageID, Status: string(resp.Data.Status)}},
		},
	}, nil
}

// ReplayAllInboundMessages replays matching inbound messages.
func (c *Client) ReplayAllInboundMessages(ctx context.Context, req InboundReplayAllRequest) (*ReplayAllMessagesResponse, error) {
	path := "/v1/inbound-messages/replay-all?" + buildReplayAllQuery(ReplayAllMessagesRequest{
		Status:     req.Status,
		EndpointID: req.InboundEndpointID,
		Limit:      req.Limit,
	}, "inbound_endpoint_id")
	var resp ReplayAllMessagesResponse
	if err := c.do(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ReplayAllInboundMessagesDryRun counts the inbound messages ReplayAllInboundMessages would attempt without replaying any.
func (c *Client) ReplayAllInboundMessagesDryRun(ctx context.Context, req InboundReplayAllRequest) (*ReplayAllDryRunResponse, error) {
	path := "/v1/inbound-messages/replay-all?" + buildReplayAllQuery(ReplayAllMessagesRequest{
		Status:     req.Status,
		EndpointID: req.InboundEndpointID,
		Limit:      req.Limit,
	}, "inbound_endpoint_id") + "&dry_run=true"
	var resp ReplayAllDryRunResponse
	if err := c.do(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListInboundMessageActions lists the actions taken on an inbound message, newest first.
func (c *Client) ListInboundMessageActions(ctx context.Context, messageID string, params ListMessageActionsParams) (*ListMessageActionsResponse, error) {
	return c.listActions(ctx, "/v1/inbound-messages/"+url.PathEscape(messageID)+"/actions", params)
}

// ReplayBatchInboundMessages replays specific inbound messages.
func (c *Client) ReplayBatchInboundMessages(ctx context.Context, messageIDs []string) (*ReplayBatchMessagesResponse, error) {
	var resp ReplayBatchMessagesResponse
	if err := c.do(ctx, http.MethodPost, "/v1/inbound-messages/replay-batch", ReplayBatchRequest{MessageIDs: messageIDs}, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetInboundLogs retrieves inbound delivery logs.
func (c *Client) GetInboundLogs(ctx context.Context, filter *InboundLogsFilter) (*InboundLogsResponse, error) {
	path := appendQuery("/v1/inbound-logs", func(query url.Values) {
		if filter == nil {
			return
		}
		if filter.Status != nil {
			query.Set("status", string(*filter.Status))
		}
		setString(query, "inbound_endpoint_id", filter.InboundEndpointID)
		if filter.StartTime != nil {
			query.Set("start_time", filter.StartTime.Format(time.RFC3339))
		}
		if filter.EndTime != nil {
			query.Set("end_time", filter.EndTime.Format(time.RFC3339))
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})
	var resp apiResponse[[]InboundLogEntry]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &InboundLogsResponse{Logs: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// GetInboundMetrics retrieves aggregated inbound metrics.
func (c *Client) GetInboundMetrics(ctx context.Context, window MetricsWindow, inboundEndpointID *string) (*InboundMetrics, error) {
	path := buildWindowPath("/v1/inbound-metrics", window, inboundEndpointID, "inbound_endpoint_id")
	var resp apiResponse[InboundMetrics]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetInboundTimeSeriesMetrics retrieves chartable inbound metrics.
func (c *Client) GetInboundTimeSeriesMetrics(ctx context.Context, window MetricsWindow, inboundEndpointID *string) (*TimeSeriesMetrics, error) {
	path := buildWindowPath("/v1/inbound-metrics/timeseries", window, inboundEndpointID, "inbound_endpoint_id")
	var resp apiResponse[TimeSeriesMetrics]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListInboundRejections retrieves rejected inbound requests.
func (c *Client) ListInboundRejections(ctx context.Context, filter *InboundRejectionsFilter) (*InboundRejectionsResponse, error) {
	path := appendQuery("/v1/inbound-rejections", func(query url.Values) {
		if filter == nil {
			return
		}
		setString(query, "inbound_endpoint_id", filter.InboundEndpointID)
		if filter.StartTime != nil {
			query.Set("start_time", filter.StartTime.Format(time.RFC3339))
		}
		if filter.EndTime != nil {
			query.Set("end_time", filter.EndTime.Format(time.RFC3339))
		}
		setInt(query, "limit", filter.Limit)
		setString(query, "cursor", filter.Cursor)
	})
	var resp apiResponse[[]InboundRejection]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &InboundRejectionsResponse{Rejections: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

// CreateExport creates an export job.
func (c *Client) CreateExport(ctx context.Context, req CreateExportRequest) (*ExportRecord, error) {
	var resp apiResponse[ExportRecord]
	if err := c.do(ctx, http.MethodPost, "/v1/exports", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListExports lists export jobs.
func (c *Client) ListExports(ctx context.Context) ([]ExportRecord, error) {
	var resp apiResponse[[]ExportRecord]
	if err := c.do(ctx, http.MethodGet, "/v1/exports", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetExport retrieves an export job.
func (c *Client) GetExport(ctx context.Context, exportID string) (*ExportRecord, error) {
	var resp apiResponse[ExportRecord]
	if err := c.do(ctx, http.MethodGet, "/v1/exports/"+exportID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DownloadExport returns the presigned download URL for an export.
func (c *Client) DownloadExport(ctx context.Context, exportID string) (*DownloadExportResponse, error) {
	cloned := *c.httpClient
	cloned.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/exports/"+exportID+"/download", nil)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}
	if err := c.authorize(ctx, req); err != nil {
		return nil, err
	}

	resp, err := cloned.Do(req)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusFound {
		location := resp.Header.Get("Location")
		if location == "" {
			return nil, &ValidationError{APIError: &APIError{Code: "PARSE_ERROR", Message: "missing Location header"}}
		}
		return &DownloadExportResponse{URL: location}, nil
	}

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, &NetworkError{Err: readErr}
	}
	return nil, c.parseErrorResponse(resp.StatusCode, body)
}

// DeleteExport deletes an export record.
func (c *Client) DeleteExport(ctx context.Context, exportID string) error {
	var resp apiResponse[struct{}]
	return c.do(ctx, http.MethodDelete, "/v1/exports/"+exportID, nil, &resp)
}

// DeleteMessage soft-deletes an outbound message. Idempotent: already-deleted
// messages return a successful response with AlreadyDeleted=true.
func (c *Client) DeleteMessage(ctx context.Context, messageID string) (*DeleteMessageResult, error) {
	var resp apiResponse[DeleteMessageResult]
	if err := c.do(ctx, http.MethodDelete, "/v1/messages/"+messageID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteMessagesBatch soft-deletes a batch of outbound messages by ID (max 100).
func (c *Client) DeleteMessagesBatch(ctx context.Context, messageIDs []string) (*DeleteBatchResponse, error) {
	var resp apiResponse[DeleteBatchResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/messages/delete-batch", DeleteBatchRequest{MessageIDs: messageIDs}, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteMessagesAll soft-deletes outbound messages matching the filters (max 1000 per call).
func (c *Client) DeleteMessagesAll(ctx context.Context, req DeleteMessagesAllRequest) (*DeleteAllResponse, error) {
	path := appendQuery("/v1/messages/delete-all", func(query url.Values) {
		setString(query, "status", req.Status)
		setString(query, "endpoint_id", req.EndpointID)
		setTime(query, "created_after", req.CreatedAfter)
		setTime(query, "created_before", req.CreatedBefore)
		setInt(query, "limit", req.Limit)
	})
	var resp deleteAllEnvelope
	if err := c.do(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &DeleteAllResponse{Deleted: resp.Data.Deleted, DeletedMessageIDs: resp.Data.DeletedMessageIDs, Error: resp.Error}, nil
}

// DeleteInboundMessage soft-deletes an inbound message.
func (c *Client) DeleteInboundMessage(ctx context.Context, messageID string) (*DeleteMessageResult, error) {
	var resp apiResponse[DeleteMessageResult]
	if err := c.do(ctx, http.MethodDelete, "/v1/inbound-messages/"+messageID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteInboundMessagesBatch soft-deletes a batch of inbound messages (max 100).
func (c *Client) DeleteInboundMessagesBatch(ctx context.Context, messageIDs []string) (*DeleteBatchResponse, error) {
	var resp apiResponse[DeleteBatchResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/inbound-messages/delete-batch", DeleteBatchRequest{MessageIDs: messageIDs}, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteInboundMessagesAll soft-deletes inbound messages matching the filters (max 1000).
func (c *Client) DeleteInboundMessagesAll(ctx context.Context, req DeleteInboundMessagesAllRequest) (*DeleteAllResponse, error) {
	path := appendQuery("/v1/inbound-messages/delete-all", func(query url.Values) {
		setString(query, "status", req.Status)
		setString(query, "inbound_endpoint_id", req.InboundEndpointID)
		setTime(query, "received_after", req.ReceivedAfter)
		setTime(query, "received_before", req.ReceivedBefore)
		setInt(query, "limit", req.Limit)
	})
	var resp deleteAllEnvelope
	if err := c.do(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &DeleteAllResponse{Deleted: resp.Data.Deleted, DeletedMessageIDs: resp.Data.DeletedMessageIDs, Error: resp.Error}, nil
}

// DeletePullEvent soft-deletes a single pull event.
func (c *Client) DeletePullEvent(ctx context.Context, endpointID, eventID string) (*DeleteEventResult, error) {
	var resp apiResponse[DeleteEventResult]
	if err := c.do(ctx, http.MethodDelete, "/v1/pull-endpoints/"+endpointID+"/events/"+eventID, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeletePullEventsBatch soft-deletes a batch of pull events by ID (max 100).
// The request body uses `message_ids` per the shared schema; each entry is a pull event ID.
func (c *Client) DeletePullEventsBatch(ctx context.Context, endpointID string, eventIDs []string) (*DeleteEventBatchResponse, error) {
	var resp apiResponse[DeleteEventBatchResponse]
	if err := c.do(ctx, http.MethodPost, "/v1/pull-endpoints/"+endpointID+"/events/delete-batch", DeleteBatchRequest{MessageIDs: eventIDs}, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeletePullEventsAll soft-deletes pull events matching the filters (max 1000).
func (c *Client) DeletePullEventsAll(ctx context.Context, endpointID string, req DeletePullEventsAllRequest) (*DeletePullEventsAllResponse, error) {
	path := appendQuery("/v1/pull-endpoints/"+endpointID+"/events/delete-all", func(query url.Values) {
		setString(query, "status", req.Status)
		setString(query, "event_type", req.EventType)
		setTime(query, "received_after", req.ReceivedAfter)
		setTime(query, "received_before", req.ReceivedBefore)
		setInt(query, "limit", req.Limit)
	})
	var resp pullDeleteAllEnvelope
	if err := c.do(ctx, http.MethodPost, path, nil, &resp); err != nil {
		return nil, err
	}
	return &DeletePullEventsAllResponse{Deleted: resp.Data.Deleted, DeletedEventIDs: resp.Data.DeletedEventIDs, Error: resp.Error}, nil
}

// LookupActors resolves user IDs and/or API key IDs to display names (email or label).
// At least one of UserIDs or APIKeyIDs must be provided.
func (c *Client) LookupActors(ctx context.Context, req ActorLookupRequest) (*ActorLookupResponse, error) {
	path := appendQuery("/v1/actors/lookup", func(query url.Values) {
		if len(req.UserIDs) > 0 {
			query.Set("user_id", strings.Join(req.UserIDs, ","))
		}
		if len(req.APIKeyIDs) > 0 {
			query.Set("api_key_id", strings.Join(req.APIKeyIDs, ","))
		}
	})
	var resp apiResponse[ActorLookupResponse]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *Client) listActions(ctx context.Context, basePath string, params ListMessageActionsParams) (*ListMessageActionsResponse, error) {
	path := appendQuery(basePath, func(query url.Values) {
		if params.Cursor != "" {
			query.Set("cursor", params.Cursor)
		}
		if params.Limit > 0 {
			query.Set("limit", strconv.Itoa(params.Limit))
		}
	})
	var resp apiResponse[[]MessageAction]
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &ListMessageActionsResponse{Actions: resp.Data, HasMore: resp.Meta.HasMore, NextCursor: resp.Meta.NextCursor}, nil
}

func buildReplayAllQuery(req ReplayAllMessagesRequest, endpointKey string) string {
	query := url.Values{}
	query.Set("status", string(req.Status))
	setString(query, endpointKey, req.EndpointID)
	setInt(query, "limit", req.Limit)
	return query.Encode()
}

func buildWindowPath(path string, window MetricsWindow, resourceID *string, resourceKey string) string {
	return appendQuery(path, func(query url.Values) {
		if window != "" {
			query.Set("window", string(window))
		}
		setString(query, resourceKey, resourceID)
	})
}

func appendQuery(path string, mutate func(url.Values)) string {
	query := url.Values{}
	mutate(query)
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}

func setString(query url.Values, key string, value *string) {
	if value != nil {
		query.Set(key, *value)
	}
}

func setInt(query url.Values, key string, value *int) {
	if value != nil {
		query.Set(key, strconv.Itoa(*value))
	}
}

func setTime(query url.Values, key string, value *time.Time) {
	if value != nil {
		query.Set(key, value.Format(time.RFC3339Nano))
	}
}

type deleteAllEnvelope struct {
	Data struct {
		Deleted           int      `json:"deleted"`
		DeletedMessageIDs []string `json:"deleted_message_ids"`
	} `json:"data"`
	Error *DeletePartialError `json:"error,omitempty"`
}

type pullDeleteAllEnvelope struct {
	Data struct {
		Deleted         int      `json:"deleted"`
		DeletedEventIDs []string `json:"deleted_event_ids"`
	} `json:"data"`
	Error *DeletePartialError `json:"error,omitempty"`
}

// doSend performs an HTTP request to the send URL with retries.
func (c *Client) doSend(ctx context.Context, method, path string, body any, result any) error {
	return c.doWithBaseURL(ctx, c.sendURL, method, path, body, result)
}

// do performs an HTTP request with retries.
func (c *Client) do(ctx context.Context, method, path string, body any, result any) error {
	return c.doWithBaseURL(ctx, c.baseURL, method, path, body, result)
}

// doPublic performs an HTTP request with retries without sending credentials.
func (c *Client) doPublic(ctx context.Context, method, path string, result any) error {
	return c.doRequest(ctx, c.baseURL, method, path, nil, result, false)
}

// doWithBaseURL performs an HTTP request with retries using the specified base URL.
func (c *Client) doWithBaseURL(ctx context.Context, baseURL, method, path string, body any, result any) error {
	return c.doRequest(ctx, baseURL, method, path, body, result, true)
}

func (c *Client) doRequest(ctx context.Context, baseURL, method, path string, body any, result any, withToken bool) error {
	var bodyBytes []byte
	var err error
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return &ValidationError{APIError: &APIError{
				Code:    "VALIDATION_ERROR",
				Message: fmt.Sprintf("failed to marshal request body: %v", err),
			}}
		}
	}

	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * 100 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, method, baseURL+path, bodyReader)
		if err != nil {
			return &NetworkError{Err: err}
		}

		if err := c.setHeaders(ctx, req, withToken); err != nil {
			return err
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return &TimeoutError{Err: ctx.Err()}
			}
			lastErr = &NetworkError{Err: err}
			if isRetryable(0, err) {
				continue
			}
			return lastErr
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = &NetworkError{Err: readErr}
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if result != nil && len(respBody) > 0 {
				if err := json.Unmarshal(respBody, result); err != nil {
					return &ValidationError{APIError: &APIError{
						Code:    "PARSE_ERROR",
						Message: fmt.Sprintf("failed to parse response: %v", err),
					}}
				}
			}
			return nil
		}

		lastErr = c.parseErrorResponse(resp.StatusCode, respBody)
		if !isRetryable(resp.StatusCode, nil) || isPlanLimitError(lastErr) {
			return lastErr
		}
	}

	return lastErr
}

func (c *Client) parseErrorResponse(statusCode int, body []byte) error {
	var errResp apiResponse[any]
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != nil {
		return newErrorFromResponse(statusCode, errResp.Error.Code, errResp.Error.Message, errResp.Meta.RequestID, errResp.Error.Details)
	}
	return &APIError{
		Code:       "UNKNOWN_ERROR",
		Message:    strings.TrimSpace(string(body)),
		StatusCode: statusCode,
	}
}

func isPlanLimitError(err error) bool {
	apiErr, ok := err.(*APIError)
	return ok && apiErr.StatusCode == 429 && strings.HasSuffix(apiErr.Code, "_LIMIT_REACHED")
}

// isRetryable determines if a request should be retried.
func isRetryable(statusCode int, err error) bool {
	if err != nil {
		return true
	}
	return statusCode >= 500 || statusCode == 408 || statusCode == 429
}
