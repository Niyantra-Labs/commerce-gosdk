package commerce

import "time"

// Application represents an integration application.
type Application struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id"`
	ProductID   string    `json:"product_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Environment string    `json:"environment"`
	Status      string    `json:"status"`
	Metadata    Metadata  `json:"metadata,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ApplicationCreateParams are the parameters for creating an application.
type ApplicationCreateParams struct {
	ProductID   string   `json:"product_id"`
	Name        string   `json:"name"`
	Description *string  `json:"description,omitempty"`
	Environment string   `json:"environment"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// ApplicationUpdateParams are the parameters for updating an application.
type ApplicationUpdateParams struct {
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Environment *string  `json:"environment,omitempty"`
	Status      *string  `json:"status,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// ApplicationListParams are the parameters for listing applications.
type ApplicationListParams struct {
	ListParams
	ProductID *string `json:"product_id,omitempty"`
}

// APIKey represents an API key for an application.
type APIKey struct {
	ID                 string    `json:"id"`
	ApplicationID      string    `json:"application_id"`
	Name               string    `json:"name"`
	PublicKey          string    `json:"public_key"`
	KeyPrefix          string    `json:"key_prefix"`
	Scopes             []string  `json:"scopes,omitempty"`
	RateLimitPerMinute *int      `json:"rate_limit_per_minute,omitempty"`
	Environment        string    `json:"environment"`
	AllowedIPs         []string  `json:"allowed_ips,omitempty"`
	Status             string    `json:"status"`
	LastUsedAt         *string   `json:"last_used_at,omitempty"`
	LastUsedIP         *string   `json:"last_used_ip,omitempty"`
	ExpiresAt          *string   `json:"expires_at,omitempty"`
	RevokedAt          *string   `json:"revoked_at,omitempty"`
	RevokedReason      *string   `json:"revoked_reason,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// APIKeyCreateResult includes the key and the secret (delivered once).
type APIKeyCreateResult struct {
	APIKey    *APIKey `json:"api_key"`
	SecretKey string  `json:"secret_key"`
}

// APIKeyCreateParams are the parameters for creating an API key.
type APIKeyCreateParams struct {
	ApplicationID      string   `json:"application_id"`
	Name               string   `json:"name"`
	Scopes             []string `json:"scopes,omitempty"`
	RateLimitPerMinute *int     `json:"rate_limit_per_minute,omitempty"`
	AllowedIPs         []string `json:"allowed_ips,omitempty"`
	ExpiresAt          *string  `json:"expires_at,omitempty"`
}

// APIKeyListParams are the parameters for listing API keys.
type APIKeyListParams struct {
	ListParams
	ApplicationID *string `json:"application_id,omitempty"`
}

// APIKeyRevokeParams are the parameters for revoking an API key.
type APIKeyRevokeParams struct {
	Reason string `json:"reason"`
}
