package hookbridge

import (
	"encoding/json"
	"time"
)

// MessageStatus represents the status of a webhook message.
type MessageStatus string

const (
	StatusQueued          MessageStatus = "queued"
	StatusDelivering      MessageStatus = "delivering"
	StatusSucceeded       MessageStatus = "succeeded"
	StatusPendingRetry    MessageStatus = "pending_retry"
	StatusFailedPermanent MessageStatus = "failed_permanent"
)

// MetricsWindow represents the time window for metrics aggregation.
type MetricsWindow string

const (
	Window1Hour  MetricsWindow = "1h"
	Window24Hour MetricsWindow = "24h"
	Window7Day   MetricsWindow = "7d"
	Window30Day  MetricsWindow = "30d"
)

// APIKeyMode represents the mode for an API key.
type APIKeyMode string

const (
	ModeLive APIKeyMode = "live"
	ModeTest APIKeyMode = "test"
)

// SendRequest represents a request to send a webhook.
type SendRequest struct {
	EndpointID     string            `json:"endpoint_id"`
	Payload        any               `json:"payload"`
	Headers        map[string]string `json:"headers,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	RetentionHours *int              `json:"retention_hours,omitempty"`
}

// SendResponse represents the response from sending a webhook.
type SendResponse struct {
	MessageID string        `json:"message_id"`
	Status    MessageStatus `json:"status"`
}

// Message represents a webhook message.
type Message struct {
	ID                string        `json:"id"`
	ProjectID         string        `json:"project_id"`
	EndpointID        string        `json:"endpoint_id"`
	Status            MessageStatus `json:"status"`
	AttemptCount      int           `json:"attempt_count"`
	ReplayCount       int           `json:"replay_count"`
	ContentType       string        `json:"content_type"`
	SizeBytes         int           `json:"size_bytes"`
	PayloadSHA256     string        `json:"payload_sha256"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
	IdempotencyKey    *string       `json:"idempotency_key,omitempty"`
	NextAttemptAt     *time.Time    `json:"next_attempt_at,omitempty"`
	LastError         *string       `json:"last_error,omitempty"`
	ResponseStatus    *int          `json:"response_status,omitempty"`
	ResponseLatencyMs *int          `json:"response_latency_ms,omitempty"`
	FirstAttemptAt    *time.Time    `json:"first_attempt_at,omitempty"`
	DeliveredAt       *time.Time    `json:"delivered_at,omitempty"`
	ProcessingMs      *int          `json:"processing_ms,omitempty"`
	TotalDeliveryMs   *int          `json:"total_delivery_ms,omitempty"`
	QueueWaitMs       *int          `json:"queue_wait_ms,omitempty"`
	RetentionHours    *int          `json:"retention_hours,omitempty"`
	DeletedAt         *time.Time    `json:"deleted_at,omitempty"`
	DeletedByUserID   *string       `json:"deleted_by_user_id,omitempty"`
	DeletedByAPIKeyID *string       `json:"deleted_by_api_key_id,omitempty"`
	EventType         *string       `json:"event_type,omitempty"`
	EventID           *string       `json:"event_id,omitempty"`
	IsTest            bool          `json:"is_test,omitempty"`
}

// MessageSummary represents a summary of a message for log listings.
type MessageSummary struct {
	MessageID         string        `json:"message_id"`
	Endpoint          string        `json:"endpoint"`
	Status            MessageStatus `json:"status"`
	AttemptCount      int           `json:"attempt_count"`
	CreatedAt         string        `json:"created_at"`
	DeliveredAt       *string       `json:"delivered_at,omitempty"`
	FirstAttemptAt    *string       `json:"first_attempt_at,omitempty"`
	ResponseStatus    *int          `json:"response_status,omitempty"`
	ResponseLatencyMs *int          `json:"response_latency_ms,omitempty"`
	ProcessingMs      *int          `json:"processing_ms,omitempty"`
	TotalDeliveryMs   *int          `json:"total_delivery_ms,omitempty"`
	QueueWaitMs       *int          `json:"queue_wait_ms,omitempty"`
	LastError         *string       `json:"last_error,omitempty"`
	DeletedAt         *string       `json:"deleted_at,omitempty"`
	EventType         *string       `json:"event_type,omitempty"`
	EventID           *string       `json:"event_id,omitempty"`
	IsTest            bool          `json:"is_test,omitempty"`
}

// LogsResponse represents the response from querying logs.
type LogsResponse struct {
	Messages   []MessageSummary
	HasMore    bool
	NextCursor *string
}

// LogsFilter represents filtering options for log queries.
type LogsFilter struct {
	Status     *MessageStatus
	EndpointID *string
	StartTime  *time.Time
	EndTime    *time.Time
	Limit      *int
	Cursor     *string
}

// Metrics represents aggregated delivery metrics.
type Metrics struct {
	Window        MetricsWindow `json:"window"`
	TotalMessages int           `json:"total_messages"`
	Succeeded     int           `json:"succeeded"`
	Failed        int           `json:"failed"`
	Retries       int           `json:"retries"`
	SuccessRate   float64       `json:"success_rate"`
	AvgLatencyMs  int           `json:"avg_latency_ms"`

	AvgDeliveryTimeMs int `json:"avg_delivery_time_ms"`
	AvgQueueWaitMs    int `json:"avg_queue_wait_ms"`
}

// TimeSeriesBucket represents a single metrics bucket.
type TimeSeriesBucket struct {
	Timestamp    time.Time `json:"timestamp"`
	Succeeded    int       `json:"succeeded"`
	Failed       int       `json:"failed"`
	Retrying     int       `json:"retrying"`
	Total        int       `json:"total"`
	AvgLatencyMs int       `json:"avg_latency_ms"`
}

// TimeSeriesMetrics represents chartable delivery metrics.
type TimeSeriesMetrics struct {
	Window  MetricsWindow      `json:"window"`
	Buckets []TimeSeriesBucket `json:"buckets"`
}

// PullTimeSeriesBucket represents a pull metrics bucket.
type PullTimeSeriesBucket struct {
	Timestamp time.Time `json:"timestamp"`
	Succeeded int       `json:"succeeded"`
	Stored    int       `json:"stored"`
	Fetched   int       `json:"fetched"`
	Total     int       `json:"total"`
}

// PullTimeSeriesMetrics represents chartable pull-event metrics.
type PullTimeSeriesMetrics struct {
	Window  MetricsWindow          `json:"window"`
	Buckets []PullTimeSeriesBucket `json:"buckets"`
}

// DLQMessage represents a message in the Dead Letter Queue.
type DLQMessage struct {
	MessageID    string `json:"message_id"`
	Endpoint     string `json:"endpoint"`
	AttemptCount int    `json:"attempt_count"`
	LastError    string `json:"last_error"`
	CreatedAt    string `json:"created_at"`

	Status            MessageStatus `json:"status,omitempty"`
	DeliveredAt       *time.Time    `json:"delivered_at,omitempty"`
	FirstAttemptAt    *time.Time    `json:"first_attempt_at,omitempty"`
	ResponseStatus    *int          `json:"response_status,omitempty"`
	ResponseLatencyMs *int          `json:"response_latency_ms,omitempty"`
	ProcessingMs      *int          `json:"processing_ms,omitempty"`
	TotalDeliveryMs   *int          `json:"total_delivery_ms,omitempty"`
	QueueWaitMs       *int          `json:"queue_wait_ms,omitempty"`
	DeletedAt         *time.Time    `json:"deleted_at,omitempty"`
}

