# Niyantra Commerce Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/Niyantra-Labs/commerce-gosdk.svg)](https://pkg.go.dev/github.com/Niyantra-Labs/commerce-gosdk)
[![Go Report Card](https://goreportcard.com/badge/github.com/Niyantra-Labs/commerce-gosdk)](https://goreportcard.com/report/github.com/Niyantra-Labs/commerce-gosdk)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

The official Go client SDK for [Niyantra Commerce](https://github.com/Niyantra-Labs/commerce) — a self-hostable licensing, billing, and distribution platform for software vendors.

## Features

- Full coverage of all Commerce REST API endpoints (v1)
- Strongly typed request/response models with Go generics
- Automatic retry with exponential backoff for transient errors (429, 5xx)
- Client-side rate limiting
- HMAC-SHA256 signed usage report ingestion
- Webhook signature verification
- Offline license certificate verification (Ed25519)
- Automatic pagination iterator
- Context-aware with cancellation support
- Zero dependencies beyond Go stdlib + `golang.org/x/time`

## Installation

```bash
go get github.com/Niyantra-Labs/commerce-gosdk
```

**Requires Go 1.22+**

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    commerce "github.com/Niyantra-Labs/commerce-gosdk"
)

func main() {
    client := commerce.NewClient("sk_live_your_secret_key",
        commerce.WithBaseURL("https://commerce.example.com"),
        commerce.WithOrgID("org_abc123"),
    )
    ctx := context.Background()

    // Issue a license
    license, err := client.Licenses.Create(ctx, &commerce.LicenseCreateParams{
        ProductID:      "prod_abc",
        CustomerID:     "cust_xyz",
        LicenseType:    "perpetual",
        MaxActivations: commerce.Int(5),
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("License key:", license.LicenseKey)

    // Validate a license
    result, err := client.Licenses.Validate(ctx, &commerce.LicenseValidateParams{
        LicenseKey: license.LicenseKey,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Valid: %v, Activations remaining: %d\n",
        result.Valid, result.ActivationsRemaining)
}
```

## Authentication

The SDK supports three authentication methods:

### API Key (recommended)

```go
client := commerce.NewClient("sk_live_your_secret_key")
```

### JWT Bearer Token

```go
client := commerce.NewClient("",
    commerce.WithBearerToken("eyJhbG..."),
)
```

### Organization Scoping

Many endpoints are scoped to an organization. Set the org ID globally or per-request:

```go
// Global (applies to all requests)
client := commerce.NewClient(apiKey, commerce.WithOrgID("org_abc123"))

// Change at runtime
client.SetOrgID("org_xyz789")
```

## Client Configuration

```go
client := commerce.NewClient(apiKey,
    commerce.WithBaseURL("https://commerce.example.com"),  // API base URL
    commerce.WithHTTPClient(customHTTPClient),              // Custom http.Client
    commerce.WithOrgID("org_abc123"),                       // Organization scope
    commerce.WithRateLimit(10),                             // 10 requests/second
    commerce.WithUserAgent("my-app/1.0"),                   // Custom User-Agent
    commerce.WithDebug(true),                               // Debug logging
)
```

## API Services

All API endpoints are accessed through namespaced service objects on the client:

| Service | Description |
|---------|-------------|
| `client.Organizations` | Tenant management |
| `client.Products` | Product catalog |
| `client.Plans` | Pricing plans |
| `client.Customers` | Customer records |
| `client.Contacts` | Customer contacts |
| `client.Licenses` | License issuance, validation, lifecycle |
| `client.Activations` | Machine activation/deactivation |
| `client.Machines` | Machine registration |
| `client.Subscriptions` | Subscription lifecycle (create, renew, pause, cancel, change plan) |
| `client.Entitlements` | Feature entitlement rules |
| `client.Addons` | Add-on catalog |
| `client.UsageMeters` | Usage meter definitions |
| `client.Usage` | Usage adjustments and credits |
| `client.Orders` | Order management |
| `client.Payments` | Payment transactions |
| `client.Invoices` | Invoice management |
| `client.WebhookEndpoints` | Webhook endpoint registration |
| `client.WebhookEvents` | Webhook event delivery |
| `client.Applications` | Application management |
| `client.APIKeys` | API key lifecycle |
| `client.OfflineCertificates` | Offline certificate issuance |
| `client.ReferralPrograms` | Referral program management |
| `client.ReferralCodes` | Referral code management |
| `client.ReferralEvents` | Referral event tracking |
| `client.CommissionPlans` | Affiliate commission plans |
| `client.Affiliates` | Affiliate management |
| `client.AffiliateLinks` | Affiliate link tracking |
| `client.AffiliateEvents` | Affiliate event tracking |
| `client.CommissionPayouts` | Commission payout management |
| `client.AuditLogs` | Audit trail |
| `client.System` | Health check, signing key export |

## Core Workflows

### License Lifecycle

```go
// Issue
license, _ := client.Licenses.Create(ctx, &commerce.LicenseCreateParams{...})

// Validate
result, _ := client.Licenses.Validate(ctx, &commerce.LicenseValidateParams{
    LicenseKey: "XXXX-XXXX-XXXX-XXXX",
})

// Activate on machine
activation, _ := client.Activations.Activate(ctx, &commerce.ActivateParams{
    LicenseKey:  "XXXX-XXXX-XXXX-XXXX",
    Fingerprint: "sha256:machine-fp",
    OS:          commerce.String("linux"),
    Arch:        commerce.String("amd64"),
})

// Suspend / Revoke / Reactivate
client.Licenses.Suspend(ctx, license.ID, &commerce.LicenseSuspendParams{Reason: "..."})
client.Licenses.Reactivate(ctx, license.ID)
client.Licenses.Revoke(ctx, license.ID, &commerce.LicenseRevokeParams{Reason: "..."})

// Bulk issue (up to 100)
bulk, _ := client.Licenses.BulkCreate(ctx, &commerce.LicenseBulkCreateParams{
    LicenseCreateParams: commerce.LicenseCreateParams{...},
    Count: 50,
})

// Get resolved features
features, _ := client.Licenses.Features(ctx, license.ID)
```

### Subscription Lifecycle

```go
// Create
result, _ := client.Subscriptions.Create(ctx, &commerce.SubscriptionCreateParams{
    CustomerID: "cust_xyz",
    ProductID:  "prod_abc",
    PlanID:     "plan_123",
    Quantity:   commerce.Int(5),
})

// Change plan with proration
changeResult, _ := client.Subscriptions.ChangePlan(ctx, subID, &commerce.SubscriptionChangePlanParams{
    PlanID:            "plan_456",
    ProrationBehavior: commerce.String("create_prorations"),
})

// Update seats
seatResult, _ := client.Subscriptions.UpdateSeats(ctx, subID, &commerce.SubscriptionSeatParams{
    Quantity: 10,
})

// Pause / Resume / Cancel
client.Subscriptions.Pause(ctx, subID, &commerce.SubscriptionPauseParams{...})
client.Subscriptions.Resume(ctx, subID, &commerce.SubscriptionResumeParams{})
client.Subscriptions.Cancel(ctx, subID, &commerce.SubscriptionCancelParams{
    AtPeriodEnd: true,
    Reason:      commerce.String("Switching providers"),
})
```

### Usage Reporting (HMAC-Signed)

Usage reports require HMAC-SHA256 signature verification. The `UsageReporter` handles this transparently:

```go
reporter := commerce.NewUsageReporter(client, "sk_live_your_secret_key")

err := reporter.Report(ctx, &commerce.UsageReportBatch{
    Reports: []commerce.UsageReport{
        {
            LicenseKey:     "XXXX-XXXX-XXXX-XXXX",
            FeatureKey:     "api_calls",
            Quantity:       1500,
            PeriodStart:    time.Now().Truncate(24 * time.Hour),
            PeriodEnd:      time.Now(),
            IdempotencyKey: "unique-key-123",
        },
    },
})
```

### Webhook Verification

Verify incoming webhook signatures in your HTTP handler:

```go
verifier := commerce.NewWebhookVerifier("whsec_your_secret")

func handler(w http.ResponseWriter, r *http.Request) {
    event, err := verifier.VerifyAndParse(r)
    if err != nil {
        http.Error(w, "Invalid signature", http.StatusUnauthorized)
        return
    }

    switch event.Type {
    case commerce.WebhookEventLicenseIssued:
        // Handle license issued
    case commerce.WebhookEventPaymentCaptured:
        // Handle payment captured
    }

    w.WriteHeader(http.StatusOK)
}
```

### Offline License Verification (Ed25519)

Verify licenses without network access using offline certificates:

```go
// Fetch public key once (requires network)
keyResp, _ := client.System.SigningKey(ctx)

// Create verifier (cache the public key)
verifier, _ := commerce.NewOfflineVerifier(keyResp.PublicKey)

// Verify offline (no network needed)
payload, err := verifier.Verify(certificateString, "machine-fingerprint")
if err != nil {
    log.Fatal("Verification failed:", err)
}

if verifier.IsInGracePeriod(payload) {
    log.Warn("Certificate approaching expiry, please renew")
}
```

## Pagination

### Manual Pagination

```go
resp, _ := client.Licenses.List(ctx, &commerce.LicenseListParams{
    ListParams: commerce.ListParams{
        Limit:  commerce.Int(25),
        Offset: commerce.Int(0),
        Search: commerce.String("acme"),
        Status: commerce.String("active"),
    },
    ProductID: commerce.String("prod_abc"),
})

fmt.Printf("Page: %d items, Total: %d\n", len(resp.Data), resp.Total)
```

### Automatic Iterator

```go
iter := commerce.NewIterator(25, func(ctx context.Context, offset, limit int) ([]commerce.License, int, error) {
    resp, err := client.Licenses.List(ctx, &commerce.LicenseListParams{
        ListParams: commerce.ListParams{
            Offset: commerce.Int(offset),
            Limit:  commerce.Int(limit),
        },
    })
    if err != nil {
        return nil, 0, err
    }
    return resp.Data, resp.Total, nil
})

// Iterate one by one
for iter.Next(ctx) {
    license := iter.Current()
    fmt.Println(license.LicenseKey)
}
if err := iter.Err(); err != nil {
    log.Fatal(err)
}

// Or collect all at once
allLicenses, err := iter.Collect(ctx)
```

## Error Handling

All API errors are returned as `*commerce.APIError`:

```go
license, err := client.Licenses.Get(ctx, "invalid-id")
if err != nil {
    var apiErr *commerce.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API Error: code=%s message=%s status=%d\n",
            apiErr.Code, apiErr.Message, apiErr.StatusCode)

        switch apiErr.StatusCode {
        case 404:
            // Not found
        case 429:
            // Rate limited (SDK auto-retries these)
        }
    }
}
```

## Pointer Helpers

Optional fields use pointers. The SDK provides helpers to create them concisely:

```go
commerce.String("value")     // *string
commerce.Int(42)             // *int
commerce.Int64(100)          // *int64
commerce.Bool(true)          // *bool
commerce.Float64(9.99)       // *float64
commerce.Time(time.Now())    // *time.Time
```

## Examples

See the [examples/](examples/) directory for complete working examples:

| Example | Description |
|---------|-------------|
| [quickstart](examples/quickstart/) | Basic license management |
| [usage_reporting](examples/usage_reporting/) | HMAC-signed usage ingestion |
| [webhook_handler](examples/webhook_handler/) | Webhook signature verification |
| [offline_verification](examples/offline_verification/) | Offline certificate verification |
| [pagination](examples/pagination/) | Automatic pagination iterator |
| [subscription_lifecycle](examples/subscription_lifecycle/) | Full subscription lifecycle |

## Development

```bash
# Run tests
make test

# Run tests with verbose output
make test-verbose

# Run linter
make lint

# Format code
make fmt

# Run all checks
make check

# Tidy dependencies
make tidy
```

## License

MIT License - see [LICENSE](LICENSE) for details.
