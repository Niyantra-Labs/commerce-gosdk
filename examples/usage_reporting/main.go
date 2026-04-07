// Package main demonstrates HMAC-signed usage reporting.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	commerce "github.com/Niyantra-Labs/commerce-gosdk"
)

func main() {
	apiKey := os.Getenv("COMMERCE_API_KEY")
	secretKey := os.Getenv("COMMERCE_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		log.Fatal("COMMERCE_API_KEY and COMMERCE_SECRET_KEY required")
	}

	client := commerce.NewClient(apiKey,
		commerce.WithBaseURL(os.Getenv("COMMERCE_BASE_URL")),
	)

	// Create a usage reporter with HMAC signing
	reporter := commerce.NewUsageReporter(client, secretKey)

	ctx := context.Background()
	now := time.Now()

	// ─── Report a Batch of Usage ─────────────────────────────────────
	err := reporter.Report(ctx, &commerce.UsageReportBatch{
		Reports: []commerce.UsageReport{
			{
				LicenseKey:     "XXXX-XXXX-XXXX-XXXX",
				FeatureKey:     "api_calls",
				Quantity:       1500,
				PeriodStart:    now.Truncate(24 * time.Hour),
				PeriodEnd:      now,
				IdempotencyKey: fmt.Sprintf("api-calls-%s", now.Format("2006-01-02")),
			},
			{
				LicenseKey:     "XXXX-XXXX-XXXX-XXXX",
				FeatureKey:     "storage_gb",
				Quantity:       42,
				PeriodStart:    now.Truncate(24 * time.Hour),
				PeriodEnd:      now,
				IdempotencyKey: fmt.Sprintf("storage-%s", now.Format("2006-01-02")),
			},
		},
	})
	if err != nil {
		log.Fatalf("Report usage: %v", err)
	}
	fmt.Println("Usage reported successfully")

	// ─── Report a Single Metric ──────────────────────────────────────
	err = reporter.ReportSingle(ctx, &commerce.UsageReport{
		LicenseKey:     "XXXX-XXXX-XXXX-XXXX",
		FeatureKey:     "compute_minutes",
		Quantity:       120,
		PeriodStart:    now.Add(-1 * time.Hour),
		PeriodEnd:      now,
		IdempotencyKey: fmt.Sprintf("compute-%d", now.Unix()),
	})
	if err != nil {
		log.Fatalf("Report single: %v", err)
	}
	fmt.Println("Single usage reported successfully")
}