// DLQResponse represents the response from querying the DLQ.
type DLQResponse struct {
	Messages   []DLQMessage
	HasMore    bool
	NextCursor *string
}

// DLQFilter represents filtering options for DLQ queries.
type DLQFilter struct {
	Limit  *int
	Cursor *string
}

// APIKey represents an API key.
type APIKey struct {
	KeyID      string  `json:"key_id"`
	Label      *string `json:"label,omitempty"`
	Prefix     string  `json:"prefix"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at,omitempty"`
}

// APIKeyWithSecret represents an API key with its full secret (returned on creation).
type APIKeyWithSecret struct {
	KeyID     string  `json:"key_id"`
	Key       string  `json:"key"`
	Label     *string `json:"label,omitempty"`
	Prefix    string  `json:"prefix"`
	CreatedAt string  `json:"created_at"`
}

// CreateAPIKeyRequest represents a request to create an API key.
type CreateAPIKeyRequest struct {
	Mode  APIKeyMode `json:"mode"`
	Label *string    `json:"label,omitempty"`
}

// ReplayResponse represents the response from replaying a message.
type ReplayResponse struct {
	MessageID string        `json:"message_id"`
	Status    MessageStatus `json:"status"`
}

// ReplayBatchRequest represents a request to replay multiple messages.
type ReplayBatchRequest struct {
	MessageIDs []string `json:"message_ids"`
}

// ReplayAllMessagesRequest represents query parameters for replay-all.
type ReplayAllMessagesRequest struct {
	Status     MessageStatus
	EndpointID *string
	Limit      *int
}

// ReplayErrorCode is a machine-readable reason a message could not be replayed.
type ReplayErrorCode string

const (
	ReplayErrorMessageDeleted     ReplayErrorCode = "MESSAGE_DELETED"
	ReplayErrorRetentionExpired   ReplayErrorCode = "RETENTION_EXPIRED"
	ReplayErrorPayloadUnavailable ReplayErrorCode = "PAYLOAD_UNAVAILABLE"
)

// ReplayResult represents the result for a single replayed message.
type ReplayResult struct {
	MessageID string           `json:"message_id"`
	Status    string           `json:"status"`
	Error     *string          `json:"error,omitempty"`
	ErrorCode *ReplayErrorCode `json:"error_code,omitempty"`
}

// ReplayAllResult contains a bulk replay summary.
type ReplayAllResult struct {
	Replayed           int      `json:"replayed"`
	Failed             int      `json:"failed"`
	Stuck              int      `json:"stuck"`
	ReplayedMessageIDs []string `json:"replayed_message_ids,omitempty"`
	StuckMessageIDs    []string `json:"stuck_message_ids,omitempty"`
}

// ReplayAllMessagesResponse represents replay-all output.
type ReplayAllMessagesResponse struct {
	Message string          `json:"message"`
	Data    ReplayAllResult `json:"data"`
}

// ReplayBatchResult contains a batch replay summary.
type ReplayBatchResult struct {
	Replayed int            `json:"replayed"`
	Failed   int            `json:"failed"`
	Stuck    int            `json:"stuck"`
	Results  []ReplayResult `json:"results"`
}

// ReplayBatchMessagesResponse represents replay-batch output.
type ReplayBatchMessagesResponse struct {
	Message string            `json:"message"`
	Data    ReplayBatchResult `json:"data"`
}

// Endpoint represents a webhook endpoint.
type Endpoint struct {
	ID            string              `json:"id"`
	URL           string              `json:"url"`
	Description   *string             `json:"description,omitempty"`
	RateLimitRPS  *int                `json:"rate_limit_rps,omitempty"`
	Burst         *int                `json:"burst,omitempty"`
	Headers       *map[string]string  `json:"headers,omitempty"`
	Subscriptions *EventSubscriptions `json:"subscriptions,omitempty"`
	Paused        bool                `json:"paused"`
	Ephemeral     *bool               `json:"ephemeral,omitempty"`
	ExpiresAt     *time.Time          `json:"expires_at,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

// EndpointSummary represents a summary of an endpoint for list responses.
type EndpointSummary struct {
	ID            string              `json:"id"`
	URL           string              `json:"url"`
	Description   *string             `json:"description,omitempty"`
	Subscriptions *EventSubscriptions `json:"subscriptions,omitempty"`
	Paused        bool                `json:"paused"`
	Ephemeral     *bool               `json:"ephemeral,omitempty"`
	ExpiresAt     *time.Time          `json:"expires_at,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
}

// CreateEndpointRequest represents a request to create an endpoint.
type CreateEndpointRequest struct {
	URL           string              `json:"url"`
	Description   *string             `json:"description,omitempty"`
	RateLimitRPS  *int                `json:"rate_limit_rps,omitempty"`
	Burst         *int                `json:"burst,omitempty"`
	Headers       *map[string]string  `json:"headers,omitempty"`
	Subscriptions *EventSubscriptions `json:"subscriptions,omitempty"`
	Ephemeral     *bool               `json:"ephemeral,omitempty"`
	TTLMinutes    *int                `json:"ttl_minutes,omitempty"`
}

