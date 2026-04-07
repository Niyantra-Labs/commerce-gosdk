package commerce

import "time"

// CommissionPlan defines commission rates and rules for affiliates.
type CommissionPlan struct {
	ID                 string    `json:"id"`
	OrgID              string    `json:"org_id"`
	Name               string    `json:"name"`
	Description        *string   `json:"description,omitempty"`
	CommissionType     string    `json:"commission_type"`
	CommissionValue    float64   `json:"commission_value"`
	CommissionCurrency *string   `json:"commission_currency,omitempty"`
	Tiers              Metadata  `json:"tiers,omitempty"`
	Recurring          bool      `json:"recurring"`
	RecurringMonths    *int      `json:"recurring_months,omitempty"`
	RecurringCapCents  *int64    `json:"recurring_cap_cents,omitempty"`
	ApplicableProducts []string  `json:"applicable_products,omitempty"`
	Status             string    `json:"status"`
	Metadata           Metadata  `json:"metadata,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// CommissionPlanCreateParams are the parameters for creating a commission plan.
type CommissionPlanCreateParams struct {
	Name               string   `json:"name"`
	Description        *string  `json:"description,omitempty"`
	CommissionType     string   `json:"commission_type"`
	CommissionValue    float64  `json:"commission_value"`
	CommissionCurrency *string  `json:"commission_currency,omitempty"`
	Tiers              Metadata `json:"tiers,omitempty"`
	Recurring          *bool    `json:"recurring,omitempty"`
	RecurringMonths    *int     `json:"recurring_months,omitempty"`
	RecurringCapCents  *int64   `json:"recurring_cap_cents,omitempty"`
	ApplicableProducts []string `json:"applicable_products,omitempty"`
	Metadata           Metadata `json:"metadata,omitempty"`
}

// CommissionPlanUpdateParams are the parameters for updating a commission plan.
type CommissionPlanUpdateParams struct {
	Name               *string  `json:"name,omitempty"`
	Description        *string  `json:"description,omitempty"`
	CommissionType     *string  `json:"commission_type,omitempty"`
	CommissionValue    *float64 `json:"commission_value,omitempty"`
	Tiers              Metadata `json:"tiers,omitempty"`
	Recurring          *bool    `json:"recurring,omitempty"`
	RecurringMonths    *int     `json:"recurring_months,omitempty"`
	RecurringCapCents  *int64   `json:"recurring_cap_cents,omitempty"`
	Status             *string  `json:"status,omitempty"`
	Metadata           Metadata `json:"metadata,omitempty"`
}

// CommissionPlanListParams are the parameters for listing commission plans.
type CommissionPlanListParams struct {
	ListParams
}

// Affiliate represents an affiliate partner.
type Affiliate struct {
	ID                 string    `json:"id"`
	OrgID              string    `json:"org_id"`
	Name               string    `json:"name"`
	Email              string    `json:"email"`
	Phone              *string   `json:"phone,omitempty"`
	CompanyName        *string   `json:"company_name,omitempty"`
	Website            *string   `json:"website,omitempty"`
	AccountID          *string   `json:"account_id,omitempty"`
	CommissionPlanID   string    `json:"commission_plan_id"`
	Status             string    `json:"status"`
	ApprovedAt         *string   `json:"approved_at,omitempty"`
	ApprovedBy         *string   `json:"approved_by,omitempty"`
	RejectedAt         *string   `json:"rejected_at,omitempty"`
	RejectionReason    *string   `json:"rejection_reason,omitempty"`
	PayoutThreshold    *int64    `json:"payout_threshold,omitempty"`
	PayoutCurrency     *string   `json:"payout_currency,omitempty"`
	PayoutMethod       *string   `json:"payout_method,omitempty"`
	PayoutDetails      Metadata  `json:"payout_details,omitempty"`
	PromotionalAssets  Metadata  `json:"promotional_assets,omitempty"`
	Clicks             int64     `json:"clicks"`
	UniqueClicks       int64     `json:"unique_clicks"`
	Signups            int64     `json:"signups"`
	Purchases          int64     `json:"purchases"`
	EarningsCents      int64     `json:"earnings_cents"`
	PaidCents          int64     `json:"paid_cents"`
	RestrictedProducts []string  `json:"restricted_products,omitempty"`
	RestrictedGeos     []string  `json:"restricted_geos,omitempty"`
	Notes              *string   `json:"notes,omitempty"`
	Metadata           Metadata  `json:"metadata,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// AffiliateCreateParams are the parameters for creating an affiliate.
type AffiliateCreateParams struct {
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Phone            *string  `json:"phone,omitempty"`
	CompanyName      *string  `json:"company_name,omitempty"`
	Website          *string  `json:"website,omitempty"`
	CommissionPlanID string   `json:"commission_plan_id"`
	PayoutThreshold  *int64   `json:"payout_threshold,omitempty"`
	PayoutCurrency   *string  `json:"payout_currency,omitempty"`
	PayoutMethod     *string  `json:"payout_method,omitempty"`
	PayoutDetails    Metadata `json:"payout_details,omitempty"`
	Notes            *string  `json:"notes,omitempty"`
	Metadata         Metadata `json:"metadata,omitempty"`
}

// AffiliateUpdateParams are the parameters for updating an affiliate.
type AffiliateUpdateParams struct {
	Name             *string  `json:"name,omitempty"`
	Email            *string  `json:"email,omitempty"`
	Phone            *string  `json:"phone,omitempty"`
	CompanyName      *string  `json:"company_name,omitempty"`
	Website          *string  `json:"website,omitempty"`
	CommissionPlanID *string  `json:"commission_plan_id,omitempty"`
	PayoutThreshold  *int64   `json:"payout_threshold,omitempty"`
	PayoutCurrency   *string  `json:"payout_currency,omitempty"`
	PayoutMethod     *string  `json:"payout_method,omitempty"`
	PayoutDetails    Metadata `json:"payout_details,omitempty"`
	Notes            *string  `json:"notes,omitempty"`
	Metadata         Metadata `json:"metadata,omitempty"`
}

// AffiliateListParams are the parameters for listing affiliates.
type AffiliateListParams struct {
	ListParams
}

// AffiliateLink represents a tracking link for an affiliate.
type AffiliateLink struct {
	ID               string    `json:"id"`
	AffiliateID      string    `json:"affiliate_id"`
	ProductID        string    `json:"product_id"`
	Slug             string    `json:"slug"`
	DestinationURL   string    `json:"destination_url"`
	Campaign         *string   `json:"campaign,omitempty"`
	Source           *string   `json:"source,omitempty"`
	Medium           *string   `json:"medium,omitempty"`
	ClickCount       int64     `json:"click_count"`
	UniqueClickCount int64     `json:"unique_click_count"`
	SignupCount      int64     `json:"signup_count"`
	PurchaseCount    int64     `json:"purchase_count"`
	Status           string    `json:"status"`
	Metadata         Metadata  `json:"metadata,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// AffiliateLinkCreateParams are the parameters for creating an affiliate link.
type AffiliateLinkCreateParams struct {
	AffiliateID    string   `json:"affiliate_id"`
	ProductID      string   `json:"product_id"`
	Slug           string   `json:"slug"`
	DestinationURL string   `json:"destination_url"`
	Campaign       *string  `json:"campaign,omitempty"`
	Source         *string  `json:"source,omitempty"`
	Medium         *string  `json:"medium,omitempty"`
	Metadata       Metadata `json:"metadata,omitempty"`
}

// AffiliateLinkUpdateParams are the parameters for updating an affiliate link.
type AffiliateLinkUpdateParams struct {
	DestinationURL *string  `json:"destination_url,omitempty"`
	Campaign       *string  `json:"campaign,omitempty"`
	Source         *string  `json:"source,omitempty"`
	Medium         *string  `json:"medium,omitempty"`
	Metadata       Metadata `json:"metadata,omitempty"`
}

// AffiliateLinkListParams are the parameters for listing affiliate links.
type AffiliateLinkListParams struct {
	ListParams
	AffiliateID *string `json:"affiliate_id,omitempty"`
}

// AffiliateEvent represents an affiliate tracking event.
type AffiliateEvent struct {
	ID               string    `json:"id"`
	AffiliateID      string    `json:"affiliate_id"`
	LinkID           string    `json:"link_id"`
	CustomerID       *string   `json:"customer_id,omitempty"`
	OrderID          *string   `json:"order_id,omitempty"`
	EventType        string    `json:"event_type"`
	IPAddress        *string   `json:"ip_address,omitempty"`
	UserAgent        *string   `json:"user_agent,omitempty"`
	ReferrerURL      *string   `json:"referrer_url,omitempty"`
	CountryCode      *string   `json:"country_code,omitempty"`
	SessionID        *string   `json:"session_id,omitempty"`
	OrderAmountCents *int64    `json:"order_amount_cents,omitempty"`
	CommissionCents  *int64    `json:"commission_cents,omitempty"`
	IsSuspicious     bool      `json:"is_suspicious"`
	FraudFlags       []string  `json:"fraud_flags,omitempty"`
	Reviewed         bool      `json:"reviewed"`
	ReviewedBy       *string   `json:"reviewed_by,omitempty"`
	Metadata         Metadata  `json:"metadata,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// AffiliateEventCreateParams are the parameters for recording an affiliate event.
type AffiliateEventCreateParams struct {
	AffiliateID string   `json:"affiliate_id"`
	LinkID      string   `json:"link_id"`
	EventType   string   `json:"event_type"`
	CustomerID  *string  `json:"customer_id,omitempty"`
	OrderID     *string  `json:"order_id,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// AffiliateEventListParams are the parameters for listing affiliate events.
type AffiliateEventListParams struct {
	ListParams
	AffiliateID *string `json:"affiliate_id,omitempty"`
	LinkID      *string `json:"link_id,omitempty"`
	EventType   *string `json:"event_type,omitempty"`
}

// CommissionPayout represents a commission payout to an affiliate.
type CommissionPayout struct {
	ID               string    `json:"id"`
	OrgID            string    `json:"org_id"`
	PayeeType        string    `json:"payee_type"`
	PayeeID          string    `json:"payee_id"`
	PeriodStart      time.Time `json:"period_start"`
	PeriodEnd        time.Time `json:"period_end"`
	AmountCents      int64     `json:"amount_cents"`
	Currency         string    `json:"currency"`
	LineItems        Metadata  `json:"line_items,omitempty"`
	TotalOrders      int       `json:"total_orders"`
	TotalRevenueCents int64    `json:"total_revenue_cents"`
	Status           string    `json:"status"`
	ApprovedAt       *string   `json:"approved_at,omitempty"`
	ApprovedBy       *string   `json:"approved_by,omitempty"`
	PaidAt           *string   `json:"paid_at,omitempty"`
	PaymentMethod    *string   `json:"payment_method,omitempty"`
	PaymentReference *string   `json:"payment_reference,omitempty"`
	PaymentDetails   Metadata  `json:"payment_details,omitempty"`
	FailedAt         *string   `json:"failed_at,omitempty"`
	FailureReason    *string   `json:"failure_reason,omitempty"`
	ReversedAt       *string   `json:"reversed_at,omitempty"`
	ReversalReason   *string   `json:"reversal_reason,omitempty"`
	Notes            *string   `json:"notes,omitempty"`
	Metadata         Metadata  `json:"metadata,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CommissionPayoutCreateParams are the parameters for creating a commission payout.
type CommissionPayoutCreateParams struct {
	PayeeType   string    `json:"payee_type"`
	PayeeID     string    `json:"payee_id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	Currency    string    `json:"currency"`
	Notes       *string   `json:"notes,omitempty"`
	Metadata    Metadata  `json:"metadata,omitempty"`
}

// CommissionPayoutListParams are the parameters for listing commission payouts.
type CommissionPayoutListParams struct {
	ListParams
	PayeeType *string `json:"payee_type,omitempty"`
	PayeeID   *string `json:"payee_id,omitempty"`
}
