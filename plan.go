package commerce

import "time"

// Plan represents a pricing plan for a product.
type Plan struct {
	ID              string    `json:"id"`
	ProductID       string    `json:"product_id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	PlanType        string    `json:"plan_type"`
	BillingInterval string    `json:"billing_interval"`
	PriceCents      int64     `json:"price_cents"`
	Currency        string    `json:"currency"`
	SetupFeeCents   int64     `json:"setup_fee_cents"`
	SeatBased       bool      `json:"seat_based"`
	SeatPriceCents  int64     `json:"seat_price_cents"`
	MinSeats        *int      `json:"min_seats,omitempty"`
	MaxSeats        *int      `json:"max_seats,omitempty"`
	TrialDays       *int      `json:"trial_days,omitempty"`
	MaxActivations  *int      `json:"max_activations,omitempty"`
	Features        Metadata  `json:"features,omitempty"`
	Limits          Metadata  `json:"limits,omitempty"`
	IsPopular       bool      `json:"is_popular"`
	SortOrder       int       `json:"sort_order"`
	Status          string    `json:"status"`
	Metadata        Metadata  `json:"metadata,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// PlanCreateParams are the parameters for creating a plan.
type PlanCreateParams struct {
	ProductID       string   `json:"product_id"`
	Name            string   `json:"name"`
	Slug            string   `json:"slug"`
	PlanType        string   `json:"plan_type"`
	BillingInterval string   `json:"billing_interval"`
	PriceCents      int64    `json:"price_cents"`
	Currency        string   `json:"currency"`
	SetupFeeCents   *int64   `json:"setup_fee_cents,omitempty"`
	SeatBased       *bool    `json:"seat_based,omitempty"`
	SeatPriceCents  *int64   `json:"seat_price_cents,omitempty"`
	MinSeats        *int     `json:"min_seats,omitempty"`
	MaxSeats        *int     `json:"max_seats,omitempty"`
	TrialDays       *int     `json:"trial_days,omitempty"`
	MaxActivations  *int     `json:"max_activations,omitempty"`
	Features        Metadata `json:"features,omitempty"`
	Limits          Metadata `json:"limits,omitempty"`
	IsPopular       *bool    `json:"is_popular,omitempty"`
	SortOrder       *int     `json:"sort_order,omitempty"`
	Metadata        Metadata `json:"metadata,omitempty"`
}

// PlanUpdateParams are the parameters for updating a plan.
type PlanUpdateParams struct {
	Name            *string  `json:"name,omitempty"`
	Slug            *string  `json:"slug,omitempty"`
	PlanType        *string  `json:"plan_type,omitempty"`
	BillingInterval *string  `json:"billing_interval,omitempty"`
	PriceCents      *int64   `json:"price_cents,omitempty"`
	Currency        *string  `json:"currency,omitempty"`
	SetupFeeCents   *int64   `json:"setup_fee_cents,omitempty"`
	SeatBased       *bool    `json:"seat_based,omitempty"`
	SeatPriceCents  *int64   `json:"seat_price_cents,omitempty"`
	MinSeats        *int     `json:"min_seats,omitempty"`
	MaxSeats        *int     `json:"max_seats,omitempty"`
	TrialDays       *int     `json:"trial_days,omitempty"`
	MaxActivations  *int     `json:"max_activations,omitempty"`
	Features        Metadata `json:"features,omitempty"`
	Limits          Metadata `json:"limits,omitempty"`
	IsPopular       *bool    `json:"is_popular,omitempty"`
	SortOrder       *int     `json:"sort_order,omitempty"`
	Status          *string  `json:"status,omitempty"`
	Metadata        Metadata `json:"metadata,omitempty"`
}

// PlanListParams are the parameters for listing plans.
type PlanListParams struct {
	ListParams
	ProductID *string `json:"product_id,omitempty"`
}

// PlanCompareParams are the parameters for comparing plans.
type PlanCompareParams struct {
	PlanIDs []string `json:"plan_ids"`
}
