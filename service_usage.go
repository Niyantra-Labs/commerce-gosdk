package commerce

import "context"

// UsageMeterService handles usage meter-related API calls.
type UsageMeterService struct {
	client *Client
}

// List retrieves a paginated list of usage meters.
func (s *UsageMeterService) List(ctx context.Context, params *UsageMeterListParams) (*ListResponse[UsageMeter], error) {
	path := "/usage-meters"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
		if params.BillingModel != nil {
			path = addQueryParam(path, "billing_model", *params.BillingModel)
		}
		if params.ResetPeriod != nil {
			path = addQueryParam(path, "reset_period", *params.ResetPeriod)
		}
	}
	var resp ListResponse[UsageMeter]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new usage meter.
func (s *UsageMeterService) Create(ctx context.Context, params *UsageMeterCreateParams) (*UsageMeter, error) {
	var resp DataResponse[UsageMeter]
	err := s.client.request(ctx, "POST", "/usage-meters", params, &resp)
	return &resp.Data, err
}

// Get retrieves a usage meter by ID.
func (s *UsageMeterService) Get(ctx context.Context, id string) (*UsageMeter, error) {
	var resp DataResponse[UsageMeter]
	err := s.client.request(ctx, "GET", "/usage-meters/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a usage meter.
func (s *UsageMeterService) Update(ctx context.Context, id string, params *UsageMeterUpdateParams) (*UsageMeter, error) {
	var resp DataResponse[UsageMeter]
	err := s.client.request(ctx, "PATCH", "/usage-meters/"+id, params, &resp)
	return &resp.Data, err
}

// Delete archives a usage meter.
func (s *UsageMeterService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/usage-meters/"+id, nil, nil)
}

// UsageService handles usage reporting, adjustments, and credits.
type UsageService struct {
	client *Client
}

// CreateAdjustment creates a manual usage adjustment.
func (s *UsageService) CreateAdjustment(ctx context.Context, params *UsageAdjustmentParams) (*UsageAdjustment, error) {
	var resp DataResponse[UsageAdjustment]
	err := s.client.request(ctx, "POST", "/usage-adjustments", params, &resp)
	return &resp.Data, err
}

// GrantCredits grants prepaid usage credits.
func (s *UsageService) GrantCredits(ctx context.Context, params *UsageCreditParams) (*UsageCredit, error) {
	var resp DataResponse[UsageCredit]
	err := s.client.request(ctx, "POST", "/usage-credits", params, &resp)
	return &resp.Data, err
}
