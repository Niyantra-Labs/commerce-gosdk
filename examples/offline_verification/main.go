// Package main demonstrates offline license certificate verification.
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
	client := commerce.NewClient(apiKey,
		commerce.WithBaseURL(os.Getenv("COMMERCE_BASE_URL")),
	)
	ctx := context.Background()

	// ─── Step 1: Fetch Public Key (requires network) ─────────────────
	keyResp, err := client.System.SigningKey(ctx)
	if err != nil {
		log.Fatalf("Fetch signing key: %v", err)
	}
	fmt.Printf("Public key fetched: %s...\n", keyResp.PublicKey[:20])

	// ─── Step 2: Create Offline Verifier ─────────────────────────────
	verifier, err := commerce.NewOfflineVerifier(keyResp.PublicKey)
	if err != nil {
		log.Fatalf("Create verifier: %v", err)
	}

	// ─── Step 3: Verify Certificate (no network needed) ──────────────
	// In production, the certificate string would be stored locally
	// after being issued via the API.
	certificate := os.Getenv("COMMERCE_CERTIFICATE")
	fingerprint := os.Getenv("MACHINE_FINGERPRINT")

	if certificate == "" {
		fmt.Println("No certificate provided (set COMMERCE_CERTIFICATE env var)")
		fmt.Println("To issue a certificate, use:")
		fmt.Println("  cert, _ := client.OfflineCertificates.Issue(ctx, &commerce.OfflineCertificateCreateParams{...})")
		return
	}

	payload, err := verifier.Verify(certificate, fingerprint)
	if err != nil {
		log.Fatalf("Verification failed: %v", err)
	}

	fmt.Printf("Certificate valid!\n")
	fmt.Printf("  License: %s\n", payload.LicenseKey)
	fmt.Printf("  Product: %s\n", payload.ProductID)
	fmt.Printf("  Machine: %s\n", payload.Fingerprint)
	fmt.Printf("  Expires: %s\n", payload.ExpiresAt)
	fmt.Printf("  Grace ends: %s\n", payload.GraceEndAt)

	if verifier.IsInGracePeriod(payload) {
		fmt.Println("  WARNING: Certificate is in grace period, please renew!")
	}
}
