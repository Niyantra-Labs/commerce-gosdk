package commerce

import "time"

// Invoice represents a billing invoice.
type Invoice struct {
	ID              string     `json:"id"`
	OrgID           string     `json:"org_id"`
	CustomerID      string     `json:"customer_id"`
	OrderID         *string    `json:"order_id,omitempty"`
	SubscriptionID  *string    `json:"subscription_id,omitempty"`
	InvoiceNumber   string     `json:"invoice_number"`
	LineItems       []LineItem `json:"line_items,omitempty"`
	SubtotalCents   int64      `json:"subtotal_cents"`
	DiscountCents   int64      `json:"discount_cents"`
	TaxCents        int64      `json:"tax_cents"`
	TotalCents      int64      `json:"total_cents"`
	AmountDueCents  int64      `json:"amount_due_cents"`
	AmountPaidCents int64      `json:"amount_paid_cents"`
	Currency        string     `json:"currency"`
	TaxDetails      Metadata   `json:"tax_details,omitempty"`
	Status          string     `json:"status"`
	DueDate         *string    `json:"due_date,omitempty"`
	IssuedAt        *string    `json:"issued_at,omitempty"`
	PaidAt          *string    `json:"paid_at,omitempty"`
	VoidedAt        *string    `json:"voided_at,omitempty"`
	PDFUrl          *string    `json:"pdf_url,omitempty"`
	PDFGeneratedAt  *string    `json:"pdf_generated_at,omitempty"`
	BillingDetails  Metadata   `json:"billing_details,omitempty"`
	Notes           *string    `json:"notes,omitempty"`
	Footer          *string    `json:"footer,omitempty"`
	Metadata        Metadata   `json:"metadata,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// InvoiceListParams are the parameters for listing invoices.
type InvoiceListParams struct {
	ListParams
	CustomerID     *string `json:"customer_id,omitempty"`
	SubscriptionID *string `json:"subscription_id,omitempty"`
}
