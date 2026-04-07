package commerce

import "context"

// EntitlementService handles entitlement-related API calls.
type EntitlementService struct {
	client *Client
}

// List retrieves a paginated list of entitlement rules.
func (s *EntitlementService) List(ctx context.Context, params *EntitlementListParams) (*ListResponse[Entitlement], error) {
	path := "/entitlements"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
		if params.PlanID != nil {
			path = addQueryParam(path, "plan_id", *params.PlanID)
		}
	}
	var resp ListResponse[Entitlement]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new entitlement rule.
func (s *EntitlementService) Create(ctx context.Context, params *EntitlementCreateParams) (*Entitlement, error) {
	var resp DataResponse[Entitlement]
	err := s.client.request(ctx, "POST", "/entitlements", params, &resp)
	return &resp.Data, err
}

// Get retrieves an entitlement rule by ID.
func (s *EntitlementService) Get(ctx context.Context, id string) (*Entitlement, error) {
	var resp DataResponse[Entitlement]
	err := s.client.request(ctx, "GET", "/entitlements/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates an entitlement rule.
func (s *EntitlementService) Update(ctx context.Context, id string, params *EntitlementUpdateParams) (*Entitlement, error) {
	var resp DataResponse[Entitlement]
	err := s.client.request(ctx, "PATCH", "/entitlements/"+id, params, &resp)
	return &resp.Data, err
}

// Delete deletes an entitlement rule.
func (s *EntitlementService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/entitlements/"+id, nil, nil)
}
