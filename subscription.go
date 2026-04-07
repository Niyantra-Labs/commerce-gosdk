package commerce

import "time"

// Subscription represents a recurring billing subscription.
type Subscription struct {
	ID                    string    `json:"id"`
	CustomerID            string    `json:"customer_id"`
	ProductID             string    `json:"product_id"`
	PlanID                string    `json:"plan_id"`
	LicenseID             *string   `json:"license_id,omitempty"`
	Status                string    `json:"status"`
	Gateway               *string   `json:"gateway,omitempty"`
	GatewaySubscriptionID *string   `json:"gateway_subscription_id,omitempty"`
	GatewayCustomerID     *string   `json:"gateway_customer_id,omitempty"`
	CurrentPeriodStart    *string   `json:"current_period_start,omitempty"`
	CurrentPeriodEnd      *string   `json:"current_period_end,omitempty"`
	TrialStart            *string   `json:"trial_start,omitempty"`
	TrialEnd              *string   `json:"trial_end,omitempty"`
	Quantity              int       `json:"quantity"`
	CancelAtPeriodEnd     bool      `json:"cancel_at_period_end"`
	CanceledAt            *string   `json:"canceled_at,omitempty"`
	CancelReason          *string   `json:"cancel_reason,omitempty"`
	GracePeriodEnd        *string   `json:"grace_period_end,omitempty"`
	PausedAt              *string   `json:"paused_at,omitempty"`
	ResumedAt             *string   `json:"resumed_at,omitempty"`
	ProrationBehavior     string    `json:"proration_behavior"`
	BillingAnchor         *string   `json:"billing_anchor,omitempty"`
	NextInvoiceAt         *string   `json:"next_invoice_at,omitempty"`
	Metadata              Metadata  `json:"metadata,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// SubscriptionDetail includes the subscription with related entity names.
type SubscriptionDetail struct {
	Subscription
	CustomerName string   `json:"customer_name"`
	ProductName  string   `json:"product_name"`
	PlanName     string   `json:"plan_name"`
	PlanSlug     string   `json:"plan_slug"`
	LicenseKeys  []string `json:"license_keys,omitempty"`
}

// SubscriptionCreateParams are the parameters for creating a subscription.
type SubscriptionCreateParams struct {
	CustomerID        string     `json:"customer_id"`
	ProductID         string     `json:"product_id"`
	PlanID            string     `json:"plan_id"`
	Gateway           *string    `json:"gateway,omitempty"`
	GatewayCustomerID *string    `json:"gateway_customer_id,omitempty"`
	Quantity          *int       `json:"quantity,omitempty"`
	TrialDays         *int       `json:"trial_days,omitempty"`
	ProrationBehavior *string    `json:"proration_behavior,omitempty"`
	BillingAnchor     *time.Time `json:"billing_anchor,omitempty"`
	Metadata          Metadata   `json:"metadata,omitempty"`
}

// SubscriptionUpdateParams are the parameters for updating a subscription.
type SubscriptionUpdateParams struct {
	Gateway               *string  `json:"gateway,omitempty"`
	GatewaySubscriptionID *string  `json:"gateway_subscription_id,omitempty"`
	GatewayCustomerID     *string  `json:"gateway_customer_id,omitempty"`
	Metadata              Metadata `json:"metadata,omitempty"`
}

// SubscriptionListParams are the parameters for listing subscriptions.
type SubscriptionListParams struct {
	ListParams
	CustomerID *string `json:"customer_id,omitempty"`
	ProductID  *string `json:"product_id,omitempty"`
	PlanID     *string `json:"plan_id,omitempty"`
}

// SubscriptionRenewParams are the parameters for renewing a subscription.
type SubscriptionRenewParams struct {
	Periods     int        `json:"periods"`
	EffectiveAt *time.Time `json:"effective_at,omitempty"`
}

// SubscriptionPauseParams are the parameters for pausing a subscription.
type SubscriptionPauseParams struct {
	Reason *string `json:"reason,omitempty"`
}

// SubscriptionResumeParams are the parameters for resuming a subscription.
type SubscriptionResumeParams struct {
	EffectiveAt *time.Time `json:"effective_at,omitempty"`
}

// SubscriptionCancelParams are the parameters for canceling a subscription.
type SubscriptionCancelParams struct {
	AtPeriodEnd bool    `json:"at_period_end"`
	Reason      *string `json:"reason,omitempty"`
}

// SubscriptionChangePlanParams are the parameters for changing a subscription plan.
type SubscriptionChangePlanParams struct {
	PlanID            string   `json:"plan_id"`
	Quantity          *int     `json:"quantity,omitempty"`
	ProrationBehavior *string  `json:"proration_behavior,omitempty"`
	BundleProductIDs  []string `json:"bundle_product_ids,omitempty"`
}

// SubscriptionSeatParams are the parameters for updating seat quantity.
type SubscriptionSeatParams struct {
	Quantity          int     `json:"quantity"`
	ProrationBehavior *string `json:"proration_behavior,omitempty"`
}

// SubscriptionMutationResult is the response from subscription mutation operations.
type SubscriptionMutationResult struct {
	Subscription *Subscription     `json:"subscription"`
	Proration    *ProrationPreview `json:"proration,omitempty"`
	LicenseIDs   []string          `json:"license_ids,omitempty"`
}

// ProrationPreview shows the proration details for a plan change.
type ProrationPreview struct {
	AmountCents       int64   `json:"amount_cents"`
	Currency          string  `json:"currency"`
	RemainingFraction float64 `json:"remaining_fraction"`
	Description       string  `json:"description"`
}
