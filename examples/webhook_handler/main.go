// Package main demonstrates webhook signature verification.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	commerce "github.com/Niyantra-Labs/commerce-gosdk"
)

func main() {
	secret := os.Getenv("COMMERCE_WEBHOOK_SECRET")
	if secret == "" {
		log.Fatal("COMMERCE_WEBHOOK_SECRET required")
	}

	verifier := commerce.NewWebhookVerifier(secret)

	http.HandleFunc("/webhooks/commerce", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		event, err := verifier.VerifyAndParse(r)
		if err != nil {
			log.Printf("Webhook verification failed: %v", err)
			http.Error(w, "Invalid signature", http.StatusUnauthorized)
			return
		}

		log.Printf("Received webhook: type=%s id=%s", event.Type, event.ID)

		switch event.Type {
		case commerce.WebhookEventLicenseIssued:
			data, _ := json.Marshal(event.Data)
			fmt.Printf("License issued: %s\n", string(data))

		case commerce.WebhookEventSubscriptionCanceled:
			data, _ := json.Marshal(event.Data)
			fmt.Printf("Subscription canceled: %s\n", string(data))

		case commerce.WebhookEventPaymentCaptured:
			data, _ := json.Marshal(event.Data)
			fmt.Printf("Payment captured: %s\n", string(data))

		case commerce.WebhookEventUsageReported:
			data, _ := json.Marshal(event.Data)
			fmt.Printf("Usage reported: %s\n", string(data))

		default:
			log.Printf("Unhandled event type: %s", event.Type)
		}

		w.WriteHeader(http.StatusOK)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Webhook server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
