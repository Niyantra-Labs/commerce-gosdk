package commerce

import "context"

// LicenseService handles license-related API calls.
type LicenseService struct {
	client *Client
}

// List retrieves a paginated list of licenses.
func (s *LicenseService) List(ctx context.Context, params *LicenseListParams) (*ListResponse[License], error) {
	path := "/licenses"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
		if params.CustomerID != nil {
			path = addQueryParam(path, "customer_id", *params.CustomerID)
		}
	}
	var resp ListResponse[License]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create issues a new license.
func (s *LicenseService) Create(ctx context.Context, params *LicenseCreateParams) (*License, error) {
	var resp DataResponse[License]
	err := s.client.request(ctx, "POST", "/licenses", params, &resp)
	return &resp.Data, err
}

// BulkCreate issues multiple licenses at once (up to 100).
func (s *LicenseService) BulkCreate(ctx context.Context, params *LicenseBulkCreateParams) (*LicenseBulkCreateResponse, error) {
	var resp LicenseBulkCreateResponse
	err := s.client.request(ctx, "POST", "/licenses/bulk", params, &resp)
	return &resp, err
}

// Get retrieves a license by ID.
func (s *LicenseService) Get(ctx context.Context, id string) (*License, error) {
	var resp DataResponse[License]
	err := s.client.request(ctx, "GET", "/licenses/"+id, nil, &resp)
	return &resp.Data, err
}

// Revoke revokes a license.
func (s *LicenseService) Revoke(ctx context.Context, id string, params *LicenseRevokeParams) (*License, error) {
	var resp DataResponse[License]
	err := s.client.request(ctx, "POST", "/licenses/"+id+"/revoke", params, &resp)
	return &resp.Data, err
}

// Suspend suspends a license.
func (s *LicenseService) Suspend(ctx context.Context, id string, params *LicenseSuspendParams) (*License, error) {
	var resp DataResponse[License]
	err := s.client.request(ctx, "POST", "/licenses/"+id+"/suspend", params, &resp)
	return &resp.Data, err
}

// Reactivate reactivates a suspended license.
func (s *LicenseService) Reactivate(ctx context.Context, id string) (*License, error) {
	var resp DataResponse[License]
	err := s.client.request(ctx, "POST", "/licenses/"+id+"/reactivate", nil, &resp)
	return &resp.Data, err
}

// Reissue reissues a license (revokes the old one and creates a new key).
func (s *LicenseService) Reissue(ctx context.Context, id string) (*License, error) {
	var resp DataResponse[License]
	err := s.client.request(ctx, "POST", "/licenses/"+id+"/reissue", nil, &resp)
	return &resp.Data, err
}

// Features retrieves the resolved feature entitlements for a license.
func (s *LicenseService) Features(ctx context.Context, id string) (map[string]ResolvedFeature, error) {
	var resp DataResponse[map[string]ResolvedFeature]
	err := s.client.request(ctx, "GET", "/licenses/"+id+"/features", nil, &resp)
	return resp.Data, err
}

// Validate validates a license key and returns the validation response.
func (s *LicenseService) Validate(ctx context.Context, params *LicenseValidateParams) (*LicenseValidationResponse, error) {
	var resp DataResponse[LicenseValidationResponse]
	err := s.client.request(ctx, "POST", "/licenses/validate", params, &resp)
	return &resp.Data, err
}

// ListAddons lists purchased add-ons for a license.
func (s *LicenseService) ListAddons(ctx context.Context, licenseID string) (*ListResponse[LicenseAddon], error) {
	var resp ListResponse[LicenseAddon]
	err := s.client.request(ctx, "GET", "/licenses/"+licenseID+"/addons", nil, &resp)
	return &resp, err
}

// PurchaseAddon purchases an add-on for a license.
func (s *LicenseService) PurchaseAddon(ctx context.Context, licenseID string, params *LicenseAddonPurchaseParams) (*LicenseAddon, error) {
	var resp DataResponse[LicenseAddon]
	err := s.client.request(ctx, "POST", "/licenses/"+licenseID+"/addons/purchase", params, &resp)
	return &resp.Data, err
}

// GetUsage retrieves usage summaries for a license.
func (s *LicenseService) GetUsage(ctx context.Context, licenseID string) (*ListResponse[UsageSummary], error) {
	var resp ListResponse[UsageSummary]
	err := s.client.request(ctx, "GET", "/licenses/"+licenseID+"/usage", nil, &resp)
	return &resp, err
}

// UpsertEntitlementOverride creates or updates an entitlement override for a license.
func (s *LicenseService) UpsertEntitlementOverride(ctx context.Context, licenseID string, params *EntitlementOverrideParams) error {
	return s.client.request(ctx, "POST", "/licenses/"+licenseID+"/entitlement-overrides", params, nil)
}
