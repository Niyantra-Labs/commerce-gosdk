// Package main demonstrates the full subscription lifecycle.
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

	customerID := os.Getenv("COMMERCE_CUSTOMER_ID")
	productID := os.Getenv("COMMERCE_PRODUCT_ID")
	planID := os.Getenv("COMMERCE_PLAN_ID")

	if customerID == "" || productID == "" || planID == "" {
		log.Fatal("Set COMMERCE_CUSTOMER_ID, COMMERCE_PRODUCT_ID, COMMERCE_PLAN_ID")
	}

	// ─── Create Subscription ─────────────────────────────────────────
	result, err := client.Subscriptions.Create(ctx, &commerce.SubscriptionCreateParams{
		CustomerID: customerID,
		ProductID:  productID,
		PlanID:     planID,
		Quantity:   commerce.Int(5), // 5 seats
	})
	if err != nil {
		log.Fatalf("Create subscription: %v", err)
	}
	sub := result.Subscription
	fmt.Printf("Created subscription: %s (status: %s)\n", sub.ID, sub.Status)

	// ─── Update Seats ────────────────────────────────────────────────
	seatResult, err := client.Subscriptions.UpdateSeats(ctx, sub.ID, &commerce.SubscriptionSeatParams{
		Quantity: 10,
	})
	if err != nil {
		log.Fatalf("Update seats: %v", err)
	}
	fmt.Printf("Updated to %d seats\n", seatResult.Subscription.Quantity)
	if seatResult.Proration != nil {
		fmt.Printf("  Proration: %d cents (%s)\n",
			seatResult.Proration.AmountCents, seatResult.Proration.Description)
	}

	// ─── Pause Subscription ──────────────────────────────────────────
	pauseResult, err := client.Subscriptions.Pause(ctx, sub.ID, &commerce.SubscriptionPauseParams{
		Reason: commerce.String("Customer requested temporary pause"),
	})
	if err != nil {
		log.Fatalf("Pause: %v", err)
	}
	fmt.Printf("Paused: status=%s\n", pauseResult.Subscription.Status)

	// ─── Resume Subscription ─────────────────────────────────────────
	resumeResult, err := client.Subscriptions.Resume(ctx, sub.ID, &commerce.SubscriptionResumeParams{})
	if err != nil {
		log.Fatalf("Resume: %v", err)
	}
	fmt.Printf("Resumed: status=%s\n", resumeResult.Subscription.Status)

	// ─── Cancel at Period End ────────────────────────────────────────
	cancelResult, err := client.Subscriptions.Cancel(ctx, sub.ID, &commerce.SubscriptionCancelParams{
		AtPeriodEnd: true,
		Reason:      commerce.String("Switching to competitor"),
	})
	if err != nil {
		log.Fatalf("Cancel: %v", err)
	}
	fmt.Printf("Canceled: cancel_at_period_end=%v\n", cancelResult.Subscription.CancelAtPeriodEnd)
}
