package commerce

import "time"

// Organization represents a tenant in the Commerce platform.
type Organization struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	LogoURL        *string   `json:"logo_url,omitempty"`
	Website        *string   `json:"website,omitempty"`
	BillingEmail   *string   `json:"billing_email,omitempty"`
	BillingAddress Address   `json:"billing_address,omitempty"`
	TaxID          *string   `json:"tax_id,omitempty"`
	Currency       string    `json:"currency"`
	Timezone       string    `json:"timezone"`
	Status         string    `json:"status"`
	Settings       Metadata  `json:"settings,omitempty"`
	Metadata       Metadata  `json:"metadata,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// OrganizationCreateParams are the parameters for creating an organization.
type OrganizationCreateParams struct {
	Name           string   `json:"name"`
	Slug           string   `json:"slug"`
	LogoURL        *string  `json:"logo_url,omitempty"`
	Website        *string  `json:"website,omitempty"`
	BillingEmail   *string  `json:"billing_email,omitempty"`
	BillingAddress Address  `json:"billing_address,omitempty"`
	TaxID          *string  `json:"tax_id,omitempty"`
	Currency       string   `json:"currency"`
	Timezone       string   `json:"timezone"`
	Settings       Metadata `json:"settings,omitempty"`
	Metadata       Metadata `json:"metadata,omitempty"`
}

// OrganizationUpdateParams are the parameters for updating an organization.
type OrganizationUpdateParams struct {
	Name           *string  `json:"name,omitempty"`
	Slug           *string  `json:"slug,omitempty"`
	LogoURL        *string  `json:"logo_url,omitempty"`
	Website        *string  `json:"website,omitempty"`
	BillingEmail   *string  `json:"billing_email,omitempty"`
	BillingAddress Address  `json:"billing_address,omitempty"`
	TaxID          *string  `json:"tax_id,omitempty"`
	Currency       *string  `json:"currency,omitempty"`
	Timezone       *string  `json:"timezone,omitempty"`
	Status         *string  `json:"status,omitempty"`
	Settings       Metadata `json:"settings,omitempty"`
	Metadata       Metadata `json:"metadata,omitempty"`
}

// OrganizationListParams are the parameters for listing organizations.
type OrganizationListParams struct {
	ListParams
}
