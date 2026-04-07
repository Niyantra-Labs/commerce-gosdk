package commerce

import "time"

// Payment represents a payment transaction.
type Payment struct {
	ID                  string    `json:"id"`
	OrderID             string    `json:"order_id"`
	SubscriptionID      *string   `json:"subscription_id,omitempty"`
	Gateway             string    `json:"gateway"`
	GatewayPaymentID    *string   `json:"gateway_payment_id,omitempty"`
	Method              *string   `json:"method,omitempty"`
	AmountCents         int64     `json:"amount_cents"`
	Currency            string    `json:"currency"`
	Status              string    `json:"status"`
	AuthorizedAt        *string   `json:"authorized_at,omitempty"`
	CapturedAt          *string   `json:"captured_at,omitempty"`
	PaidAt              *string   `json:"paid_at,omitempty"`
	FailedAt            *string   `json:"failed_at,omitempty"`
	FailureReason       *string   `json:"failure_reason,omitempty"`
	FailureCode         *string   `json:"failure_code,omitempty"`
	RefundedAmountCents int64     `json:"refunded_amount_cents"`
	RefundedAt          *string   `json:"refunded_at,omitempty"`
	Disputed            bool      `json:"disputed"`
	DisputedAt          *string   `json:"disputed_at,omitempty"`
	DisputeReason       *string   `json:"dispute_reason,omitempty"`
	ReceiptURL          *string   `json:"receipt_url,omitempty"`
	AttemptCount        int       `json:"attempt_count"`
	NextRetryAt         *string   `json:"next_retry_at,omitempty"`
	Metadata            Metadata  `json:"metadata,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// PaymentListParams are the parameters for listing payments.
type PaymentListParams struct {
	ListParams
	OrderID *string `json:"order_id,omitempty"`
}

// PaymentRefundParams are the parameters for refunding a payment.
type PaymentRefundParams struct {
	AmountCents *int64  `json:"amount_cents,omitempty"`
	Reason      *string `json:"reason,omitempty"`
}

// PaymentReconcileParams are the parameters for manual reconciliation.
type PaymentReconcileParams struct {
	Status           string   `json:"status"`
	GatewayPaymentID *string  `json:"gateway_payment_id,omitempty"`
	Metadata         Metadata `json:"metadata,omitempty"`
}
