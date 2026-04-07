package commerce

import "time"

// Customer represents a customer in the Commerce platform.
type Customer struct {
	ID              string    `json:"id"`
	OrgID           string    `json:"org_id"`
	AccountID       *string   `json:"account_id,omitempty"`
	ExternalID      *string   `json:"external_id,omitempty"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Phone           *string   `json:"phone,omitempty"`
	CompanyName     *string   `json:"company_name,omitempty"`
	BillingAddress  Address   `json:"billing_address,omitempty"`
	ShippingAddress Address   `json:"shipping_address,omitempty"`
	TaxID           *string   `json:"tax_id,omitempty"`
	Currency        string    `json:"currency"`
	Locale          string    `json:"locale"`
	Status          string    `json:"status"`
	ChurnedAt       *string   `json:"churned_at,omitempty"`
	ChurnReason     *string   `json:"churn_reason,omitempty"`
	Notes           *string   `json:"notes,omitempty"`
	Tags            []string  `json:"tags,omitempty"`
	Metadata        Metadata  `json:"metadata,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CustomerCreateParams are the parameters for creating a customer.
type CustomerCreateParams struct {
	Name            string   `json:"name"`
	Email           string   `json:"email"`
	ExternalID      *string  `json:"external_id,omitempty"`
	Phone           *string  `json:"phone,omitempty"`
	CompanyName     *string  `json:"company_name,omitempty"`
	BillingAddress  Address  `json:"billing_address,omitempty"`
	ShippingAddress Address  `json:"shipping_address,omitempty"`
	TaxID           *string  `json:"tax_id,omitempty"`
	Currency        string   `json:"currency"`
	Locale          *string  `json:"locale,omitempty"`
	Notes           *string  `json:"notes,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	Metadata        Metadata `json:"metadata,omitempty"`
}

// CustomerUpdateParams are the parameters for updating a customer.
type CustomerUpdateParams struct {
	Name            *string  `json:"name,omitempty"`
	Email           *string  `json:"email,omitempty"`
	ExternalID      *string  `json:"external_id,omitempty"`
	Phone           *string  `json:"phone,omitempty"`
	CompanyName     *string  `json:"company_name,omitempty"`
	BillingAddress  Address  `json:"billing_address,omitempty"`
	ShippingAddress Address  `json:"shipping_address,omitempty"`
	TaxID           *string  `json:"tax_id,omitempty"`
	Currency        *string  `json:"currency,omitempty"`
	Locale          *string  `json:"locale,omitempty"`
	Status          *string  `json:"status,omitempty"`
	Notes           *string  `json:"notes,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	Metadata        Metadata `json:"metadata,omitempty"`
}

// CustomerListParams are the parameters for listing customers.
type CustomerListParams struct {
	ListParams
}

// Contact represents a contact person for a customer.
type Contact struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customer_id"`
	Name       string    `json:"name"`
	Email      *string   `json:"email,omitempty"`
	Phone      *string   `json:"phone,omitempty"`
	Role       *string   `json:"role,omitempty"`
	IsPrimary  bool      `json:"is_primary"`
	Notes      *string   `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ContactCreateParams are the parameters for adding a contact to a customer.
type ContactCreateParams struct {
	Name      string  `json:"name"`
	Email     *string `json:"email,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	Role      *string `json:"role,omitempty"`
	IsPrimary *bool   `json:"is_primary,omitempty"`
	Notes     *string `json:"notes,omitempty"`
}
