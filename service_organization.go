package commerce

import "context"

// OrganizationService handles organization-related API calls.
type OrganizationService struct {
	client *Client
}

// List retrieves a paginated list of organizations.
func (s *OrganizationService) List(ctx context.Context, params *OrganizationListParams) (*ListResponse[Organization], error) {
	path := "/organizations"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[Organization]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new organization.
func (s *OrganizationService) Create(ctx context.Context, params *OrganizationCreateParams) (*Organization, error) {
	var resp DataResponse[Organization]
	err := s.client.request(ctx, "POST", "/organizations", params, &resp)
	return &resp.Data, err
}

// Get retrieves an organization by ID.
func (s *OrganizationService) Get(ctx context.Context, id string) (*Organization, error) {
	var resp DataResponse[Organization]
	err := s.client.request(ctx, "GET", "/organizations/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates an organization.
func (s *OrganizationService) Update(ctx context.Context, id string, params *OrganizationUpdateParams) (*Organization, error) {
	var resp DataResponse[Organization]
	err := s.client.request(ctx, "PATCH", "/organizations/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes an organization.
func (s *OrganizationService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/organizations/"+id, nil, nil)
}
