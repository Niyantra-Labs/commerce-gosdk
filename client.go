package commerce

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Client is the main entry point for the Niyantra Commerce Go SDK.
// It provides access to all API services through namespaced fields.
type Client struct {
	// Service namespaces
	Organizations       *OrganizationService
	Products            *ProductService
	Plans               *PlanService
	Customers           *CustomerService
	Contacts            *ContactService
	Licenses            *LicenseService
	Activations         *ActivationService
	Machines            *MachineService
	Subscriptions       *SubscriptionService
	Entitlements        *EntitlementService
	Addons              *AddonService
	UsageMeters         *UsageMeterService
	Usage               *UsageService
	Orders              *OrderService
	Payments            *PaymentService
	Invoices            *InvoiceService
	WebhookEndpoints    *WebhookEndpointService
	WebhookEvents       *WebhookEventService
	Applications        *ApplicationService
	APIKeys             *APIKeyService
	OfflineCertificates *OfflineCertificateService
	ReferralPrograms    *ReferralProgramService
	ReferralCodes       *ReferralCodeService
	ReferralEvents      *ReferralEventService
	CommissionPlans     *CommissionPlanService
	Affiliates          *AffiliateService
	AffiliateLinks      *AffiliateLinkService
	AffiliateEvents     *AffiliateEventService
	CommissionPayouts   *CommissionPayoutService
	AuditLogs           *AuditLogService
	System              *SystemService

	// internal
	httpClient  *http.Client
	baseURL     string
	apiKey      string
	bearerToken string
	userAgent   string
	orgID       string
	limiter     *rate.Limiter
	debug       bool
	mu          sync.RWMutex
}

// Option configures the Client.
type Option func(*Client)

// WithBaseURL sets the API base URL. Default: http://localhost:9094
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(url, "/")
	}
}

// WithHTTPClient sets a custom http.Client for requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithBearerToken uses JWT bearer token authentication instead of API key.
func WithBearerToken(token string) Option {
	return func(c *Client) {
		c.bearerToken = token
	}
}

// WithUserAgent sets a custom User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		c.userAgent = ua
	}
}

// WithOrgID sets the organization ID for org-scoped requests.
func WithOrgID(orgID string) Option {
	return func(c *Client) {
		c.orgID = orgID
	}
}

// WithRateLimit sets a client-side rate limiter (requests per second).
func WithRateLimit(rps float64) Option {
	return func(c *Client) {
		c.limiter = rate.NewLimiter(rate.Limit(rps), int(rps)+1)
	}
}

// WithDebug enables debug logging of requests and responses.
func WithDebug(debug bool) Option {
	return func(c *Client) {
		c.debug = debug
	}
}

// NewClient creates a new Commerce API client.
//
// The apiKey is used for X-API-Key authentication. Pass an empty string
// and use WithBearerToken for JWT authentication instead.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    DefaultBaseURL,
		apiKey:     apiKey,
		userAgent:  "niyantra-commerce-go/" + Version,
	}

	for _, opt := range opts {
		opt(c)
	}

	// Initialize all service namespaces
	c.Organizations = &OrganizationService{client: c}
	c.Products = &ProductService{client: c}
	c.Plans = &PlanService{client: c}
	c.Customers = &CustomerService{client: c}
	c.Contacts = &ContactService{client: c}
	c.Licenses = &LicenseService{client: c}
	c.Activations = &ActivationService{client: c}
	c.Machines = &MachineService{client: c}
	c.Subscriptions = &SubscriptionService{client: c}
	c.Entitlements = &EntitlementService{client: c}
	c.Addons = &AddonService{client: c}
	c.UsageMeters = &UsageMeterService{client: c}
	c.Usage = &UsageService{client: c}
	c.Orders = &OrderService{client: c}
	c.Payments = &PaymentService{client: c}
	c.Invoices = &InvoiceService{client: c}
	c.WebhookEndpoints = &WebhookEndpointService{client: c}
	c.WebhookEvents = &WebhookEventService{client: c}
	c.Applications = &ApplicationService{client: c}
	c.APIKeys = &APIKeyService{client: c}
	c.OfflineCertificates = &OfflineCertificateService{client: c}
	c.ReferralPrograms = &ReferralProgramService{client: c}
	c.ReferralCodes = &ReferralCodeService{client: c}
	c.ReferralEvents = &ReferralEventService{client: c}
	c.CommissionPlans = &CommissionPlanService{client: c}
	c.Affiliates = &AffiliateService{client: c}
	c.AffiliateLinks = &AffiliateLinkService{client: c}
	c.AffiliateEvents = &AffiliateEventService{client: c}
	c.CommissionPayouts = &CommissionPayoutService{client: c}
	c.AuditLogs = &AuditLogService{client: c}
	c.System = &SystemService{client: c}

	return c
}

