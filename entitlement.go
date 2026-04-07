package commerce

import "time"

// Entitlement represents a feature entitlement rule.
type Entitlement struct {
	ID                string    `json:"id"`
	ProductID         string    `json:"product_id"`
	PlanID            *string   `json:"plan_id,omitempty"`
	LicenseID         *string   `json:"license_id,omitempty"`
	AddonID           *string   `json:"addon_id,omitempty"`
	FeatureKey        string    `json:"feature_key"`
	Enabled           bool      `json:"enabled"`
	Value             any       `json:"value,omitempty"`
	ConfigPayload     Metadata  `json:"config_payload,omitempty"`
	SeatLimit         *int      `json:"seat_limit,omitempty"`
	UsageCap          *int64    `json:"usage_cap,omitempty"`
	Source            string    `json:"source"`
	ExpiresAt         *string   `json:"expires_at,omitempty"`
	VersionConstraint *string   `json:"version_constraint,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// EntitlementCreateParams are the parameters for creating an entitlement rule.
type EntitlementCreateParams struct {
	ProductID         string   `json:"product_id"`
	PlanID            *string  `json:"plan_id,omitempty"`
	LicenseID         *string  `json:"license_id,omitempty"`
	AddonID           *string  `json:"addon_id,omitempty"`
	FeatureKey        string   `json:"feature_key"`
	Enabled           *bool    `json:"enabled,omitempty"`
	Value             any      `json:"value,omitempty"`
	ConfigPayload     Metadata `json:"config_payload,omitempty"`
	SeatLimit         *int     `json:"seat_limit,omitempty"`
	UsageCap          *int64   `json:"usage_cap,omitempty"`
	ExpiresAt         *string  `json:"expires_at,omitempty"`
	VersionConstraint *string  `json:"version_constraint,omitempty"`
}

// EntitlementUpdateParams are the parameters for updating an entitlement rule.
type EntitlementUpdateParams struct {
	Enabled           *bool    `json:"enabled,omitempty"`
	Value             any      `json:"value,omitempty"`
	ConfigPayload     Metadata `json:"config_payload,omitempty"`
	SeatLimit         *int     `json:"seat_limit,omitempty"`
	UsageCap          *int64   `json:"usage_cap,omitempty"`
	ExpiresAt         *string  `json:"expires_at,omitempty"`
	VersionConstraint *string  `json:"version_constraint,omitempty"`
}

// EntitlementListParams are the parameters for listing entitlements.
type EntitlementListParams struct {
	ListParams
	ProductID *string `json:"product_id,omitempty"`
	PlanID    *string `json:"plan_id,omitempty"`
}

// EntitlementOverrideParams are the parameters for upserting a license-specific override.
type EntitlementOverrideParams struct {
	FeatureKey        string   `json:"feature_key"`
	Enabled           *bool    `json:"enabled,omitempty"`
	Value             any      `json:"value,omitempty"`
	ConfigPayload     Metadata `json:"config_payload,omitempty"`
	SeatLimit         *int     `json:"seat_limit,omitempty"`
	UsageCap          *int64   `json:"usage_cap,omitempty"`
	Reason            *string  `json:"reason,omitempty"`
	ExpiresAt         *string  `json:"expires_at,omitempty"`
	VersionConstraint *string  `json:"version_constraint,omitempty"`
}
