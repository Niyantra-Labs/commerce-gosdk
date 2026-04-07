package commerce

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// UsageReporter provides HMAC-signed usage report ingestion.
//
// Usage reports require HMAC-SHA256 signature verification. The reporter
// handles signature computation and header injection transparently.
//
//	reporter := commerce.NewUsageReporter(client, "sk_live_your_api_key")
//
//	err := reporter.Report(ctx, &commerce.UsageReportBatch{
//	    Reports: []commerce.UsageReport{
//	        {
//	            LicenseKey:     "XXXX-XXXX-XXXX-XXXX",
//	            FeatureKey:     "api_calls",
//	            Quantity:       1500,
//	            PeriodStart:    time.Now().Truncate(24 * time.Hour),
//	            PeriodEnd:      time.Now(),
//	            IdempotencyKey: "unique-key-123",
//	        },
//	    },
//	})
type UsageReporter struct {
	client    *Client
	secretKey string
}

// NewUsageReporter creates a new UsageReporter with the given API secret key
// for HMAC signature generation.
func NewUsageReporter(client *Client, secretKey string) *UsageReporter {
	return &UsageReporter{
		client:    client,
		secretKey: secretKey,
	}
}

// Report submits a batch of usage reports with HMAC-SHA256 signature.
func (r *UsageReporter) Report(ctx context.Context, batch *UsageReportBatch) error {
	body, err := json.Marshal(batch)
	if err != nil {
		return fmt.Errorf("marshal usage report: %w", err)
	}

	method := "POST"
	path := "/api/v1/usage/reports"
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	// Compute HMAC-SHA256 signature
	// Signature covers: {APIKey}|{timestamp}|{method}|{path}|{body}
	sigPayload := r.client.apiKey + "|" + timestamp + "|" + method + "|" + path + "|" + string(body)
	mac := hmac.New(sha256.New, []byte(r.secretKey))
	mac.Write([]byte(sigPayload))
	signature := hex.EncodeToString(mac.Sum(nil))

	// Build request
	u := r.client.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", r.client.userAgent)
	req.Header.Set("X-API-Key", r.client.apiKey)
	req.Header.Set("X-Usage-Timestamp", timestamp)
	req.Header.Set("X-Usage-Signature", signature)

	// Execute
	resp, err := r.client.doWithRetry(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return parseAPIError(resp.StatusCode, respBody)
	}

	return nil
}

// ReportSingle submits a single usage report (convenience wrapper).
func (r *UsageReporter) ReportSingle(ctx context.Context, report *UsageReport) error {
	return r.Report(ctx, &UsageReportBatch{
		Reports: []UsageReport{*report},
	})
}
