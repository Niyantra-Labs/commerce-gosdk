package commerce

import "context"

// WebhookEndpointService handles webhook endpoint-related API calls.
type WebhookEndpointService struct {
	client *Client
}

// List retrieves a paginated list of webhook endpoints.
func (s *WebhookEndpointService) List(ctx context.Context, params *WebhookEndpointListParams) (*ListResponse[WebhookEndpoint], error) {
	path := "/webhook-endpoints"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[WebhookEndpoint]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new webhook endpoint and returns it with its signing secret.
func (s *WebhookEndpointService) Create(ctx context.Context, params *WebhookEndpointCreateParams) (*WebhookEndpointCreateResult, error) {
	var resp DataResponse[WebhookEndpointCreateResult]
	err := s.client.request(ctx, "POST", "/webhook-endpoints", params, &resp)
	return &resp.Data, err
}

// Get retrieves a webhook endpoint by ID.
func (s *WebhookEndpointService) Get(ctx context.Context, id string) (*WebhookEndpoint, error) {
	var resp DataResponse[WebhookEndpoint]
	err := s.client.request(ctx, "GET", "/webhook-endpoints/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a webhook endpoint.
func (s *WebhookEndpointService) Update(ctx context.Context, id string, params *WebhookEndpointUpdateParams) (*WebhookEndpoint, error) {
	var resp DataResponse[WebhookEndpoint]
	err := s.client.request(ctx, "PATCH", "/webhook-endpoints/"+id, params, &resp)
	return &resp.Data, err
}

// Delete deletes a webhook endpoint.
func (s *WebhookEndpointService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/webhook-endpoints/"+id, nil, nil)
}

// WebhookEventService handles webhook event-related API calls.
type WebhookEventService struct {
	client *Client
}

// List retrieves a paginated list of webhook events.
func (s *WebhookEventService) List(ctx context.Context, params *WebhookEventListParams) (*ListResponse[WebhookEvent], error) {
	path := "/webhook-events"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.EndpointID != nil {
			path = addQueryParam(path, "endpoint_id", *params.EndpointID)
		}
		if params.EventType != nil {
			path = addQueryParam(path, "event_type", *params.EventType)
		}
	}
	var resp ListResponse[WebhookEvent]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Get retrieves a webhook event by ID.
func (s *WebhookEventService) Get(ctx context.Context, id string) (*WebhookEvent, error) {
	var resp DataResponse[WebhookEvent]
	err := s.client.request(ctx, "GET", "/webhook-events/"+id, nil, &resp)
	return &resp.Data, err
}

// Retry retries delivery of a webhook event.
func (s *WebhookEventService) Retry(ctx context.Context, id string) error {
	return s.client.request(ctx, "POST", "/webhook-events/"+id+"/retry", nil, nil)
}
