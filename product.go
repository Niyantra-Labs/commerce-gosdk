package commerce

import "time"

// Product represents a software product in the Commerce platform.
type Product struct {
	ID                        string    `json:"id"`
	OrgID                     string    `json:"org_id"`
	Name                      string    `json:"name"`
	Slug                      string    `json:"slug"`
	Description               *string   `json:"description,omitempty"`
	ProductType               string    `json:"product_type"`
	LogoURL                   *string   `json:"logo_url,omitempty"`
	WebsiteURL                *string   `json:"website_url,omitempty"`
	SupportEmail              *string   `json:"support_email,omitempty"`
	Status                    string    `json:"status"`
	DefaultLicenseType        *string   `json:"default_license_type,omitempty"`
	MaxActivationsDefault     *int      `json:"max_activations_default,omitempty"`
	MaintenanceDurationMonths *int      `json:"maintenance_duration_months,omitempty"`
	SigningKeyID              *string   `json:"signing_key_id,omitempty"`
	Metadata                  Metadata  `json:"metadata,omitempty"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

// ProductCreateParams are the parameters for creating a product.
type ProductCreateParams struct {
	Name                      string   `json:"name"`
	Slug                      string   `json:"slug"`
	Description               *string  `json:"description,omitempty"`
	ProductType               string   `json:"product_type"`
	LogoURL                   *string  `json:"logo_url,omitempty"`
	WebsiteURL                *string  `json:"website_url,omitempty"`
	SupportEmail              *string  `json:"support_email,omitempty"`
	DefaultLicenseType        *string  `json:"default_license_type,omitempty"`
	MaxActivationsDefault     *int     `json:"max_activations_default,omitempty"`
	MaintenanceDurationMonths *int     `json:"maintenance_duration_months,omitempty"`
	Metadata                  Metadata `json:"metadata,omitempty"`
}

// ProductUpdateParams are the parameters for updating a product.
type ProductUpdateParams struct {
	Name                      *string  `json:"name,omitempty"`
	Slug                      *string  `json:"slug,omitempty"`
	Description               *string  `json:"description,omitempty"`
	ProductType               *string  `json:"product_type,omitempty"`
	LogoURL                   *string  `json:"logo_url,omitempty"`
	WebsiteURL                *string  `json:"website_url,omitempty"`
	SupportEmail              *string  `json:"support_email,omitempty"`
	Status                    *string  `json:"status,omitempty"`
	DefaultLicenseType        *string  `json:"default_license_type,omitempty"`
	MaxActivationsDefault     *int     `json:"max_activations_default,omitempty"`
	MaintenanceDurationMonths *int     `json:"maintenance_duration_months,omitempty"`
	Metadata                  Metadata `json:"metadata,omitempty"`
}

// ProductListParams are the parameters for listing products.
type ProductListParams struct {
	ListParams
}
