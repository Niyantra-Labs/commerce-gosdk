package commerce

import "time"

// ReferralProgram represents a referral program configuration.
type ReferralProgram struct {
	ID                   string    `json:"id"`
	OrgID                string    `json:"org_id"`
	Name                 string    `json:"name"`
	Description          *string   `json:"description,omitempty"`
	RewardType           string    `json:"reward_type"`
	RewardValue          float64   `json:"reward_value"`
	RewardCurrency       *string   `json:"reward_currency,omitempty"`
	ReferrerRewardType   *string   `json:"referrer_reward_type,omitempty"`
	ReferrerRewardValue  *float64  `json:"referrer_reward_value,omitempty"`
	MaxUsesPerReferrer   *int      `json:"max_uses_per_referrer,omitempty"`
	MaxTotalUses         *int      `json:"max_total_uses,omitempty"`
	TotalUses            int       `json:"total_uses"`
	ApplicableProducts   []string  `json:"applicable_products,omitempty"`
	MinOrderCents        *int64    `json:"min_order_cents,omitempty"`
	RequirePurchase      bool      `json:"require_purchase"`
	CooldownDays         *int      `json:"cooldown_days,omitempty"`
	Rules                Metadata  `json:"rules,omitempty"`
	ValidFrom            *string   `json:"valid_from,omitempty"`
	ValidUntil           *string   `json:"valid_until,omitempty"`
	Status               string    `json:"status"`
	Metadata             Metadata  `json:"metadata,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// ReferralProgramCreateParams are the parameters for creating a referral program.
type ReferralProgramCreateParams struct {
	Name                string   `json:"name"`
	Description         *string  `json:"description,omitempty"`
	RewardType          string   `json:"reward_type"`
	RewardValue         float64  `json:"reward_value"`
	RewardCurrency      *string  `json:"reward_currency,omitempty"`
	ReferrerRewardType  *string  `json:"referrer_reward_type,omitempty"`
	ReferrerRewardValue *float64 `json:"referrer_reward_value,omitempty"`
	MaxUsesPerReferrer  *int     `json:"max_uses_per_referrer,omitempty"`
	MaxTotalUses        *int     `json:"max_total_uses,omitempty"`
	ApplicableProducts  []string `json:"applicable_products,omitempty"`
	MinOrderCents       *int64   `json:"min_order_cents,omitempty"`
	RequirePurchase     *bool    `json:"require_purchase,omitempty"`
	CooldownDays        *int     `json:"cooldown_days,omitempty"`
	Rules               Metadata `json:"rules,omitempty"`
	ValidFrom           *string  `json:"valid_from,omitempty"`
	ValidUntil          *string  `json:"valid_until,omitempty"`
	Metadata            Metadata `json:"metadata,omitempty"`
}

// ReferralProgramUpdateParams are the parameters for updating a referral program.
type ReferralProgramUpdateParams struct {
	Name                *string  `json:"name,omitempty"`
	Description         *string  `json:"description,omitempty"`
	RewardType          *string  `json:"reward_type,omitempty"`
	RewardValue         *float64 `json:"reward_value,omitempty"`
	ReferrerRewardType  *string  `json:"referrer_reward_type,omitempty"`
	ReferrerRewardValue *float64 `json:"referrer_reward_value,omitempty"`
	MaxUsesPerReferrer  *int     `json:"max_uses_per_referrer,omitempty"`
	MaxTotalUses        *int     `json:"max_total_uses,omitempty"`
	Status              *string  `json:"status,omitempty"`
	Metadata            Metadata `json:"metadata,omitempty"`
}

// ReferralProgramListParams are the parameters for listing referral programs.
type ReferralProgramListParams struct {
	ListParams
}

// ReferralCode represents a referral code.
type ReferralCode struct {
	ID           string    `json:"id"`
	ProgramID    string    `json:"program_id"`
	ReferrerID   string    `json:"referrer_id"`
	ReferrerType string    `json:"referrer_type"`
	Code         string    `json:"code"`
	LandingURL   *string   `json:"landing_url,omitempty"`
	UsesCount    int       `json:"uses_count"`
	MaxUses      *int      `json:"max_uses,omitempty"`
	Status       string    `json:"status"`
	ExpiresAt    *string   `json:"expires_at,omitempty"`
	Metadata     Metadata  `json:"metadata,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ReferralCodeCreateParams are the parameters for creating a referral code.
type ReferralCodeCreateParams struct {
	ProgramID    string   `json:"program_id"`
	ReferrerID   string   `json:"referrer_id"`
	ReferrerType string   `json:"referrer_type"`
	Code         *string  `json:"code,omitempty"`
	LandingURL   *string  `json:"landing_url,omitempty"`
	MaxUses      *int     `json:"max_uses,omitempty"`
	ExpiresAt    *string  `json:"expires_at,omitempty"`
	Metadata     Metadata `json:"metadata,omitempty"`
}

// ReferralCodeListParams are the parameters for listing referral codes.
type ReferralCodeListParams struct {
	ListParams
	ProgramID *string `json:"program_id,omitempty"`
}

// ReferralEvent represents a referral event (signup, purchase, etc.).
type ReferralEvent struct {
	ID                    string    `json:"id"`
	CodeID                string    `json:"code_id"`
	ReferredCustomerID    string    `json:"referred_customer_id"`
	AttributedOrderID     *string   `json:"attributed_order_id,omitempty"`
	Status                string    `json:"status"`
	ReferrerRewardIssued  bool      `json:"referrer_reward_issued"`
	ReferredRewardIssued  bool      `json:"referred_reward_issued"`
	RewardAmountCents     *int64    `json:"reward_amount_cents,omitempty"`
	QualifiedAt           *string   `json:"qualified_at,omitempty"`
	RewardedAt            *string   `json:"rewarded_at,omitempty"`
	RejectedAt            *string   `json:"rejected_at,omitempty"`
	RejectionReason       *string   `json:"rejection_reason,omitempty"`
	IPAddress             *string   `json:"ip_address,omitempty"`
	UserAgent             *string   `json:"user_agent,omitempty"`
	Metadata              Metadata  `json:"metadata,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
}

// ReferralEventCreateParams are the parameters for creating a referral event.
type ReferralEventCreateParams struct {
	CodeID             string   `json:"code_id"`
	ReferredCustomerID string   `json:"referred_customer_id"`
	Metadata           Metadata `json:"metadata,omitempty"`
}

// ReferralEventListParams are the parameters for listing referral events.
type ReferralEventListParams struct {
	ListParams
	CodeID *string `json:"code_id,omitempty"`
}
