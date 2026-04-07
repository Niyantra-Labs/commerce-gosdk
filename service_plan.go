package commerce

import "context"

// PlanService handles plan-related API calls.
type PlanService struct {
	client *Client
}

// List retrieves a paginated list of plans.
func (s *PlanService) List(ctx context.Context, params *PlanListParams) (*ListResponse[Plan], error) {
	path := "/plans"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
	}
	var resp ListResponse[Plan]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new plan.
func (s *PlanService) Create(ctx context.Context, params *PlanCreateParams) (*Plan, error) {
	var resp DataResponse[Plan]
	err := s.client.request(ctx, "POST", "/plans", params, &resp)
	return &resp.Data, err
}

// Get retrieves a plan by ID.
func (s *PlanService) Get(ctx context.Context, id string) (*Plan, error) {
	var resp DataResponse[Plan]
	err := s.client.request(ctx, "GET", "/plans/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a plan.
func (s *PlanService) Update(ctx context.Context, id string, params *PlanUpdateParams) (*Plan, error) {
	var resp DataResponse[Plan]
	err := s.client.request(ctx, "PATCH", "/plans/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes a plan.
func (s *PlanService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/plans/"+id, nil, nil)
}

// Compare builds a plan comparison matrix.
func (s *PlanService) Compare(ctx context.Context, params *PlanCompareParams) (*DataResponse[any], error) {
	path := "/plans/compare"
	if params != nil {
		for _, id := range params.PlanIDs {
			path = addQueryParam(path, "plan_ids", id)
		}
	}
	var resp DataResponse[any]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}
