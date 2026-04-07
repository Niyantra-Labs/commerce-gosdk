package commerce

import "context"

// AddonService handles add-on-related API calls.
type AddonService struct {
	client *Client
}

// List retrieves a paginated list of add-ons.
func (s *AddonService) List(ctx context.Context, params *AddonListParams) (*ListResponse[Addon], error) {
	path := "/addons"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
	}
	var resp ListResponse[Addon]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new add-on.
func (s *AddonService) Create(ctx context.Context, params *AddonCreateParams) (*Addon, error) {
	var resp DataResponse[Addon]
	err := s.client.request(ctx, "POST", "/addons", params, &resp)
	return &resp.Data, err
}

// Get retrieves an add-on by ID.
func (s *AddonService) Get(ctx context.Context, id string) (*Addon, error) {
	var resp DataResponse[Addon]
	err := s.client.request(ctx, "GET", "/addons/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates an add-on.
func (s *AddonService) Update(ctx context.Context, id string, params *AddonUpdateParams) (*Addon, error) {
	var resp DataResponse[Addon]
	err := s.client.request(ctx, "PATCH", "/addons/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes an add-on.
func (s *AddonService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/addons/"+id, nil, nil)
}
