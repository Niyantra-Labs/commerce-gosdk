package commerce

import "time"

// License represents a software license.
type License struct {
	ID                       string    `json:"id"`
	ProductID                string    `json:"product_id"`
	CustomerID               string    `json:"customer_id"`
	PlanID                   *string   `json:"plan_id,omitempty"`
	SubscriptionID           *string   `json:"subscription_id,omitempty"`
	LicenseKey               string    `json:"license_key"`
	LicenseType              string    `json:"license_type"`
	SignedPayload            *string   `json:"signed_payload,omitempty"`
	Signature                *string   `json:"signature,omitempty"`
	Status                   string    `json:"status"`
	IssuedAt                 time.Time `json:"issued_at"`
	ExpiresAt                *string   `json:"expires_at,omitempty"`
	MaintenanceExpiresAt     *string   `json:"maintenance_expires_at,omitempty"`
	MaxActivations           int       `json:"max_activations"`
	CurrentActivations       int       `json:"current_activations"`
	Perpetual                bool      `json:"perpetual"`
	PerpetualFallbackVersion *string   `json:"perpetual_fallback_version,omitempty"`
	SeatLimit                *int      `json:"seat_limit,omitempty"`
	CurrentSeats             int       `json:"current_seats"`
	LastValidatedAt          *string   `json:"last_validated_at,omitempty"`
	ValidationCount          int64     `json:"validation_count"`
	RevokedAt                *string   `json:"revoked_at,omitempty"`
	RevokeReason             *string   `json:"revoke_reason,omitempty"`
	Notes                    *string   `json:"notes,omitempty"`
	Metadata                 Metadata  `json:"metadata,omitempty"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// LicenseCreateParams are the parameters for issuing a license.
type LicenseCreateParams struct {
	ProductID                string     `json:"product_id"`
	CustomerID               string     `json:"customer_id"`
	PlanID                   *string    `json:"plan_id,omitempty"`
	LicenseType              string     `json:"license_type"`
	ExpiresAt                *time.Time `json:"expires_at,omitempty"`
	MaintenanceExpiresAt     *time.Time `json:"maintenance_expires_at,omitempty"`
	MaxActivations           *int       `json:"max_activations,omitempty"`
	Perpetual                *bool      `json:"perpetual,omitempty"`
	PerpetualFallbackVersion *string    `json:"perpetual_fallback_version,omitempty"`
	SeatLimit                *int       `json:"seat_limit,omitempty"`
	Notes                    *string    `json:"notes,omitempty"`
	Metadata                 Metadata   `json:"metadata,omitempty"`
}

// LicenseBulkCreateParams are the parameters for bulk-issuing licenses.
type LicenseBulkCreateParams struct {
	LicenseCreateParams
	Count int `json:"count"`
}

// LicenseBulkCreateResponse is the response from bulk license creation.
type LicenseBulkCreateResponse struct {
	Data  []License `json:"data"`
	Count int       `json:"count"`
}

// LicenseUpdateParams are the parameters for updating a license.
type LicenseUpdateParams struct {
	Notes    *string  `json:"notes,omitempty"`
	Metadata Metadata `json:"metadata,omitempty"`
}

// LicenseListParams are the parameters for listing licenses.
type LicenseListParams struct {
	ListParams
	ProductID  *string `json:"product_id,omitempty"`
	CustomerID *string `json:"customer_id,omitempty"`
}

// LicenseRevokeParams are the parameters for revoking a license.
type LicenseRevokeParams struct {
	Reason string `json:"reason"`
}

// LicenseSuspendParams are the parameters for suspending a license.
type LicenseSuspendParams struct {
	Reason string `json:"reason"`
}

// LicenseValidateParams are the parameters for validating a license.
type LicenseValidateParams struct {
	LicenseKey     string  `json:"license_key"`
	ProductVersion *string `json:"product_version,omitempty"`
}

// LicenseValidationResponse is the response from license validation.
type LicenseValidationResponse struct {
	Valid                bool                        `json:"valid"`
	License              *License                    `json:"license,omitempty"`
	Features             map[string]ResolvedFeature  `json:"features,omitempty"`
	MaintenanceActive    bool                        `json:"maintenance_active"`
	DaysUntilExpiry      *int                        `json:"days_until_expiry,omitempty"`
	ActivationsRemaining int                         `json:"activations_remaining"`
	ErrorCode            string                      `json:"error_code,omitempty"`
	ErrorMessage         string                      `json:"error_message,omitempty"`
}

// ResolvedFeature represents a resolved feature entitlement for a license.
type ResolvedFeature struct {
	Enabled       bool     `json:"enabled"`
	Value         any      `json:"value,omitempty"`
	ConfigPayload Metadata `json:"config_payload,omitempty"`
	SeatLimit     *int     `json:"seat_limit,omitempty"`
	UsageCap      *int64   `json:"usage_cap,omitempty"`
	ExpiresAt     *string  `json:"expires_at,omitempty"`
}