// SetOrgID changes the organization ID for subsequent requests.
func (c *Client) SetOrgID(orgID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.orgID = orgID
}

// request is the internal method that executes HTTP requests.
func (c *Client) request(ctx context.Context, method, path string, body any, result any) error {
	// Client-side rate limiting
	if c.limiter != nil {
		if err := c.limiter.Wait(ctx); err != nil {
			return fmt.Errorf("rate limiter: %w", err)
		}
	}

	// Build URL
	u := c.baseURL + APIV1Path + path

	// Encode body
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	// Build request
	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	} else if c.bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearerToken)
	}

	c.mu.RLock()
	orgID := c.orgID
	c.mu.RUnlock()
	if orgID != "" {
		req.Header.Set("X-Org-ID", orgID)
	}

	// Execute with retry
	resp, err := c.doWithRetry(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	// Check for errors
	if resp.StatusCode >= 400 {
		return parseAPIError(resp.StatusCode, respBody)
	}

	// Decode response
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}

	return nil
}

// requestRaw executes an HTTP request to an arbitrary URL (no APIV1Path prefix).
func (c *Client) requestRaw(ctx context.Context, method, fullPath string, body any, result any) error {
	if c.limiter != nil {
		if err := c.limiter.Wait(ctx); err != nil {
			return fmt.Errorf("rate limiter: %w", err)
		}
	}

	u := c.baseURL + fullPath

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	} else if c.bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearerToken)
	}

	resp, err := c.doWithRetry(ctx, req)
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

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}

	return nil
}

// doWithRetry performs the HTTP request with automatic retry for transient errors.
func (c *Client) doWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	maxRetries := 3
	backoff := 500 * time.Millisecond

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Read body for retry
			if req.GetBody != nil {
				body, err := req.GetBody()
				if err != nil {
					return nil, fmt.Errorf("retry get body: %w", err)
				}
				req.Body = body
			}

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
				backoff *= 2
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		// Retry on 429 (rate limited) and 5xx (server errors)
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			// Check Retry-After header
			if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
				if seconds, err := strconv.Atoi(retryAfter); err == nil {
					backoff = time.Duration(seconds) * time.Second
				}
			}
			resp.Body.Close()
			lastErr = fmt.Errorf("server returned %d", resp.StatusCode)
			continue
		}

		return resp, nil
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", maxRetries, lastErr)
}

// parseAPIError extracts a structured error from the response body.
func parseAPIError(statusCode int, body []byte) error {
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != nil {
		errResp.Error.StatusCode = statusCode
		return errResp.Error
	}
	return &APIError{
		Code:       http.StatusText(statusCode),
		Message:    string(body),
		StatusCode: statusCode,
	}
}

// addListParams converts ListParams to URL query parameters.
func addListParams(path string, params *ListParams) string {
	if params == nil {
		return path
	}
	q := url.Values{}
	if params.Limit != nil {
		q.Set("limit", strconv.Itoa(*params.Limit))
	}
	if params.Offset != nil {
		q.Set("offset", strconv.Itoa(*params.Offset))
	}
	if params.Search != nil {
		q.Set("search", *params.Search)
	}
	if params.Status != nil {
		q.Set("status", *params.Status)
	}
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

// addQueryParam appends a query parameter to a URL path.
func addQueryParam(path, key, value string) string {
	if value == "" {
		return path
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + url.QueryEscape(key) + "=" + url.QueryEscape(value)
}
