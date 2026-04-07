// Package main demonstrates basic SDK usage for license management.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	commerce "github.com/Niyantra-Labs/commerce-gosdk"
)

func main() {
	apiKey := os.Getenv("COMMERCE_API_KEY")
	if apiKey == "" {
		log.Fatal("COMMERCE_API_KEY environment variable required")
	}

	baseURL := os.Getenv("COMMERCE_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:9094"
	}

	// Initialize client
	client := commerce.NewClient(apiKey,
		commerce.WithBaseURL(baseURL),
		commerce.WithOrgID(os.Getenv("COMMERCE_ORG_ID")),
	)
	ctx := context.Background()

	// ─── Create a Customer ───────────────────────────────────────────
	customer, err := client.Customers.Create(ctx, &commerce.CustomerCreateParams{
		Name:     "Acme Corp",
		Email:    "billing@acme.com",
		Currency: "USD",
	})
	if err != nil {
		log.Fatalf("Create customer: %v", err)
	}
	fmt.Printf("Created customer: %s (%s)\n", customer.Name, customer.ID)

	// ─── Issue a License ─────────────────────────────────────────────
	productID := os.Getenv("COMMERCE_PRODUCT_ID")
	license, err := client.Licenses.Create(ctx, &commerce.LicenseCreateParams{
		ProductID:      productID,
		CustomerID:     customer.ID,
		LicenseType:    "perpetual",
		MaxActivations: commerce.Int(5),
		Perpetual:      commerce.Bool(true),
	})
	if err != nil {
		log.Fatalf("Create license: %v", err)
	}
	fmt.Printf("Issued license: %s (key: %s)\n", license.ID, license.LicenseKey)

	// ─── Validate the License ────────────────────────────────────────
	result, err := client.Licenses.Validate(ctx, &commerce.LicenseValidateParams{
		LicenseKey: license.LicenseKey,
	})
	if err != nil {
		log.Fatalf("Validate license: %v", err)
	}
	fmt.Printf("License valid: %v, activations remaining: %d\n",
		result.Valid, result.ActivationsRemaining)

	// ─── Activate on a Machine ───────────────────────────────────────
	activation, err := client.Activations.Activate(ctx, &commerce.ActivateParams{
		LicenseKey:  license.LicenseKey,
		Fingerprint: "sha256:machine-fingerprint-001",
		Hostname:    commerce.String("dev-laptop"),
		OS:          commerce.String("darwin"),
		Arch:        commerce.String("arm64"),
	})
	if err != nil {
		log.Fatalf("Activate: %v", err)
	}
	fmt.Printf("Activated: machine=%s, status=%s\n",
		activation.Machine.Fingerprint, activation.Activation.Status)

	// ─── List Licenses with Pagination ──────────────────────────────
	licenses, err := client.Licenses.List(ctx, &commerce.LicenseListParams{
		ListParams: commerce.ListParams{
			Limit: commerce.Int(10),
		},
		ProductID: commerce.String(productID),
	})
	if err != nil {
		log.Fatalf("List licenses: %v", err)
	}
	fmt.Printf("Found %d licenses (total: %d)\n", len(licenses.Data), licenses.Total)

	fmt.Println("\nQuickstart complete!")
}
