// Package main demonstrates automatic pagination using the Iterator.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	commerce "github.com/Niyantra-Labs/commerce-gosdk"
)

func main() {
	client := commerce.NewClient(os.Getenv("COMMERCE_API_KEY"),
		commerce.WithBaseURL(os.Getenv("COMMERCE_BASE_URL")),
		commerce.WithOrgID(os.Getenv("COMMERCE_ORG_ID")),
	)
	ctx := context.Background()

	// ─── Iterate Over All Customers ──────────────────────────────────
	fmt.Println("All customers:")
	iter := commerce.NewIterator(25, func(ctx context.Context, offset, limit int) ([]commerce.Customer, int, error) {
		resp, err := client.Customers.List(ctx, &commerce.CustomerListParams{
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

	for iter.Next(ctx) {
		c := iter.Current()
		fmt.Printf("  - %s (%s) [%s]\n", c.Name, c.Email, c.Status)
	}
	if err := iter.Err(); err != nil {
		log.Fatalf("Iterate customers: %v", err)
	}
	fmt.Printf("Total: %d customers\n\n", iter.Total())

	// ─── Collect All Licenses Into a Slice ───────────────────────────
	productID := os.Getenv("COMMERCE_PRODUCT_ID")
	if productID == "" {
		fmt.Println("Set COMMERCE_PRODUCT_ID to collect licenses")
		return
	}

	licenseIter := commerce.NewIterator(50, func(ctx context.Context, offset, limit int) ([]commerce.License, int, error) {
		resp, err := client.Licenses.List(ctx, &commerce.LicenseListParams{
			ListParams: commerce.ListParams{
				Offset: commerce.Int(offset),
				Limit:  commerce.Int(limit),
			},
			ProductID: commerce.String(productID),
		})
		if err != nil {
			return nil, 0, err
		}
		return resp.Data, resp.Total, nil
	})

	allLicenses, err := licenseIter.Collect(ctx)
	if err != nil {
		log.Fatalf("Collect licenses: %v", err)
	}
	fmt.Printf("Collected %d licenses for product %s\n", len(allLicenses), productID)
}
