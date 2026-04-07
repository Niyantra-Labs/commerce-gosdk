package commerce

import "time"

// WebhookEndpoint represents a registered webhook endpoint.
type WebhookEndpoint struct {
	ID                  string    `json:"id"`
	OrgID               string    `json:"org_id"`
	URL                 string    `json:"url"`
	Description         *string   `json:"description,omitempty"`
	SecretPrefix        *string   `json:"secret_prefix,omitempty"`
	Events              []string  `json:"events,omitempty"`
	APIVersion          *string   `json:"api_version,omitempty"`
	Status              string    `json:"status"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	LastSuccessAt       *string   `json:"last_success_at,omitempty"`
	LastFailureAt       *string   `json:"last_failure_at,omitempty"`
	DisabledAt          *string   `json:"disabled_at,omitempty"`
	DisabledReason      *string   `json:"disabled_reason,omitempty"`
	Metadata            Metadata  `json:"metadata,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// WebhookEndpointCreateParams are the parameters for creating a webhook endpoint.
type WebhookEndpointCreateParams struct {
	URL         string   `json:"url"`
	Description *string  `json:"description,omitempty"`
	Events      []string `json:"events,omitempty"`
	APIVersion  *string  `json:"api_version,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// WebhookEndpointCreateResult includes the endpoint and its signing secret.
type WebhookEndpointCreateResult struct {
	Endpoint *WebhookEndpoint `json:"endpoint"`
	Secret   string           `json:"secret"`
}

// WebhookEndpointUpdateParams are the parameters for updating a webhook endpoint.
type WebhookEndpointUpdateParams struct {
	URL            *string  `json:"url,omitempty"`
	Description    *string  `json:"description,omitempty"`
	Events         []string `json:"events,omitempty"`
	APIVersion     *string  `json:"api_version,omitempty"`
	Status         *string  `json:"status,omitempty"`
	DisabledReason *string  `json:"disabled_reason,omitempty"`
	Metadata       Metadata `json:"metadata,omitempty"`
}

// WebhookEndpointListParams are the parameters for listing webhook endpoints.
type WebhookEndpointListParams struct {
	ListParams
}

// WebhookEvent represents a webhook delivery event.
type WebhookEvent struct {
	ID                 string    `json:"id"`
	EndpointID         string    `json:"endpoint_id"`
	EventType          string    `json:"event_type"`
	EventID            string    `json:"event_id"`
	Payload            Metadata  `json:"payload,omitempty"`
	Headers            Metadata  `json:"headers,omitempty"`
	Status             string    `json:"status"`
	Attempts           int       `json:"attempts"`
	MaxAttempts        int       `json:"max_attempts"`
	NextRetryAt        *string   `json:"next_retry_at,omitempty"`
	LastAttemptedAt    *string   `json:"last_attempted_at,omitempty"`
	LastResponseCode   *int      `json:"last_response_code,omitempty"`
	LastResponseBody   *string   `json:"last_response_body,omitempty"`
	LastResponseTimeMS *int      `json:"last_response_time_ms,omitempty"`
	DeliveredAt        *string   `json:"delivered_at,omitempty"`
	LastError          *string   `json:"last_error,omitempty"`
	IdempotencyKey     *string   `json:"idempotency_key,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

// WebhookEventListParams are the parameters for listing webhook events.
type WebhookEventListParams struct {
	ListParams
	EndpointID *string `json:"endpoint_id,omitempty"`
	EventType  *string `json:"event_type,omitempty"`
}

// WebhookEventEnvelope is the payload delivered to webhook endpoints.
type WebhookEventEnvelope struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	APIVersion string    `json:"api_version"`
	CreatedAt  time.Time `json:"created_at"`
	OrgID      string    `json:"org_id"`
	Data       any       `json:"data"`
}

// Webhook event type constants.
const (
	WebhookEventTest                  = "webhook.test"
	WebhookEventLicenseIssued         = "license.issued"
	WebhookEventLicenseRevoked        = "license.revoked"
	WebhookEventLicenseSuspended      = "license.suspended"
	WebhookEventLicenseReactivated    = "license.reactivated"
	WebhookEventSubscriptionCreated   = "subscription.created"
	WebhookEventSubscriptionRenewed   = "subscription.renewed"
	WebhookEventSubscriptionCanceled  = "subscription.canceled"
	WebhookEventSubscriptionExpired   = "subscription.expired"
	WebhookEventSubscriptionPaused    = "subscription.paused"
	WebhookEventSubscriptionResumed   = "subscription.resumed"
	WebhookEventActivationCreated     = "activation.created"
	WebhookEventActivationDeactivated = "activation.deactivated"
	WebhookEventOrderCreated          = "order.created"
	WebhookEventOrderPaid             = "order.paid"
	WebhookEventOrderFailed           = "order.failed"
	WebhookEventOrderRefunded         = "order.refunded"
	WebhookEventPaymentCaptured       = "payment.captured"
	WebhookEventPaymentFailed         = "payment.failed"
	WebhookEventPaymentRefunded       = "payment.refunded"
	WebhookEventUsageReported         = "usage.reported"
	WebhookEventUsageAdjusted         = "usage.adjusted"
	WebhookEventUsageCredited         = "usage.credited"
)
