package commerce

import "time"

// Addon represents a purchasable add-on for a product.
type Addon struct {
	ID                string    `json:"id"`
	ProductID         string    `json:"product_id"`
	Name              string    `json:"name"`
	Slug              string    `json:"slug"`
	PriceCents        int64     `json:"price_cents"`
	Currency          string    `json:"currency"`
	AddonType         string    `json:"addon_type"`
	BillingMode       string    `json:"billing_mode"`
	Entitlements      Metadata  `json:"entitlements,omitempty"`
	CompatiblePlanIDs []string  `json:"compatible_plan_ids,omitempty"`
	SortOrder         int       `json:"sort_order"`
	Status            string    `json:"status"`
	Metadata          Metadata  `json:"metadata,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// AddonCreateParams are the parameters for creating an add-on.
type AddonCreateParams struct {
	ProductID         string   `json:"product_id"`
	Name              string   `json:"name"`
	Slug              string   `json:"slug"`
	PriceCents        int64    `json:"price_cents"`
	Currency          string   `json:"currency"`
	AddonType         string   `json:"addon_type"`
	BillingMode       string   `json:"billing_mode"`
	Entitlements      Metadata `json:"entitlements,omitempty"`
	CompatiblePlanIDs []string `json:"compatible_plan_ids,omitempty"`
	SortOrder         *int     `json:"sort_order,omitempty"`
	Metadata          Metadata `json:"metadata,omitempty"`
}

// AddonUpdateParams are the parameters for updating an add-on.
type AddonUpdateParams struct {
	Name              *string  `json:"name,omitempty"`
	Slug              *string  `json:"slug,omitempty"`
	PriceCents        *int64   `json:"price_cents,omitempty"`
	Currency          *string  `json:"currency,omitempty"`
	AddonType         *string  `json:"addon_type,omitempty"`
	BillingMode       *string  `json:"billing_mode,omitempty"`
	Entitlements      Metadata `json:"entitlements,omitempty"`
	CompatiblePlanIDs []string `json:"compatible_plan_ids,omitempty"`
	SortOrder         *int     `json:"sort_order,omitempty"`
	Status            *string  `json:"status,omitempty"`
	Metadata          Metadata `json:"metadata,omitempty"`
}

// AddonListParams are the parameters for listing add-ons.
type AddonListParams struct {
	ListParams
	ProductID *string `json:"product_id,omitempty"`
}

// LicenseAddon represents a purchased add-on for a license.
type LicenseAddon struct {
	ID          string    `json:"id"`
	LicenseID   string    `json:"license_id"`
	AddonID     string    `json:"addon_id"`
	PurchasedAt time.Time `json:"purchased_at"`
	ExpiresAt   *string   `json:"expires_at,omitempty"`
	Metadata    Metadata  `json:"metadata,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LicenseAddonPurchaseParams are the parameters for purchasing an add-on for a license.
type LicenseAddonPurchaseParams struct {
	AddonID  string   `json:"addon_id"`
	Metadata Metadata `json:"metadata,omitempty"`
}
