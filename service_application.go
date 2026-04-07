package commerce

import "context"

// ApplicationService handles application-related API calls.
type ApplicationService struct {
	client *Client
}

// List retrieves a paginated list of applications.
func (s *ApplicationService) List(ctx context.Context, params *ApplicationListParams) (*ListResponse[Application], error) {
	path := "/applications"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
	}
	var resp ListResponse[Application]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new application.
func (s *ApplicationService) Create(ctx context.Context, params *ApplicationCreateParams) (*Application, error) {
	var resp DataResponse[Application]
	err := s.client.request(ctx, "POST", "/applications", params, &resp)
	return &resp.Data, err
}

// Get retrieves an application by ID.
func (s *ApplicationService) Get(ctx context.Context, id string) (*Application, error) {
	var resp DataResponse[Application]
	err := s.client.request(ctx, "GET", "/applications/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates an application.
func (s *ApplicationService) Update(ctx context.Context, id string, params *ApplicationUpdateParams) (*Application, error) {
	var resp DataResponse[Application]
	err := s.client.request(ctx, "PATCH", "/applications/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes an application.
func (s *ApplicationService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/applications/"+id, nil, nil)
}

// APIKeyService handles API key-related API calls.
type APIKeyService struct {
	client *Client
}

// List retrieves a paginated list of API keys.
func (s *APIKeyService) List(ctx context.Context, params *APIKeyListParams) (*ListResponse[APIKey], error) {
	path := "/api-keys"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ApplicationID != nil {
			path = addQueryParam(path, "application_id", *params.ApplicationID)
		}
	}
	var resp ListResponse[APIKey]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create issues a new API key pair.
func (s *APIKeyService) Create(ctx context.Context, params *APIKeyCreateParams) (*APIKeyCreateResult, error) {
	var resp DataResponse[APIKeyCreateResult]
	err := s.client.request(ctx, "POST", "/api-keys", params, &resp)
	return &resp.Data, err
}

// Get retrieves an API key by ID (metadata only, no secret).
func (s *APIKeyService) Get(ctx context.Context, id string) (*APIKey, error) {
	var resp DataResponse[APIKey]
	err := s.client.request(ctx, "GET", "/api-keys/"+id, nil, &resp)
	return &resp.Data, err
}

// Rotate rotates an API key, returning the new secret.
func (s *APIKeyService) Rotate(ctx context.Context, id string) (*APIKeyCreateResult, error) {
	var resp DataResponse[APIKeyCreateResult]
	err := s.client.request(ctx, "POST", "/api-keys/"+id+"/rotate", nil, &resp)
	return &resp.Data, err
}

// Revoke revokes an API key.
func (s *APIKeyService) Revoke(ctx context.Context, id string, params *APIKeyRevokeParams) error {
	return s.client.request(ctx, "POST", "/api-keys/"+id+"/revoke", params, nil)
}

// Delete soft-deletes an API key.
func (s *APIKeyService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/api-keys/"+id, nil, nil)
}
