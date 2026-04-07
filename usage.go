package commerce

import "time"

// UsageMeter defines a metered feature for consumption tracking.
type UsageMeter struct {
	ID               string    `json:"id"`
	ProductID        string    `json:"product_id"`
	FeatureKey       string    `json:"feature_key"`
	Name             string    `json:"name"`
	Description      *string   `json:"description,omitempty"`
	MeterType        string    `json:"meter_type"`
	UnitName         string    `json:"unit_name"`
	ResetPeriod      string    `json:"reset_period"`
	SoftLimit        *int64    `json:"soft_limit,omitempty"`
	HardLimit        *int64    `json:"hard_limit,omitempty"`
	OverageAllowed   bool      `json:"overage_allowed"`
	OverageRateCents int64     `json:"overage_rate_cents"`
	OverageCurrency  string    `json:"overage_currency"`
	BillingModel     string    `json:"billing_model"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// UsageMeterCreateParams are the parameters for creating a usage meter.
type UsageMeterCreateParams struct {
	ProductID        string `json:"product_id"`
	FeatureKey       string `json:"feature_key"`
	Name             string `json:"name"`
	Description      *string `json:"description,omitempty"`
	MeterType        string `json:"meter_type"`
	UnitName         string `json:"unit_name"`
	ResetPeriod      string `json:"reset_period"`
	SoftLimit        *int64 `json:"soft_limit,omitempty"`
	HardLimit        *int64 `json:"hard_limit,omitempty"`
	OverageAllowed   *bool  `json:"overage_allowed,omitempty"`
	OverageRateCents *int64 `json:"overage_rate_cents,omitempty"`
	OverageCurrency  *string `json:"overage_currency,omitempty"`
	BillingModel     string `json:"billing_model"`
}

// UsageMeterUpdateParams are the parameters for updating a usage meter.
type UsageMeterUpdateParams struct {
	Name             *string `json:"name,omitempty"`
	Description      *string `json:"description,omitempty"`
	SoftLimit        *int64  `json:"soft_limit,omitempty"`
	HardLimit        *int64  `json:"hard_limit,omitempty"`
	OverageAllowed   *bool   `json:"overage_allowed,omitempty"`
	OverageRateCents *int64  `json:"overage_rate_cents,omitempty"`
	OverageCurrency  *string `json:"overage_currency,omitempty"`
	BillingModel     *string `json:"billing_model,omitempty"`
	Status           *string `json:"status,omitempty"`
}

// UsageMeterListParams are the parameters for listing usage meters.
type UsageMeterListParams struct {
	ListParams
	ProductID    *string `json:"product_id,omitempty"`
	BillingModel *string `json:"billing_model,omitempty"`
	ResetPeriod  *string `json:"reset_period,omitempty"`
}

// UsageReport represents a single consumption report for batch ingestion.
type UsageReport struct {
	LicenseKey     string    `json:"license_key"`
	FeatureKey     string    `json:"feature_key"`
	Quantity       int64     `json:"quantity"`
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	IdempotencyKey string    `json:"idempotency_key"`
	ClientVersion  *string   `json:"client_version,omitempty"`
}

// UsageReportBatch is a batch of usage reports for ingestion.
type UsageReportBatch struct {
	Reports []UsageReport `json:"reports"`
}

// UsageSummary shows aggregated usage for a license and meter.
type UsageSummary struct {
	LicenseID       string      `json:"license_id"`
	LicenseKey      string      `json:"license_key"`
	ProductID       string      `json:"product_id"`
	Meter           *UsageMeter `json:"meter"`
	PeriodStart     time.Time   `json:"period_start"`
	PeriodEnd       time.Time   `json:"period_end"`
	AggregateTotal  int64       `json:"aggregate_total"`
	AdjustmentTotal int64       `json:"adjustment_total"`
	EffectiveTotal  int64       `json:"effective_total"`
	RemainingBalance *int64     `json:"remaining_balance,omitempty"`
	SoftLimitState  string      `json:"soft_limit_state"`
	HardLimitState  string      `json:"hard_limit_state"`
	OverageQuantity int64       `json:"overage_quantity"`
	LatestReportAt  *string     `json:"latest_report_at,omitempty"`
}

// UsageAdjustmentParams are the parameters for creating a manual usage adjustment.
type UsageAdjustmentParams struct {
	LicenseID     string    `json:"license_id"`
	MeterID       string    `json:"meter_id"`
	PeriodStart   time.Time `json:"period_start"`
	QuantityDelta int64     `json:"quantity_delta"`
	Reason        string    `json:"reason"`
}

// UsageAdjustment represents a manual usage adjustment.
type UsageAdjustment struct {
	ID            string    `json:"id"`
	LicenseID     string    `json:"license_id"`
	MeterID       string    `json:"meter_id"`
	PeriodStart   time.Time `json:"period_start"`
	PeriodEnd     time.Time `json:"period_end"`
	QuantityDelta int64     `json:"quantity_delta"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}

// UsageCreditParams are the parameters for granting prepaid usage credits.
type UsageCreditParams struct {
	LicenseID string     `json:"license_id"`
	MeterID   string     `json:"meter_id"`
	Quantity  int64      `json:"quantity"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// UsageCredit represents a prepaid usage credit entry.
type UsageCredit struct {
	ID        string     `json:"id"`
	LicenseID string     `json:"license_id"`
	MeterID   string     `json:"meter_id"`
	EntryType string     `json:"entry_type"`
	Quantity  int64      `json:"quantity"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
