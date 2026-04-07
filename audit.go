package commerce

import "time"

// AuditLog represents an audit trail entry.
type AuditLog struct {
	ID            string    `json:"id"`
	OrgID         string    `json:"org_id"`
	ActorID       *string   `json:"actor_id,omitempty"`
	ActorType     string    `json:"actor_type"`
	ActorDisplay  string    `json:"actor_display"`
	Action        string    `json:"action"`
	TargetType    string    `json:"target_type"`
	TargetID      string    `json:"target_id"`
	TargetDisplay string    `json:"target_display"`
	Changes       Metadata  `json:"changes,omitempty"`
	PreviousState Metadata  `json:"previous_state,omitempty"`
	Metadata      Metadata  `json:"metadata,omitempty"`
	IPAddress     *string   `json:"ip_address,omitempty"`
	UserAgent     *string   `json:"user_agent,omitempty"`
	CorrelationID *string   `json:"correlation_id,omitempty"`
	RequestID     *string   `json:"request_id,omitempty"`
	Severity      string    `json:"severity"`
	Category      string    `json:"category"`
	CreatedAt     time.Time `json:"created_at"`
}

// AuditLogListParams are the parameters for listing audit logs.
type AuditLogListParams struct {
	ListParams
	Action     *string `json:"action,omitempty"`
	TargetType *string `json:"target_type,omitempty"`
	TargetID   *string `json:"target_id,omitempty"`
	ActorID    *string `json:"actor_id,omitempty"`
	Severity   *string `json:"severity,omitempty"`
	Category   *string `json:"category,omitempty"`
}

// SigningKeyResponse is the response from the signing key export endpoint.
type SigningKeyResponse struct {
	PublicKey string `json:"public_key"`
}
