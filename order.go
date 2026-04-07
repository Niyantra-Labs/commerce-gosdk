package commerce

import "time"

// Order represents a purchase order.
type Order struct {
	ID             string     `json:"id"`
	OrgID          string     `json:"org_id"`
	CustomerID     string     `json:"customer_id"`
	ProductID      *string    `json:"product_id,omitempty"`
	PlanID         *string    `json:"plan_id,omitempty"`
	SubscriptionID *string    `json:"subscription_id,omitempty"`
	AddonID        *string    `json:"addon_id,omitempty"`
	CouponID       *string    `json:"coupon_id,omitempty"`
	OrderNumber    string     `json:"order_number"`
	OrderType      string     `json:"order_type"`
	LineItems      []LineItem `json:"line_items,omitempty"`
	SubtotalCents  int64      `json:"subtotal_cents"`
	DiscountCents  int64      `json:"discount_cents"`
	TaxCents       int64      `json:"tax_cents"`
	TotalCents     int64      `json:"total_cents"`
	Currency       string     `json:"currency"`
	TaxDetails     Metadata   `json:"tax_details,omitempty"`
	Gateway        *string    `json:"gateway,omitempty"`
	GatewayOrderID *string    `json:"gateway_order_id,omitempty"`
	Status         string     `json:"status"`
	Fulfilled      bool       `json:"fulfilled"`
	FulfilledAt    *string    `json:"fulfilled_at,omitempty"`
	ResellerID     *string    `json:"reseller_id,omitempty"`
	Notes          *string    `json:"notes,omitempty"`
	Metadata       Metadata   `json:"metadata,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// LineItem represents a line item in an order or invoice.
type LineItem struct {
	Type            string   `json:"type"`
	ReferenceID     string   `json:"reference_id"`
	Description     string   `json:"description"`
	Quantity        int      `json:"quantity"`
	UnitAmountCents int64    `json:"unit_amount_cents"`
	TotalCents      int64    `json:"total_cents"`
	Metadata        Metadata `json:"metadata,omitempty"`
}

// OrderCreateParams are the parameters for creating an order.
type OrderCreateParams struct {
	CustomerID     string     `json:"customer_id"`
	ProductID      *string    `json:"product_id,omitempty"`
	PlanID         *string    `json:"plan_id,omitempty"`
	SubscriptionID *string    `json:"subscription_id,omitempty"`
	AddonID        *string    `json:"addon_id,omitempty"`
	CouponID       *string    `json:"coupon_id,omitempty"`
	OrderType      string     `json:"order_type"`
	LineItems      []LineItem `json:"line_items"`
	Currency       string     `json:"currency"`
	Gateway        *string    `json:"gateway,omitempty"`
	Notes          *string    `json:"notes,omitempty"`
	Metadata       Metadata   `json:"metadata,omitempty"`
}

// OrderUpdateParams are the parameters for updating an order.
type OrderUpdateParams struct {
	Notes    *string  `json:"notes,omitempty"`
	Metadata Metadata `json:"metadata,omitempty"`
}

// OrderListParams are the parameters for listing orders.
type OrderListParams struct {
	ListParams
	CustomerID *string `json:"customer_id,omitempty"`
	ProductID  *string `json:"product_id,omitempty"`
}