// CreateEndpointResponse represents the response from creating an endpoint.
type CreateEndpointResponse struct {
	ID            string              `json:"id"`
	URL           string              `json:"url"`
	Description   *string             `json:"description,omitempty"`
	SigningKeyID  string              `json:"signing_key_id"`
	SigningSecret string              `json:"signing_secret"`
	KeyHint       string              `json:"key_hint"`
	Subscriptions *EventSubscriptions `json:"subscriptions,omitempty"`
	Ephemeral     *bool               `json:"ephemeral,omitempty"`
	ExpiresAt     *time.Time          `json:"expires_at,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
}

// UpdateEndpointRequest represents a request to update an endpoint.
type UpdateEndpointRequest struct {
	URL           *string             `json:"url,omitempty"`
	Description   *string             `json:"description,omitempty"`
	RateLimitRPS  *int                `json:"rate_limit_rps,omitempty"`
	Burst         *int                `json:"burst,omitempty"`
	Headers       *map[string]string  `json:"headers,omitempty"`
	Subscriptions *EventSubscriptions `json:"subscriptions,omitempty"`
}

// UpdateResourceResponse indicates whether a resource update succeeded.
type UpdateResourceResponse struct {
	ID            string              `json:"id"`
	Updated       bool                `json:"updated"`
	Subscriptions *EventSubscriptions `json:"subscriptions,omitempty"`
}

// HealthResponse is the API health check payload.
type HealthResponse struct {
	Status    string    `json:"status"`
	Service   string    `json:"service"`
	Version   string    `json:"version"`
	Timestamp time.Time `json:"timestamp"`
}

// ToggleResourceResponse indicates whether a resource state was changed.
type ToggleResourceResponse struct {
	ID               string `json:"id"`
	Paused           bool   `json:"paused,omitempty"`
	Deleted          bool   `json:"deleted,omitempty"`
	MessagesRequeued *int64 `json:"messages_requeued,omitempty"`
}

// PullEndpointCounts represents stored, fetched, and delivered event counts.
type PullEndpointCounts struct {
	Stored    *int `json:"stored,omitempty"`
	Fetched   *int `json:"fetched,omitempty"`
	Delivered *int `json:"delivered,omitempty"`
	Total     *int `json:"total,omitempty"`
}

// PullEndpoint represents a full pull endpoint.
type PullEndpoint struct {
	ID                     string              `json:"id"`
	Name                   *string             `json:"name,omitempty"`
	Description            *string             `json:"description,omitempty"`
	Mode                   string              `json:"mode"`
	IngestURL              string              `json:"ingest_url"`
	Active                 bool                `json:"active"`
	Paused                 bool                `json:"paused"`
	RetentionDays          *int                `json:"retention_days,omitempty"`
	EventTypeSource        *string             `json:"event_type_source,omitempty"`
	EventTypePath          *string             `json:"event_type_path,omitempty"`
	Counts                 *PullEndpointCounts `json:"counts,omitempty"`
	VerifyStaticToken      *bool               `json:"verify_static_token,omitempty"`
	TokenHeaderName        *string             `json:"token_header_name,omitempty"`
	TokenQueryParam        *string             `json:"token_query_param,omitempty"`
	VerifyHMAC             *bool               `json:"verify_hmac,omitempty"`
	HMACHeaderName         *string             `json:"hmac_header_name,omitempty"`
	HMACSignatureEncoding  *string             `json:"hmac_signature_encoding,omitempty"`
	HMACSignatureScheme    *string             `json:"hmac_signature_scheme,omitempty"`
	TimestampHeaderName    *string             `json:"timestamp_header_name,omitempty"`
	TimestampTTLSeconds    *int                `json:"timestamp_ttl_seconds,omitempty"`
	VerifyIPAllowlist      *bool               `json:"verify_ip_allowlist,omitempty"`
	AllowedCIDRs           *[]string           `json:"allowed_cidrs,omitempty"`
	IngestResponseCode     *int                `json:"ingest_response_code,omitempty"`
	IdempotencyHeaderNames *[]string           `json:"idempotency_header_names,omitempty"`
	CreatedAt              time.Time           `json:"created_at"`
	UpdatedAt              time.Time           `json:"updated_at"`
}

// CreatePullEndpointRequest represents a request to create a pull endpoint.
type CreatePullEndpointRequest struct {
	Name                   *string   `json:"name,omitempty"`
	Description            *string   `json:"description,omitempty"`
	RetentionDays          *int      `json:"retention_days,omitempty"`
	EventTypeSource        *string   `json:"event_type_source,omitempty"`
	EventTypePath          *string   `json:"event_type_path,omitempty"`
	VerifyStaticToken      *bool     `json:"verify_static_token,omitempty"`
	TokenHeaderName        *string   `json:"token_header_name,omitempty"`
	TokenQueryParam        *string   `json:"token_query_param,omitempty"`
	TokenValue             *string   `json:"token_value,omitempty"`
	VerifyHMAC             *bool     `json:"verify_hmac,omitempty"`
	HMACHeaderName         *string   `json:"hmac_header_name,omitempty"`
	HMACSignatureEncoding  *string   `json:"hmac_signature_encoding,omitempty"`
	HMACSignatureScheme    *string   `json:"hmac_signature_scheme,omitempty"`
	HMACSecret             *string   `json:"hmac_secret,omitempty"`
	TimestampHeaderName    *string   `json:"timestamp_header_name,omitempty"`
	TimestampTTLSeconds    *int      `json:"timestamp_ttl_seconds,omitempty"`
	VerifyIPAllowlist      *bool     `json:"verify_ip_allowlist,omitempty"`
	AllowedCIDRs           *[]string `json:"allowed_cidrs,omitempty"`
	IdempotencyHeaderNames *[]string `json:"idempotency_header_names,omitempty"`
	IngestResponseCode     *int      `json:"ingest_response_code,omitempty"`
}

// CreatePullEndpointResponse represents the one-time pull endpoint creation payload.
type CreatePullEndpointResponse struct {
	PullEndpoint
	SecretToken *string `json:"secret_token,omitempty"`
}

// UpdatePullEndpointRequest represents a request to update a pull endpoint.
type UpdatePullEndpointRequest struct {
	Name                   *string   `json:"name,omitempty"`
	Description            *string   `json:"description,omitempty"`
	RetentionDays          *int      `json:"retention_days,omitempty"`
	EventTypeSource        *string   `json:"event_type_source,omitempty"`
	EventTypePath          *string   `json:"event_type_path,omitempty"`
	VerifyStaticToken      *bool     `json:"verify_static_token,omitempty"`
	TokenHeaderName        *string   `json:"token_header_name,omitempty"`
	TokenQueryParam        *string   `json:"token_query_param,omitempty"`
	TokenValue             *string   `json:"token_value,omitempty"`
	VerifyHMAC             *bool     `json:"verify_hmac,omitempty"`
	HMACHeaderName         *string   `json:"hmac_header_name,omitempty"`
	HMACSignatureEncoding  *string   `json:"hmac_signature_encoding,omitempty"`
	HMACSignatureScheme    *string   `json:"hmac_signature_scheme,omitempty"`
	HMACSecret             *string   `json:"hmac_secret,omitempty"`
	TimestampHeaderName    *string   `json:"timestamp_header_name,omitempty"`
	TimestampTTLSeconds    *int      `json:"timestamp_ttl_seconds,omitempty"`
	VerifyIPAllowlist      *bool     `json:"verify_ip_allowlist,omitempty"`
	AllowedCIDRs           *[]string `json:"allowed_cidrs,omitempty"`
	IdempotencyHeaderNames *[]string `json:"idempotency_header_names,omitempty"`
	IngestResponseCode     *int      `json:"ingest_response_code,omitempty"`
}

// PullEndpointSummary represents a summary pull endpoint.
type PullEndpointSummary struct {
	ID        string    `json:"id"`
	Name      *string   `json:"name,omitempty"`
	Active    bool      `json:"active"`
	Paused    bool      `json:"paused"`
	IngestURL string    `json:"ingest_url"`
	CreatedAt time.Time `json:"created_at"`
}

// ListPullEndpointsResponse represents paginated pull endpoints.
type ListPullEndpointsResponse struct {
	Endpoints  []PullEndpointSummary
	HasMore    bool
	NextCursor *string
}

// PullEndpointsFilter represents pull endpoint list filters.
type PullEndpointsFilter struct {
	Limit  *int
	Cursor *string
}

// PullEventsFilter represents filters for listing pull events.
type PullEventsFilter struct {
	Status    *string
	EventType *string
	Since     *time.Time
	Before    *time.Time
	Limit     *int
	Cursor    *string
}

// PullTimingBreakdown represents timing metrics for a pull event lifecycle.
type PullTimingBreakdown struct {
	IngestProcessingMs *int `json:"ingest_processing_ms,omitempty"`
	TimeToFetchMs      *int `json:"time_to_fetch_ms,omitempty"`
	TimeToAckMs        *int `json:"time_to_ack_ms,omitempty"`
	TotalLifecycleMs   *int `json:"total_lifecycle_ms,omitempty"`
}

// PullEventSummary represents a pull event without payload.
type PullEventSummary struct {
	ID          string               `json:"id"`
	EventType   *string              `json:"event_type,omitempty"`
	Status      string               `json:"status"`
	SizeBytes   int                  `json:"size_bytes"`
	ReceivedAt  time.Time            `json:"received_at"`
	FetchedAt   *time.Time           `json:"fetched_at,omitempty"`
	DeliveredAt *time.Time           `json:"delivered_at,omitempty"`
	Timing      *PullTimingBreakdown `json:"timing,omitempty"`
	DeletedAt   *time.Time           `json:"deleted_at,omitempty"`
}

// PullEventDetail represents a pull event including payload.
type PullEventDetail struct {
	ID                string               `json:"id"`
	EventType         *string              `json:"event_type,omitempty"`
	Status            string               `json:"status"`
	ContentType       string               `json:"content_type"`
	Payload           any                  `json:"payload"`
	Headers           *map[string]string   `json:"headers,omitempty"`
	SizeBytes         int                  `json:"size_bytes"`
	ReceivedAt        time.Time            `json:"received_at"`
	FetchedAt         *time.Time           `json:"fetched_at,omitempty"`
	DeliveredAt       *time.Time           `json:"delivered_at,omitempty"`
	Timing            *PullTimingBreakdown `json:"timing,omitempty"`
	DeletedAt         *time.Time           `json:"deleted_at,omitempty"`
	DeletedByUserID   *string              `json:"deleted_by_user_id,omitempty"`
	DeletedByAPIKeyID *string              `json:"deleted_by_api_key_id,omitempty"`
}

// ListPullEventsResponse represents paginated pull events.
type ListPullEventsResponse struct {
	Events     []PullEventSummary
	HasMore    bool
	NextCursor *string
}

// AckPullEventsRequest acknowledges pull events.
type AckPullEventsRequest struct {
	EventIDs []string `json:"event_ids"`
}

// AckPullEventsResponse represents pull event acknowledgement counts.
type AckPullEventsResponse struct {
	Acknowledged int `json:"acknowledged"`
}

// PullLogsFilter represents filters for pull logs.
type PullLogsFilter struct {
	PullEndpointID *string
	Status         *string
	EventType      *string
	StartTime      *time.Time
	EndTime        *time.Time
	Limit          *int
	Cursor         *string
}

// PullLogEntry represents a single pull log entry.
type PullLogEntry struct {
	EventID        string               `json:"event_id"`
	PullEndpointID string               `json:"pull_endpoint_id"`
	EndpointName   *string              `json:"endpoint_name,omitempty"`
	EventType      *string              `json:"event_type,omitempty"`
	Status         string               `json:"status"`
	SizeBytes      int                  `json:"size_bytes"`
	ReceivedAt     time.Time            `json:"received_at"`
	FetchedAt      *time.Time           `json:"fetched_at,omitempty"`
	DeliveredAt    *time.Time           `json:"delivered_at,omitempty"`
	Timing         *PullTimingBreakdown `json:"timing,omitempty"`
}

// PullLogsResponse represents paginated pull logs.
type PullLogsResponse struct {
	Entries    []PullLogEntry
	HasMore    bool
	NextCursor *string
}

// ListEndpointsResponse represents the response from listing endpoints.
type ListEndpointsResponse struct {
	Endpoints  []EndpointSummary
	HasMore    bool
	NextCursor *string
}

// EndpointsFilter represents filtering options for listing endpoints.
type EndpointsFilter struct {
	Limit     *int
	Cursor    *string
	EventType *string
}

// SigningKey represents an endpoint signing key.
type SigningKey struct {
	ID        string    `json:"id"`
	KeyHint   string    `json:"key_hint"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateSigningKeyResponse is the one-time payload returned when a signing key is created.
type CreateSigningKeyResponse struct {
	ID            string    `json:"id"`
	SigningSecret string    `json:"signing_secret"`
	KeyHint       string    `json:"key_hint"`
	CreatedAt     time.Time `json:"created_at"`
}

// SubscriptionLimits describes plan limits.
type SubscriptionLimits struct {
	Plan             string `json:"plan"`
	MessagesPerMonth int    `json:"messages_per_month"`
	MaxProjects      int    `json:"max_projects"`
	MaxEndpoints     int    `json:"max_endpoints"`
	RetentionDays    int    `json:"retention_days"`

	OverageRatePerMessage float64 `json:"overage_rate_per_message"`
}

// SubscriptionUsage describes current billing usage.
type SubscriptionUsage struct {
	MessagesUsed           int       `json:"messages_used"`
	OverageCount           int       `json:"overage_count"`
	OverageRate            float64   `json:"overage_rate"`
	EstimatedOverageCharge float64   `json:"estimated_overage_charge"`
	PeriodStart            time.Time `json:"period_start"`
	PeriodEnd              time.Time `json:"period_end"`
}

// Subscription represents subscription details.
type Subscription struct {
	Plan              string             `json:"plan"`
	Status            string             `json:"status"`
	Limits            SubscriptionLimits `json:"limits"`
	Usage             SubscriptionUsage  `json:"usage"`
	CancelAtPeriodEnd bool               `json:"cancel_at_period_end"`
	CurrentPeriodEnd  time.Time          `json:"current_period_end"`
}

// UsageHistoryRow represents a billing usage history row.
type UsageHistoryRow struct {
	PeriodStart  string `json:"period_start"`
	PeriodEnd    string `json:"period_end"`
	MessageCount int    `json:"message_count"`
	OverageCount int    `json:"overage_count"`
	PlanLimit    *int   `json:"plan_limit,omitempty"`
}

// UsageHistoryResponse represents paginated usage history.
type UsageHistoryResponse struct {
	Rows    []UsageHistoryRow
	Total   int
	Limit   int
	Offset  int
	HasMore bool
}

// InvoiceLine represents a single invoice line.
type InvoiceLine struct {
	Description string `json:"description"`
	Amount      int    `json:"amount"`
	Quantity    int    `json:"quantity"`
}

// Invoice represents an invoice.
type Invoice struct {
	ID               string        `json:"id"`
	Status           string        `json:"status"`
	AmountDue        int           `json:"amount_due"`
	AmountPaid       int           `json:"amount_paid"`
	Currency         string        `json:"currency"`
	PeriodStart      time.Time     `json:"period_start"`
	PeriodEnd        time.Time     `json:"period_end"`
	Created          time.Time     `json:"created"`
	InvoicePDF       *string       `json:"invoice_pdf,omitempty"`
	HostedInvoiceURL *string       `json:"hosted_invoice_url,omitempty"`
	Lines            []InvoiceLine `json:"lines"`
}

// InvoicesFilter represents pagination options for invoice listings.
type InvoicesFilter struct {
	Limit         *int
	StartingAfter *string
}

// InvoicesResponse represents invoice history.
type InvoicesResponse struct {
	Invoices []Invoice
	HasMore  bool
}

// InboundEndpoint represents a full inbound endpoint.
type InboundEndpoint struct {
	ID                     string     `json:"id"`
	Name                   string     `json:"name"`
	Description            *string    `json:"description,omitempty"`
	URL                    string     `json:"url"`
	Mode                   string     `json:"mode"`
	Ephemeral              *bool      `json:"ephemeral,omitempty"`
	ExpiresAt              *time.Time `json:"expires_at,omitempty"`
	IngestURL              *string    `json:"ingest_url,omitempty"`
	Active                 bool       `json:"active"`
	Paused                 bool       `json:"paused"`
	VerifyStaticToken      bool       `json:"verify_static_token"`
	VerifyHMAC             bool       `json:"verify_hmac"`
	HMACSignatureEncoding  *string    `json:"hmac_signature_encoding,omitempty"`
	HMACSignatureScheme    *string    `json:"hmac_signature_scheme,omitempty"`
	VerifyIPAllowlist      bool       `json:"verify_ip_allowlist"`
	IngestResponseCode     int        `json:"ingest_response_code"`
	IdempotencyHeaderNames []string   `json:"idempotency_header_names"`
	SigningEnabled         bool       `json:"signing_enabled"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

// InboundEndpointSummary represents a summary inbound endpoint.
type InboundEndpointSummary struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	URL       string     `json:"url"`
	Mode      string     `json:"mode"`
	Ephemeral *bool      `json:"ephemeral,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Active    bool       `json:"active"`
	Paused    bool       `json:"paused"`
	CreatedAt time.Time  `json:"created_at"`
}

// CreateInboundEndpointRequest represents a request to create an inbound endpoint.
type CreateInboundEndpointRequest struct {
	Name                   *string   `json:"name,omitempty"`
	Description            *string   `json:"description,omitempty"`
	Mode                   *string   `json:"mode,omitempty"`
	URL                    *string   `json:"url,omitempty"`
	VerifyStaticToken      *bool     `json:"verify_static_token,omitempty"`
	TokenHeaderName        *string   `json:"token_header_name,omitempty"`
	TokenQueryParam        *string   `json:"token_query_param,omitempty"`
	TokenValue             *string   `json:"token_value,omitempty"`
	VerifyHMAC             *bool     `json:"verify_hmac,omitempty"`
	HMACHeaderName         *string   `json:"hmac_header_name,omitempty"`
	HMACSignatureEncoding  *string   `json:"hmac_signature_encoding,omitempty"`
	HMACSignatureScheme    *string   `json:"hmac_signature_scheme,omitempty"`
	HMACSecret             *string   `json:"hmac_secret,omitempty"`
	TimestampHeaderName    *string   `json:"timestamp_header_name,omitempty"`
	TimestampTTLSeconds    *int      `json:"timestamp_ttl_seconds,omitempty"`
	VerifyIPAllowlist      *bool     `json:"verify_ip_allowlist,omitempty"`
	AllowedCIDRs           *[]string `json:"allowed_cidrs,omitempty"`
	IdempotencyHeaderNames *[]string `json:"idempotency_header_names,omitempty"`
	IngestResponseCode     *int      `json:"ingest_response_code,omitempty"`
	SigningEnabled         *bool     `json:"signing_enabled,omitempty"`
	Ephemeral              *bool     `json:"ephemeral,omitempty"`
	TTLMinutes             *int      `json:"ttl_minutes,omitempty"`
}

// CreateInboundEndpointResponse represents the one-time inbound endpoint creation payload.
type CreateInboundEndpointResponse struct {
	ID                    string     `json:"id"`
	Name                  string     `json:"name"`
	URL                   string     `json:"url"`
	Mode                  string     `json:"mode"`
	IngestURL             string     `json:"ingest_url"`
	SecretToken           string     `json:"secret_token"`
	HMACSignatureEncoding *string    `json:"hmac_signature_encoding,omitempty"`
	HMACSignatureScheme   *string    `json:"hmac_signature_scheme,omitempty"`
	Ephemeral             *bool      `json:"ephemeral,omitempty"`
	ExpiresAt             *time.Time `json:"expires_at,omitempty"`
	SigningKeyID          *string    `json:"signing_key_id,omitempty"`
	SigningSecret         *string    `json:"signing_secret,omitempty"`
	KeyHint               *string    `json:"key_hint,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
}

// UpdateInboundEndpointRequest represents a request to update an inbound endpoint.
type UpdateInboundEndpointRequest struct {
	Name                   *string   `json:"name,omitempty"`
	Description            *string   `json:"description,omitempty"`
	Mode                   *string   `json:"mode,omitempty"`
	URL                    *string   `json:"url,omitempty"`
	VerifyStaticToken      *bool     `json:"verify_static_token,omitempty"`
	TokenHeaderName        *string   `json:"token_header_name,omitempty"`
	TokenQueryParam        *string   `json:"token_query_param,omitempty"`
	TokenValue             *string   `json:"token_value,omitempty"`
	VerifyHMAC             *bool     `json:"verify_hmac,omitempty"`
	HMACHeaderName         *string   `json:"hmac_header_name,omitempty"`
	HMACSignatureEncoding  *string   `json:"hmac_signature_encoding,omitempty"`
	HMACSignatureScheme    *string   `json:"hmac_signature_scheme,omitempty"`
	HMACSecret             *string   `json:"hmac_secret,omitempty"`
	TimestampHeaderName    *string   `json:"timestamp_header_name,omitempty"`
	TimestampTTLSeconds    *int      `json:"timestamp_ttl_seconds,omitempty"`
	VerifyIPAllowlist      *bool     `json:"verify_ip_allowlist,omitempty"`
	AllowedCIDRs           *[]string `json:"allowed_cidrs,omitempty"`
	IdempotencyHeaderNames *[]string `json:"idempotency_header_names,omitempty"`
	IngestResponseCode     *int      `json:"ingest_response_code,omitempty"`
	SigningEnabled         *bool     `json:"signing_enabled,omitempty"`
}

// ListInboundEndpointsResponse represents paginated inbound endpoints.
type ListInboundEndpointsResponse struct {
	Endpoints  []InboundEndpointSummary
	HasMore    bool
	NextCursor *string
}

// InboundEndpointsFilter represents inbound endpoint list filters.
type InboundEndpointsFilter struct {
	Limit  *int
	Cursor *string
}

// ListenFilter represents options for the listen polling endpoint.
type ListenFilter struct {
	After *string
}

// ListenMessage represents a single message from the listen endpoint.
type ListenMessage struct {
	MessageID    string            `json:"message_id"`
	ContentType  string            `json:"content_type"`
	Headers      map[string]string `json:"headers"`
	SizeBytes    int               `json:"size_bytes"`
	ReceivedAt   time.Time         `json:"received_at"`
	Body         any               `json:"body,omitempty"`
	BodyEncoding *string           `json:"body_encoding,omitempty"`
	BodyError    *string           `json:"body_error,omitempty"`
}

// ListenInboundEndpointResponse represents the response from the listen polling endpoint.
type ListenInboundEndpointResponse struct {
	Messages   []ListenMessage
	NextCursor *string
}

// InboundReplayAllRequest represents replay-all filters for inbound messages.
type InboundReplayAllRequest struct {
	Status            MessageStatus
	InboundEndpointID *string
	Limit             *int
}

// InboundLogsFilter represents filters for inbound logs.
type InboundLogsFilter struct {
	Status            *MessageStatus
	InboundEndpointID *string
	StartTime         *time.Time
	EndTime           *time.Time
	Limit             *int
	Cursor            *string
}

// InboundLogEntry represents a single inbound log entry.
type InboundLogEntry struct {
	MessageID         string        `json:"message_id"`
	InboundEndpointID string        `json:"inbound_endpoint_id"`
	Endpoint          string        `json:"endpoint"`
	Status            MessageStatus `json:"status"`
	AttemptCount      int           `json:"attempt_count"`
	ReceivedAt        time.Time     `json:"received_at"`
	DeliveredAt       *time.Time    `json:"delivered_at,omitempty"`
	ResponseStatus    *int          `json:"response_status,omitempty"`
	ResponseLatencyMs *int          `json:"response_latency_ms,omitempty"`
	LastError         *string       `json:"last_error,omitempty"`
	TotalDeliveryMs   *int          `json:"total_delivery_ms,omitempty"`
	DeletedAt         *time.Time    `json:"deleted_at,omitempty"`
}

// InboundLogsResponse represents paginated inbound logs.
type InboundLogsResponse struct {
	Logs       []InboundLogEntry
	HasMore    bool
	NextCursor *string
}

// InboundMetrics represents aggregated inbound metrics.
type InboundMetrics struct {
	Window            MetricsWindow `json:"window"`
	TotalMessages     int           `json:"total_messages"`
	Succeeded         int           `json:"succeeded"`
	Failed            int           `json:"failed"`
	Retries           int           `json:"retries"`
	SuccessRate       float64       `json:"success_rate"`
	AvgLatencyMs      int           `json:"avg_latency_ms"`
	AvgDeliveryTimeMs int           `json:"avg_delivery_time_ms"`
}

// InboundRejection represents a rejected inbound request.
type InboundRejection struct {
	ID                string    `json:"id"`
	ReasonCode        string    `json:"reason_code"`
	ReceivedAt        time.Time `json:"received_at"`
	InboundEndpointID *string   `json:"inbound_endpoint_id,omitempty"`
	ReasonDetail      *string   `json:"reason_detail,omitempty"`
	SourceIP          *string   `json:"source_ip,omitempty"`
	HeadersRedacted   *string   `json:"headers_redacted,omitempty"`
}

// InboundRejectionsFilter represents filters for inbound rejections.
type InboundRejectionsFilter struct {
	InboundEndpointID *string
	StartTime         *time.Time
	EndTime           *time.Time
	Limit             *int
	Cursor            *string
}

// InboundRejectionsResponse represents paginated inbound rejections.
type InboundRejectionsResponse struct {
	Rejections []InboundRejection
	HasMore    bool
	NextCursor *string
}

// AttemptRecord represents a single delivery attempt for a message.
type AttemptRecord struct {
	ID                    string             `json:"id"`
	AttemptNo             int                `json:"attempt_no"`
	CreatedAt             time.Time          `json:"created_at"`
	ResponseStatus        *int               `json:"response_status,omitempty"`
	ResponseLatencyMs     *int               `json:"response_latency_ms,omitempty"`
	ProcessingMs          *int               `json:"processing_ms,omitempty"`
	ErrorText             *string            `json:"error_text,omitempty"`
	ResponseHeaders       *map[string]string `json:"response_headers,omitempty"`
	RetryType             *string            `json:"retry_type,omitempty"`
	RetryAfterSeconds     *int               `json:"retry_after_seconds,omitempty"`
	ResolvedIP            *string            `json:"resolved_ip,omitempty"`
	RequestHeaders        *map[string]string `json:"request_headers,omitempty"`
	DnsMs                 *int               `json:"dns_ms,omitempty"`
	TcpConnectMs          *int               `json:"tcp_connect_ms,omitempty"`
	TlsHandshakeMs        *int               `json:"tls_handshake_ms,omitempty"`
	TtfbMs                *int               `json:"ttfb_ms,omitempty"`
	TransferMs            *int               `json:"transfer_ms,omitempty"`
	ConnReused            *bool              `json:"conn_reused,omitempty"`
	ResponseBodyURL       *string            `json:"response_body_url,omitempty"`
	ResponseBodyTruncated *bool              `json:"response_body_truncated,omitempty"`
}

// AttemptsResponse represents a paginated list of delivery attempts.
type AttemptsResponse struct {
	Attempts []AttemptRecord
	HasMore  bool
}

// InboundMessage represents a full inbound message.
type InboundMessage struct {
	ID                string        `json:"id"`
	ProjectID         string        `json:"project_id"`
	InboundEndpointID string        `json:"inbound_endpoint_id"`
	Status            MessageStatus `json:"status"`
	AttemptCount      int           `json:"attempt_count"`
	ReplayCount       int           `json:"replay_count"`
	ReceivedAt        time.Time     `json:"received_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
	ContentType       *string       `json:"content_type,omitempty"`
	SizeBytes         *int          `json:"size_bytes,omitempty"`
	PayloadSHA256     *string       `json:"payload_sha256,omitempty"`
	IdempotencyKey    *string       `json:"idempotency_key,omitempty"`
	NextAttemptAt     *time.Time    `json:"next_attempt_at,omitempty"`
	LastError         *string       `json:"last_error,omitempty"`
	ResponseStatus    *int          `json:"response_status,omitempty"`
	ResponseLatencyMs *int          `json:"response_latency_ms,omitempty"`
	QueueWaitMs       *int          `json:"queue_wait_ms,omitempty"`
	TotalDeliveryMs   *int          `json:"total_delivery_ms,omitempty"`
	DeliveredAt       *time.Time    `json:"delivered_at,omitempty"`
	FailedAt          *time.Time    `json:"failed_at,omitempty"`
	RetentionHours    *int          `json:"retention_hours,omitempty"`
	DeletedAt         *time.Time    `json:"deleted_at,omitempty"`
	DeletedByUserID   *string       `json:"deleted_by_user_id,omitempty"`
	DeletedByAPIKeyID *string       `json:"deleted_by_api_key_id,omitempty"`
}

// CreateExportRequest represents an export creation request.
type CreateExportRequest struct {
	StartTime  time.Time      `json:"start_time"`
	EndTime    time.Time      `json:"end_time"`
	Status     *MessageStatus `json:"status,omitempty"`
	EndpointID *string        `json:"endpoint_id,omitempty"`

	Direction         *string `json:"direction,omitempty"`
	InboundEndpointID *string `json:"inbound_endpoint_id,omitempty"`
}

// ExportRecord represents an export job.
type ExportRecord struct {
	ID                      string         `json:"id"`
	ProjectID               string         `json:"project_id"`
	Status                  string         `json:"status"`
	FilterStartTime         time.Time      `json:"filter_start_time"`
	FilterEndTime           time.Time      `json:"filter_end_time"`
	FilterStatus            *MessageStatus `json:"filter_status,omitempty"`
	FilterEndpointID        *string        `json:"filter_endpoint_id,omitempty"`
	FilterInboundEndpointID *string        `json:"filter_inbound_endpoint_id,omitempty"`
	Direction               *string        `json:"direction,omitempty"`
	RowCount                *int           `json:"row_count,omitempty"`
	FileSizeBytes           *int           `json:"file_size_bytes,omitempty"`
	ErrorMessage            *string        `json:"error_message,omitempty"`
	StartedAt               *time.Time     `json:"started_at,omitempty"`
	CompletedAt             *time.Time     `json:"completed_at,omitempty"`
	ExpiresAt               *time.Time     `json:"expires_at,omitempty"`
	CreatedAt               time.Time      `json:"created_at"`
}

// DownloadExportResponse contains the presigned download URL returned by the redirect.
type DownloadExportResponse struct {
	URL string
}

// apiResponse wraps all API responses.
type apiResponse[T any] struct {
	Data  T            `json:"data"`
	Meta  responseMeta `json:"meta"`
	Error *apiError    `json:"error,omitempty"`
}

type responseMeta struct {
	RequestID  string  `json:"request_id"`
	HasMore    bool    `json:"has_more,omitempty"`
	NextCursor *string `json:"next_cursor,omitempty"`
	Total      int     `json:"total,omitempty"`
	Limit      int     `json:"limit,omitempty"`
	Offset     int     `json:"offset,omitempty"`
}

type apiError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type messageActionResult struct {
	MessageID string        `json:"message_id"`
	Status    MessageStatus `json:"status"`
}

type dlqDataResponse struct {
	Messages   []DLQMessage `json:"messages"`
	HasMore    bool         `json:"has_more"`
	NextCursor *string      `json:"next_cursor,omitempty"`
}

// DeleteOutcome represents the outcome of a single delete in a batch request.
type DeleteOutcome string

const (
	DeleteOutcomeDeleted        DeleteOutcome = "deleted"
	DeleteOutcomeAlreadyDeleted DeleteOutcome = "already_deleted"
	DeleteOutcomeNotFound       DeleteOutcome = "not_found"
)

// DeleteMessageResult represents the result of deleting a single message.
type DeleteMessageResult struct {
	MessageID      string    `json:"message_id"`
	DeletedAt      time.Time `json:"deleted_at"`
	AlreadyDeleted bool      `json:"already_deleted"`
}

// DeleteEventResult represents the result of deleting a single pull event.
type DeleteEventResult struct {
	EventID        string    `json:"event_id"`
	DeletedAt      time.Time `json:"deleted_at"`
	AlreadyDeleted bool      `json:"already_deleted"`
}

// DeleteBatchRequest represents a batch delete request.
type DeleteBatchRequest struct {
	MessageIDs []string `json:"message_ids"`
}

// DeleteBatchItem represents a single per-ID outcome in a batch response.
type DeleteBatchItem struct {
	MessageID string        `json:"message_id"`
	Outcome   DeleteOutcome `json:"outcome"`
	DeletedAt *time.Time    `json:"deleted_at,omitempty"`
}

// DeleteBatchResponse represents the response to a batch delete of messages.
type DeleteBatchResponse struct {
	Results             []DeleteBatchItem `json:"results"`
	DeletedCount        int               `json:"deleted_count"`
	AlreadyDeletedCount int               `json:"already_deleted_count"`
	NotFoundCount       int               `json:"not_found_count"`
}

// DeleteEventBatchItem represents a per-ID outcome for pull event batch delete.
type DeleteEventBatchItem struct {
	EventID   string        `json:"event_id"`
	Outcome   DeleteOutcome `json:"outcome"`
	DeletedAt *time.Time    `json:"deleted_at,omitempty"`
}

// DeleteEventBatchResponse represents the response to a batch delete of pull events.
type DeleteEventBatchResponse struct {
	Results             []DeleteEventBatchItem `json:"results"`
	DeletedCount        int                    `json:"deleted_count"`
	AlreadyDeletedCount int                    `json:"already_deleted_count"`
	NotFoundCount       int                    `json:"not_found_count"`
}

// DeleteErrorCode is a machine-readable code for a failed or partially failed delete-all.
type DeleteErrorCode string

const (
	DeleteErrorDeleteFailed         DeleteErrorCode = "DELETE_FAILED"
	DeleteErrorPartialDeleteFailure DeleteErrorCode = "PARTIAL_DELETE_FAILURE"
)

// DeletePartialError describes a partial-failure error from a delete-all response.
type DeletePartialError struct {
	Code    DeleteErrorCode `json:"code"`
	Message string          `json:"message"`
}

// DeleteAllResponse represents the response to a delete-all of outbound or inbound messages.
type DeleteAllResponse struct {
	Deleted           int                 `json:"deleted"`
	DeletedMessageIDs []string            `json:"deleted_message_ids"`
	Error             *DeletePartialError `json:"error,omitempty"`
}

// DeletePullEventsAllResponse represents the response to a delete-all of pull events.
type DeletePullEventsAllResponse struct {
	Deleted         int                 `json:"deleted"`
	DeletedEventIDs []string            `json:"deleted_event_ids"`
	Error           *DeletePartialError `json:"error,omitempty"`
}

// DeleteMessagesAllRequest represents filter options for /v1/messages/delete-all.
type DeleteMessagesAllRequest struct {
	Status        *string
	EndpointID    *string
	CreatedAfter  *time.Time
	CreatedBefore *time.Time
	Limit         *int
}

// DeleteInboundMessagesAllRequest represents filter options for /v1/inbound-messages/delete-all.
type DeleteInboundMessagesAllRequest struct {
	Status            *string
	InboundEndpointID *string
	ReceivedAfter     *time.Time
	ReceivedBefore    *time.Time
	Limit             *int
}

// DeletePullEventsAllRequest represents filter options for /v1/pull-endpoints/{id}/events/delete-all.
type DeletePullEventsAllRequest struct {
	Status         *string
	EventType      *string
	ReceivedAfter  *time.Time
	ReceivedBefore *time.Time
	Limit          *int
}

// ActorLookupRequest represents the parameters for /v1/actors/lookup.
type ActorLookupRequest struct {
	UserIDs   []string
	APIKeyIDs []string
}

// ActorUser represents a resolved user identity.
type ActorUser struct {
	Email string `json:"email"`
}

// ActorAPIKey represents a resolved API key display name.
type ActorAPIKey struct {
	Label string `json:"label"`
}

// ActorLookupResponse represents the response from /v1/actors/lookup.
type ActorLookupResponse struct {
	Users   map[string]ActorUser   `json:"users,omitempty"`
	APIKeys map[string]ActorAPIKey `json:"api_keys,omitempty"`
}

// ReplayAllDryRunResponse is the replay-all response when dry_run=true.
type ReplayAllDryRunResponse struct {
	Data ReplayAllDryRunResult `json:"data"`
	Meta ReplayAllDryRunMeta   `json:"meta"`
}

// ReplayAllDryRunResult holds the number of messages a real replay would attempt.
type ReplayAllDryRunResult struct {
	WouldReplay int `json:"would_replay"`
}

// ReplayAllDryRunMeta holds dry-run response metadata.
type ReplayAllDryRunMeta struct {
	RequestID string `json:"request_id"`
}

// ListMessageActionsParams are the paging parameters for listing message actions.
type ListMessageActionsParams struct {
	Cursor string
	Limit  int
}

// MessageAction is one requested action on a message. Via and ClientName are
// self-reported display values and must not be used for access control.
type MessageAction struct {
	ID         string    `json:"id"`
	Action     string    `json:"action"`
	UserID     *string   `json:"user_id"`
	APIKeyID   *string   `json:"api_key_id"`
	Via        string    `json:"via"`
	ClientName *string   `json:"client_name"`
	CreatedAt  time.Time `json:"created_at"`
}

// ListMessageActionsResponse is one page of message actions.
type ListMessageActionsResponse struct {
	Actions    []MessageAction
	HasMore    bool
	NextCursor *string
}

// EventSubscriptions selects which events an endpoint receives. Entries are exact
// event type names or `prefix.*` wildcards. Both lists empty means all events.
type EventSubscriptions struct {
	EventTypes []string `json:"event_types"`
	Groups     []string `json:"groups"`
}

// UnmarshalJSON normalises null or missing lists to empty ones.
func (s *EventSubscriptions) UnmarshalJSON(data []byte) error {
	type wire EventSubscriptions
	var w wire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	if w.EventTypes == nil {
		w.EventTypes = []string{}
	}
	if w.Groups == nil {
		w.Groups = []string{}
	}
	*s = EventSubscriptions(w)
	return nil
}

// MarshalJSON always emits both lists, using [] for a nil slice.
func (s EventSubscriptions) MarshalJSON() ([]byte, error) {
	type wire EventSubscriptions
	if s.EventTypes == nil {
		s.EventTypes = []string{}
	}
	if s.Groups == nil {
		s.Groups = []string{}
	}
	return json.Marshal(wire(s))
}

// Optional distinguishes an omitted field from an explicit null in PATCH requests.
// The zero value is omitted. Use Some to set a value and Null to clear it.
type Optional[T any] struct {
	set   bool
	value *T
}

// Some returns an Optional that sends value.
func Some[T any](value T) Optional[T] {
	return Optional[T]{set: true, value: &value}
}

// Null returns an Optional that sends an explicit JSON null.
func Null[T any]() Optional[T] {
	return Optional[T]{set: true}
}

// SendEventRequest represents a typed send. Without EndpointID the event is fanned out
// to every endpoint whose subscriptions match.
type SendEventRequest struct {
	EventType      string            `json:"event_type"`
	Payload        any               `json:"payload"`
	EndpointID     string            `json:"endpoint_id,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	RetentionHours *int              `json:"retention_hours,omitempty"`
}

// SendEventResponse represents the response from a typed send.
type SendEventResponse struct {
	EventID   string  `json:"event_id"`
	EventType string  `json:"event_type"`
	Status    string  `json:"status"`
	MessageID *string `json:"message_id,omitempty"`
}

// EventType represents an entry in the event type catalog.
type EventType struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Description   string         `json:"description,omitempty"`
	Group         *string        `json:"group,omitempty"`
	Schema        map[string]any `json:"schema,omitempty"`
	SamplePayload any            `json:"sample_payload,omitempty"`
	Deprecated    bool           `json:"deprecated"`
	Public        bool           `json:"public"`
	AutoCreated   bool           `json:"auto_created"`
	ArchivedAt    *time.Time     `json:"archived_at,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// CreateEventTypeRequest represents a request to create an event type.
type CreateEventTypeRequest struct {
	Name          string         `json:"name"`
	Description   *string        `json:"description,omitempty"`
	Group         *string        `json:"group,omitempty"`
	Schema        map[string]any `json:"schema,omitempty"`
	SamplePayload any            `json:"sample_payload,omitempty"`
	Deprecated    *bool          `json:"deprecated,omitempty"`
	Public        *bool          `json:"public,omitempty"`
}

// UpdateEventTypeRequest represents a request to update an event type. Group, Schema and
// SamplePayload are omitted unless set; use Null to clear them.
type UpdateEventTypeRequest struct {
	Description   *string
	Group         Optional[string]
	Schema        Optional[map[string]any]
	SamplePayload Optional[any]
	Deprecated    *bool
	Public        *bool
}

// MarshalJSON omits unset fields and sends explicit nulls for cleared ones.
func (r UpdateEventTypeRequest) MarshalJSON() ([]byte, error) {
	fields := map[string]any{}
	if r.Description != nil {
		fields["description"] = r.Description
	}
	if r.Deprecated != nil {
		fields["deprecated"] = r.Deprecated
	}
	if r.Public != nil {
		fields["public"] = r.Public
	}
	if r.Group.set {
		fields["group"] = r.Group.value
	}
	if r.Schema.set {
		fields["schema"] = r.Schema.value
	}
	if r.SamplePayload.set {
		fields["sample_payload"] = r.SamplePayload.value
	}
	return json.Marshal(fields)
}

// EventTypesFilter represents filtering options for listing event types.
type EventTypesFilter struct {
	Limit           *int
	Cursor          *string
	Group           *string
	NamePrefix      *string
	IncludeArchived *bool
}

// ListEventTypesResponse represents a page of event types.
type ListEventTypesResponse struct {
	EventTypes []EventType
	HasMore    bool
	NextCursor *string
}

// EventTypeGroup represents a group name and its number of active event types.
type EventTypeGroup struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Event represents an event created by a typed send.
type Event struct {
	ID             string            `json:"id"`
	ProjectID      string            `json:"project_id"`
	EventType      string            `json:"event_type"`
	PayloadSHA256  string            `json:"payload_sha256"`
	ContentType    string            `json:"content_type"`
	SizeBytes      int64             `json:"size_bytes"`
	FanoutStatus   string            `json:"fanout_status"`
	MatchedCount   int               `json:"matched_count"`
	Headers        map[string]string `json:"headers,omitempty"`
	IdempotencyKey *string           `json:"idempotency_key,omitempty"`
	RetentionHours *int              `json:"retention_hours,omitempty"`
	// TargetEndpointID is a public endpoint id (ep_ followed by 32 hex characters).
	TargetEndpointID *string        `json:"target_endpoint_id,omitempty"`
	FannedOutAt      *time.Time     `json:"fanned_out_at,omitempty"`
	DeletedAt        *time.Time     `json:"deleted_at,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	PayloadAvailable bool           `json:"payload_available"`
	StatusCounts     map[string]int `json:"status_counts,omitempty"`
}

// EventMessage represents one message fanned out from an event.
type EventMessage struct {
	ID string `json:"id"`
	// EndpointID is a public endpoint id (ep_ followed by 32 hex characters).
	EndpointID    string     `json:"endpoint_id"`
	Status        string     `json:"status"`
	AttemptCount  int        `json:"attempt_count"`
	NextAttemptAt *time.Time `json:"next_attempt_at,omitempty"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// EventDetail represents an event with its payload link and a page of its messages.
type EventDetail struct {
	Event
	PayloadURL         *string        `json:"payload_url,omitempty"`
	Messages           []EventMessage `json:"messages"`
	MessagesHasMore    bool           `json:"messages_has_more"`
	MessagesNextCursor *string        `json:"messages_next_cursor,omitempty"`
}

// EventsFilter represents filtering options for listing events.
type EventsFilter struct {
	Limit     *int
	Cursor    *string
	EventType *string
	Since     *time.Time
	Until     *time.Time
}

// GetEventParams controls paging of the messages returned with an event.
type GetEventParams struct {
	MessagesLimit  *int
	MessagesCursor *string
}

// ListEventsResponse represents a page of events.
type ListEventsResponse struct {
	Events     []Event
	HasMore    bool
	NextCursor *string
}

// RecoverRequest represents a request to recover events an endpoint missed.
type RecoverRequest struct {
	Since time.Time  `json:"since"`
	Until *time.Time `json:"until,omitempty"`
}

// RecoverResponse represents a newly started recover job.
type RecoverResponse struct {
	RecoverJobID string `json:"recover_job_id"`
	Status       string `json:"status"`
}

// RecoverJob represents the state of a recover job.
type RecoverJob struct {
	RecoverJobID  string     `json:"recover_job_id"`
	EndpointID    string     `json:"endpoint_id"`
	Status        string     `json:"status"`
	CreatedCount  int        `json:"created_count"`
	RequeuedCount int        `json:"requeued_count"`
	Since         time.Time  `json:"since"`
	Until         time.Time  `json:"until"`
	CreatedAt     time.Time  `json:"created_at"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
}

// SendTestEventRequest represents a request to send a test event to an endpoint.
// Payload defaults to the event type's sample payload.
type SendTestEventRequest struct {
	EventType string `json:"event_type"`
	Payload   any    `json:"payload,omitempty"`
}

// SendTestEventResponse represents the response from sending a test event.
type SendTestEventResponse struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
	EventType string `json:"event_type"`
	IsTest    bool   `json:"is_test"`
}
