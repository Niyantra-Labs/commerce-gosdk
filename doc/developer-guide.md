# Niyantra Commerce Go SDK - Developer Guide

This guide covers advanced usage patterns, architecture, and best practices for integrating the Commerce Go SDK into your applications.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Authentication Deep Dive](#authentication-deep-dive)
- [License Management](#license-management)
- [Activation & Machine Binding](#activation--machine-binding)
- [Subscription Management](#subscription-management)
- [Feature Entitlements](#feature-entitlements)
- [Usage Metering](#usage-metering)
- [Billing & Payments](#billing--payments)
- [Webhook Integration](#webhook-integration)
- [Offline Verification](#offline-verification)
- [Referral & Affiliate Programs](#referral--affiliate-programs)
- [Error Handling Patterns](#error-handling-patterns)
- [Production Best Practices](#production-best-practices)

---

## Architecture Overview

The SDK is structured as a single Go package (`commerce`) with the following key components:

```
commerce-gosdk/
├── commerce.go              # Package doc, version, constants
├── client.go                # HTTP client, retry logic, auth
├── types.go                 # Shared types (ListParams, errors, helpers)
├── iterator.go              # Generic pagination iterator
├── usage_reporter.go        # HMAC-signed usage ingestion
├── webhook_verify.go        # Webhook signature verification
├── offline_verify.go        # Ed25519 offline certificate verification
│
├── organization.go          # Organization model + params
├── product.go               # Product model + params
├── plan.go                  # Plan model + params
├── customer.go              # Customer + Contact models
├── license.go               # License model + validation response
├── activation.go            # Activation model + params
├── machine.go               # Machine model + params
├── subscription.go          # Subscription model + mutation result
├── entitlement.go           # Entitlement model + override params
├── addon.go                 # Add-on + LicenseAddon models
├── usage.go                 # Usage meter, report, summary models
├── order.go                 # Order + LineItem models
├── payment.go               # Payment model + params
├── invoice.go               # Invoice model
├── webhook.go               # Webhook endpoint + event models
├── application.go           # Application + APIKey models
├── offline_certificate.go   # Offline certificate model
├── referral.go              # Referral program, code, event models
├── affiliate.go             # Affiliate, link, event, payout models
├── audit.go                 # Audit log + signing key models
│
├── service_*.go             # Service implementations (one per domain)
└── examples/                # Working examples
```

### Design Principles

1. **Single package** - No sub-packages; import once, use everything
2. **Generics for type safety** - `ListResponse[T]`, `DataResponse[T]`, `Iterator[T]`
3. **Pointer semantics for optionals** - Use `commerce.String()`, `commerce.Int()` helpers
4. **Context everywhere** - All methods accept `context.Context` for cancellation/deadlines
5. **Minimal dependencies** - Only `golang.org/x/time` for rate limiting

---

## Authentication Deep Dive

### API Key Authentication

API keys come in pairs: a public key (`pk_live_*`) and a secret key (`sk_live_*`). The SDK uses the secret key for `X-API-Key` header authentication.

```go
// Production
client := commerce.NewClient("sk_live_abc123")

// Sandbox/testing
client := commerce.NewClient("sk_test_abc123")
```

### JWT/JWKS Authentication

If your Commerce instance uses JWT-based auth (e.g., behind an identity provider):

```go
client := commerce.NewClient("",
    commerce.WithBearerToken(jwtToken),
)

// Refresh token when it expires
client = commerce.NewClient("",
    commerce.WithBearerToken(newToken),
)
```

### Multi-Tenant Organization Scoping

The Commerce platform is multi-tenant. Set the org ID to scope requests:

```go
// Option 1: Set at client creation
client := commerce.NewClient(apiKey, commerce.WithOrgID("org_abc"))

// Option 2: Change at runtime (thread-safe)
client.SetOrgID("org_xyz")
```

---

## License Management

### License Types

| Type | Description |
|------|-------------|
| `perpetual` | Never expires; optionally falls back to a specific version |
| `subscription` | Expires at a set date, renewed via subscriptions |
| `trial` | Time-limited trial license |
| `node-locked` | Bound to specific machine(s) |

### Issuing Licenses

```go
license, err := client.Licenses.Create(ctx, &commerce.LicenseCreateParams{
    ProductID:      "prod_abc",
    CustomerID:     "cust_xyz",
    LicenseType:    "subscription",
    MaxActivations: commerce.Int(3),
    ExpiresAt:      commerce.Time(time.Now().AddDate(1, 0, 0)), // 1 year
    SeatLimit:      commerce.Int(10),
})
```

### Bulk Issuance

Issue up to 100 licenses in a single call:

```go
bulk, err := client.Licenses.BulkCreate(ctx, &commerce.LicenseBulkCreateParams{
    LicenseCreateParams: commerce.LicenseCreateParams{
        ProductID:   "prod_abc",
        CustomerID:  "cust_xyz",
        LicenseType: "perpetual",
    },
    Count: 50,
})
// bulk.Data contains 50 licenses
// bulk.Count == 50
```

### Validation (from your licensed software)

```go
result, err := client.Licenses.Validate(ctx, &commerce.LicenseValidateParams{
    LicenseKey:     "XXXX-XXXX-XXXX-XXXX",
    ProductVersion: commerce.String("2.5.0"), // for version-constrained entitlements
})

if result.Valid {
    // Check specific features
    if feature, ok := result.Features["advanced_analytics"]; ok && feature.Enabled {
        enableAdvancedAnalytics()
    }

    // Check maintenance window
    if result.MaintenanceActive {
        allowUpdates()
    }

    // Warn if expiring soon
    if result.DaysUntilExpiry != nil && *result.DaysUntilExpiry < 30 {
        showRenewalReminder(*result.DaysUntilExpiry)
    }
}
```

### License State Transitions

```
active -> suspended (via Suspend)
suspended -> active (via Reactivate)
active -> revoked (via Revoke, terminal)
active -> expired (automatic, based on ExpiresAt)
```

---

## Activation & Machine Binding

### Machine Fingerprinting

Generate a unique, stable fingerprint for each machine. Common approaches:

```go
// Example: hash of hardware identifiers
fingerprint := sha256Hash(
    machineID + cpuSerial + diskSerial + macAddress,
)

activation, err := client.Activations.Activate(ctx, &commerce.ActivateParams{
    LicenseKey:  "XXXX-XXXX-XXXX-XXXX",
    Fingerprint: fingerprint,
    Hostname:    commerce.String(hostname),
    OS:          commerce.String(runtime.GOOS),
    Arch:        commerce.String(runtime.GOARCH),
    Cores:       commerce.Int(runtime.NumCPU()),
})
```

### Deactivation

```go
// By license key + fingerprint (from the licensed software)
err := client.Activations.DeactivateByKey(ctx, &commerce.DeactivateByKeyParams{
    LicenseKey:  "XXXX-XXXX-XXXX-XXXX",
    Fingerprint: fingerprint,
    Reason:      "User uninstalled",
})

// By activation ID (from admin/backend)
err := client.Activations.Deactivate(ctx, activationID)
```

### Machine Decommission

Decommission a machine to deactivate all its activations and revoke certificates:

```go
err := client.Machines.Decommission(ctx, machineID)
```

---

## Subscription Management

### Creating with Trial

```go
result, err := client.Subscriptions.Create(ctx, &commerce.SubscriptionCreateParams{
    CustomerID: "cust_xyz",
    ProductID:  "prod_abc",
    PlanID:     "plan_pro",
    TrialDays:  commerce.Int(14),
    Quantity:   commerce.Int(5),
})
```

### Plan Changes with Proration

```go
result, err := client.Subscriptions.ChangePlan(ctx, subID, &commerce.SubscriptionChangePlanParams{
    PlanID:            "plan_enterprise",
    Quantity:          commerce.Int(20),
    ProrationBehavior: commerce.String("create_prorations"),
})

if result.Proration != nil {
    fmt.Printf("Proration: %d %s (%s)\n",
        result.Proration.AmountCents,
        result.Proration.Currency,
        result.Proration.Description,
    )
}
```

### Graceful Cancellation

```go
// Cancel at end of billing period (recommended)
result, _ := client.Subscriptions.Cancel(ctx, subID, &commerce.SubscriptionCancelParams{
    AtPeriodEnd: true,
    Reason:      commerce.String("Customer churned"),
})

// Immediate cancellation
result, _ := client.Subscriptions.Cancel(ctx, subID, &commerce.SubscriptionCancelParams{
    AtPeriodEnd: false,
})
```

---

## Feature Entitlements

Entitlements are resolved in layers: **plan defaults -> add-on rules -> license overrides**.

### Creating Entitlement Rules

```go
// Plan-level entitlement
ent, _ := client.Entitlements.Create(ctx, &commerce.EntitlementCreateParams{
    ProductID:  "prod_abc",
    PlanID:     commerce.String("plan_pro"),
    FeatureKey: "max_users",
    Enabled:    commerce.Bool(true),
    Value:      100,
    UsageCap:   commerce.Int64(100),
})

// Version-constrained entitlement
ent, _ := client.Entitlements.Create(ctx, &commerce.EntitlementCreateParams{
    ProductID:         "prod_abc",
    PlanID:            commerce.String("plan_pro"),
    FeatureKey:        "ai_assistant",
    Enabled:           commerce.Bool(true),
    VersionConstraint: commerce.String(">=2.0.0"),
})
```

### License-Specific Overrides

```go
// Grant a customer extra features beyond their plan
err := client.Licenses.UpsertEntitlementOverride(ctx, licenseID, &commerce.EntitlementOverrideParams{
    FeatureKey: "max_users",
    Value:      500, // Override plan's 100 limit
    Reason:     commerce.String("Enterprise customer agreement"),
})
```

---

## Usage Metering

### Setting Up Meters

```go
meter, _ := client.UsageMeters.Create(ctx, &commerce.UsageMeterCreateParams{
    ProductID:    "prod_abc",
    FeatureKey:   "api_calls",
    Name:         "API Calls",
    MeterType:    "counter",
    UnitName:     "calls",
    ResetPeriod:  "monthly",
    SoftLimit:    commerce.Int64(9000),
    HardLimit:    commerce.Int64(10000),
    OverageAllowed: commerce.Bool(true),
    OverageRateCents: commerce.Int64(1), // $0.01 per extra call
    BillingModel: "overage",
})
```

### Reporting Usage (HMAC-Signed)

```go
reporter := commerce.NewUsageReporter(client, "sk_live_secret")

// The reporter handles HMAC signature computation automatically
err := reporter.Report(ctx, &commerce.UsageReportBatch{
    Reports: []commerce.UsageReport{
        {
            LicenseKey:     licenseKey,
            FeatureKey:     "api_calls",
            Quantity:       1500,
            PeriodStart:    periodStart,
            PeriodEnd:      periodEnd,
            IdempotencyKey: "unique-key", // Prevents double-counting
        },
    },
})
```

### Checking Usage

```go
usage, _ := client.Licenses.GetUsage(ctx, licenseID)
for _, summary := range usage.Data {
    fmt.Printf("%s: %d/%d used (overage: %d)\n",
        summary.Meter.Name,
        summary.EffectiveTotal,
        *summary.RemainingBalance + summary.EffectiveTotal,
        summary.OverageQuantity,
    )
}
```

### Manual Adjustments & Credits

```go
// Adjust (positive or negative)
adj, _ := client.Usage.CreateAdjustment(ctx, &commerce.UsageAdjustmentParams{
    LicenseID:     licenseID,
    MeterID:       meterID,
    PeriodStart:   time.Now().Truncate(24 * time.Hour),
    QuantityDelta: -500, // Credit back 500 units
    Reason:        "Service outage compensation",
})

// Grant prepaid credits
credit, _ := client.Usage.GrantCredits(ctx, &commerce.UsageCreditParams{
    LicenseID: licenseID,
    MeterID:   meterID,
    Quantity:  10000,
    ExpiresAt: commerce.Time(time.Now().AddDate(0, 3, 0)), // 3 months
})
```

---

## Billing & Payments

### Creating Orders

```go
order, _ := client.Orders.Create(ctx, &commerce.OrderCreateParams{
    CustomerID: "cust_xyz",
    ProductID:  commerce.String("prod_abc"),
    PlanID:     commerce.String("plan_pro"),
    OrderType:  "subscription",
    LineItems: []commerce.LineItem{
        {
            Type:            "plan",
            ReferenceID:     "plan_pro",
            Description:     "Pro Plan - Annual",
            Quantity:        1,
            UnitAmountCents: 99900,
            TotalCents:      99900,
        },
    },
    Currency: "USD",
    Gateway:  commerce.String("stripe"),
})
```

### Processing Payments

```go
// Trigger payment
order, _ := client.Orders.Pay(ctx, orderID)

// Refund (partial or full)
payment, _ := client.Payments.Refund(ctx, paymentID, &commerce.PaymentRefundParams{
    AmountCents: commerce.Int64(5000), // $50 partial refund
    Reason:      commerce.String("Customer dissatisfied"),
})
```

---

## Webhook Integration

### Setting Up Endpoints

```go
result, _ := client.WebhookEndpoints.Create(ctx, &commerce.WebhookEndpointCreateParams{
    URL: "https://api.example.com/webhooks/commerce",
    Events: []string{
        commerce.WebhookEventLicenseIssued,
        commerce.WebhookEventSubscriptionCanceled,
        commerce.WebhookEventPaymentCaptured,
    },
})

// IMPORTANT: Store the secret securely - it's only returned once
webhookSecret := result.Secret
```

### Handling Webhooks

```go
verifier := commerce.NewWebhookVerifier(webhookSecret)

http.HandleFunc("/webhooks/commerce", func(w http.ResponseWriter, r *http.Request) {
    event, err := verifier.VerifyAndParse(r)
    if err != nil {
        http.Error(w, "Invalid", http.StatusUnauthorized)
        return
    }

    // Type-switch on event data
    switch event.Type {
    case commerce.WebhookEventLicenseIssued:
        // event.Data contains the license object
        data, _ := json.Marshal(event.Data)
        var license commerce.License
        json.Unmarshal(data, &license)
        // Process...

    case commerce.WebhookEventPaymentCaptured:
        // Handle payment
    }

    w.WriteHeader(http.StatusOK)
})
```

---

## Offline Verification

For air-gapped or intermittent connectivity environments:

```go
// 1. Fetch and cache the public key (requires network, do once)
keyResp, _ := client.System.SigningKey(ctx)
// Store keyResp.PublicKey persistently

// 2. Issue an offline certificate for a license+machine
cert, _ := client.OfflineCertificates.Issue(ctx, &commerce.OfflineCertificateCreateParams{
    LicenseID:           licenseID,
    MachineID:           machineID,
    PolicyDurationHours: commerce.Int(720), // 30 days
    GraceHours:          commerce.Int(48),  // 48-hour grace
})
// Store cert.Certificate on the target machine

// 3. Verify offline (no network)
verifier, _ := commerce.NewOfflineVerifier(publicKey)
payload, err := verifier.Verify(cert.Certificate, machineFingerprint)

switch {
case err == commerce.ErrOfflineInvalidSignature:
    // Tampered certificate
case err == commerce.ErrOfflineCertificateExpired:
    // Certificate expired, needs renewal
case err == commerce.ErrOfflineMachineNotMatch:
    // Wrong machine
case err == commerce.ErrOfflineLicenseRevoked:
    // License was revoked
case err == nil:
    // Valid! Check grace period
    if verifier.IsInGracePeriod(payload) {
        showWarning("Certificate expiring, connect to renew")
    }
}
```

---

## Referral & Affiliate Programs

### Referrals

```go
// Create program
program, _ := client.ReferralPrograms.Create(ctx, &commerce.ReferralProgramCreateParams{
    Name:       "Refer a Friend",
    RewardType: "discount_pct",
    RewardValue: 20,
    ReferrerRewardType:  commerce.String("credit"),
    ReferrerRewardValue: commerce.Float64(50),
    RequirePurchase:     commerce.Bool(true),
})

// Generate referral code
code, _ := client.ReferralCodes.Create(ctx, &commerce.ReferralCodeCreateParams{
    ProgramID:    program.ID,
    ReferrerID:   customerID,
    ReferrerType: "customer",
})

// Track and reward
event, _ := client.ReferralEvents.Create(ctx, &commerce.ReferralEventCreateParams{
    CodeID:             code.ID,
    ReferredCustomerID: newCustomerID,
})
client.ReferralEvents.Qualify(ctx, event.ID)
client.ReferralEvents.Reward(ctx, event.ID)
```

### Affiliates

```go
// Create commission plan
plan, _ := client.CommissionPlans.Create(ctx, &commerce.CommissionPlanCreateParams{
    Name:            "Standard",
    CommissionType:  "percentage",
    CommissionValue: 15,
    Recurring:       commerce.Bool(true),
    RecurringMonths: commerce.Int(12),
})

// Onboard affiliate
affiliate, _ := client.Affiliates.Create(ctx, &commerce.AffiliateCreateParams{
    Name:             "Jane Doe",
    Email:            "jane@example.com",
    CommissionPlanID: plan.ID,
})
client.Affiliates.Approve(ctx, affiliate.ID)

// Create tracking link
link, _ := client.AffiliateLinks.Create(ctx, &commerce.AffiliateLinkCreateParams{
    AffiliateID:    affiliate.ID,
    ProductID:      "prod_abc",
    Slug:           "jane-pro",
    DestinationURL: "https://example.com/pricing",
    Campaign:       commerce.String("q1-2026"),
})
```

---

## Error Handling Patterns

### Typed Error Checking

```go
_, err := client.Licenses.Get(ctx, "nonexistent")
if err != nil {
    var apiErr *commerce.APIError
    if errors.As(err, &apiErr) {
        switch apiErr.Code {
        case "not_found":
            // Handle 404
        case "unauthorized":
            // Handle 401 - check API key
        case "forbidden":
            // Handle 403 - check permissions/scopes
        case "rate_limited":
            // Handle 429 - SDK auto-retries, but if still failing...
        case "conflict":
            // Handle 409 - resource already exists
        default:
            log.Printf("API error: %s (HTTP %d)", apiErr.Message, apiErr.StatusCode)
        }
    } else {
        // Network error, timeout, etc.
        log.Printf("Request failed: %v", err)
    }
}
```

### Context Timeouts

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

license, err := client.Licenses.Validate(ctx, params)
if errors.Is(err, context.DeadlineExceeded) {
    // Request timed out
}
```

---

## Production Best Practices

### 1. Client Reuse

Create one client and share it across your application:

```go
var commerceClient *commerce.Client

func init() {
    commerceClient = commerce.NewClient(
        os.Getenv("COMMERCE_API_KEY"),
        commerce.WithBaseURL(os.Getenv("COMMERCE_BASE_URL")),
        commerce.WithOrgID(os.Getenv("COMMERCE_ORG_ID")),
        commerce.WithRateLimit(50), // stay under server limits
    )
}
```

### 2. Custom HTTP Client

Configure timeouts, TLS, and connection pooling:

```go
httpClient := &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
        TLSHandshakeTimeout: 10 * time.Second,
    },
}

client := commerce.NewClient(apiKey,
    commerce.WithHTTPClient(httpClient),
)
```

### 3. Rate Limiting

The SDK auto-retries 429 responses, but add client-side limiting to avoid hitting server limits:

```go
client := commerce.NewClient(apiKey,
    commerce.WithRateLimit(50), // 50 req/s client-side limit
)
```

### 4. Caching Validation Responses

The server caches validation for 60s. For higher throughput, add your own cache:

```go
// Cache validation results for 30s (shorter than server's 60s)
var validationCache sync.Map

func validateLicense(ctx context.Context, key string) (*commerce.LicenseValidationResponse, error) {
    if cached, ok := validationCache.Load(key); ok {
        entry := cached.(*cacheEntry)
        if time.Since(entry.at) < 30*time.Second {
            return entry.result, nil
        }
    }

    result, err := client.Licenses.Validate(ctx, &commerce.LicenseValidateParams{
        LicenseKey: key,
    })
    if err != nil {
        return nil, err
    }

    validationCache.Store(key, &cacheEntry{result: result, at: time.Now()})
    return result, nil
}
```

### 5. Idempotency

For usage reports, always use idempotency keys:

```go
reporter.ReportSingle(ctx, &commerce.UsageReport{
    LicenseKey:     key,
    FeatureKey:     "api_calls",
    Quantity:       count,
    PeriodStart:    periodStart,
    PeriodEnd:      periodEnd,
    IdempotencyKey: fmt.Sprintf("%s:%s:%s", key, "api_calls", periodStart.Format(time.DateOnly)),
})
```
