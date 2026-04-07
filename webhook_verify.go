package commerce

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Default tolerance for webhook timestamp validation.
const DefaultWebhookTolerance = 5 * time.Minute

var (
	// ErrWebhookMissingSignature is returned when the signature header is missing.
	ErrWebhookMissingSignature = errors.New("webhook: missing X-Webhook-Signature header")

	// ErrWebhookMissingTimestamp is returned when the timestamp header is missing.
	ErrWebhookMissingTimestamp = errors.New("webhook: missing X-Webhook-Timestamp header")

	// ErrWebhookInvalidSignature is returned when the signature does not match.
	ErrWebhookInvalidSignature = errors.New("webhook: invalid signature")

	// ErrWebhookTimestampExpired is returned when the timestamp is too old.
	ErrWebhookTimestampExpired = errors.New("webhook: timestamp outside tolerance")
)

// WebhookVerifier verifies incoming webhook signatures from the Commerce platform.
//
// Usage:
//
//	verifier := commerce.NewWebhookVerifier("whsec_your_webhook_secret")
//
//	func handler(w http.ResponseWriter, r *http.Request) {
//	    event, err := verifier.VerifyAndParse(r)
//	    if err != nil {
//	        http.Error(w, "Invalid signature", http.StatusUnauthorized)
//	        return
//	    }
//
//	    switch event.Type {
//	    case commerce.WebhookEventLicenseIssued:
//	        // handle license.issued
//	    }
//
//	    w.WriteHeader(http.StatusOK)
//	}
type WebhookVerifier struct {
	secret    string
	tolerance time.Duration
}

// NewWebhookVerifier creates a verifier with the given webhook signing secret.
func NewWebhookVerifier(secret string) *WebhookVerifier {
	return &WebhookVerifier{
		secret:    secret,
		tolerance: DefaultWebhookTolerance,
	}
}

// WithTolerance sets the maximum allowed age of webhook timestamps.
func (v *WebhookVerifier) WithTolerance(d time.Duration) *WebhookVerifier {
	v.tolerance = d
	return v
}

// VerifyAndParse reads the request body, verifies the HMAC signature,
// and parses the webhook event envelope.
func (v *WebhookVerifier) VerifyAndParse(r *http.Request) (*WebhookEventEnvelope, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("webhook: read body: %w", err)
	}

	if err := v.Verify(r.Header, body); err != nil {
		return nil, err
	}

	var envelope WebhookEventEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("webhook: parse body: %w", err)
	}

	return &envelope, nil
}

// Verify checks the HMAC-SHA256 signature and timestamp of a webhook payload.
func (v *WebhookVerifier) Verify(header http.Header, body []byte) error {
	sigHeader := header.Get("X-Webhook-Signature")
	if sigHeader == "" {
		return ErrWebhookMissingSignature
	}

	tsHeader := header.Get("X-Webhook-Timestamp")
	if tsHeader == "" {
		return ErrWebhookMissingTimestamp
	}

	// Validate timestamp
	ts, err := strconv.ParseInt(tsHeader, 10, 64)
	if err != nil {
		return ErrWebhookTimestampExpired
	}

	eventTime := time.Unix(ts, 0)
	diff := time.Since(eventTime)
	if math.Abs(diff.Seconds()) > v.tolerance.Seconds() {
		return ErrWebhookTimestampExpired
	}

	// Extract signature value (format: "sha256=<hex>")
	sig := sigHeader
	if strings.HasPrefix(sig, "sha256=") {
		sig = strings.TrimPrefix(sig, "sha256=")
	}

	// Compute expected HMAC
	mac := hmac.New(sha256.New, []byte(v.secret))
	mac.Write([]byte(tsHeader))
	mac.Write([]byte("."))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))

	// Constant-time comparison
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return ErrWebhookInvalidSignature
	}

	return nil
}
