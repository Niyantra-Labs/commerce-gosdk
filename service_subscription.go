package commerce

import "context"

// SubscriptionService handles subscription-related API calls.
type SubscriptionService struct {
	client *Client
}

// List retrieves a paginated list of subscriptions.
func (s *SubscriptionService) List(ctx context.Context, params *SubscriptionListParams) (*ListResponse[Subscription], error) {
	path := "/subscriptions"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.CustomerID != nil {
			path = addQueryParam(path, "customer_id", *params.CustomerID)
		}
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
		if params.PlanID != nil {
			path = addQueryParam(path, "plan_id", *params.PlanID)
		}
	}
	var resp ListResponse[Subscription]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new subscription.
func (s *SubscriptionService) Create(ctx context.Context, params *SubscriptionCreateParams) (*SubscriptionMutationResult, error) {
	var resp DataResponse[SubscriptionMutationResult]
	err := s.client.request(ctx, "POST", "/subscriptions", params, &resp)
	return &resp.Data, err
}

// Get retrieves a subscription by ID.
func (s *SubscriptionService) Get(ctx context.Context, id string) (*Subscription, error) {
	var resp DataResponse[Subscription]
	err := s.client.request(ctx, "GET", "/subscriptions/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a subscription's gateway or metadata.
func (s *SubscriptionService) Update(ctx context.Context, id string, params *SubscriptionUpdateParams) (*Subscription, error) {
	var resp DataResponse[Subscription]
	err := s.client.request(ctx, "PATCH", "/subscriptions/"+id, params, &resp)
	return &resp.Data, err
}

// Renew manually renews a subscription.
func (s *SubscriptionService) Renew(ctx context.Context, id string, params *SubscriptionRenewParams) (*SubscriptionMutationResult, error) {
	var resp DataResponse[SubscriptionMutationResult]
	err := s.client.request(ctx, "POST", "/subscriptions/"+id+"/renew", params, &resp)
	return &resp.Data, err
}

// Pause pauses a subscription.
func (s *SubscriptionService) Pause(ctx context.Context, id string, params *SubscriptionPauseParams) (*SubscriptionMutationResult, error) {
	var resp DataResponse[SubscriptionMutationResult]
	err := s.client.request(ctx, "POST", "/subscriptions/"+id+"/pause", params, &resp)
	return &resp.Data, err
}

// Resume resumes a paused subscription.
func (s *SubscriptionService) Resume(ctx context.Context, id string, params *SubscriptionResumeParams) (*SubscriptionMutationResult, error) {
	var resp DataResponse[SubscriptionMutationResult]
	err := s.client.request(ctx, "POST", "/subscriptions/"+id+"/resume", params, &resp)
	return &resp.Data, err
}

// Cancel cancels a subscription (immediately or at period end).
func (s *SubscriptionService) Cancel(ctx context.Context, id string, params *SubscriptionCancelParams) (*SubscriptionMutationResult, error) {
	var resp DataResponse[SubscriptionMutationResult]
	err := s.client.request(ctx, "POST", "/subscriptions/"+id+"/cancel", params, &resp)
	return &resp.Data, err
}

// ChangePlan changes the subscription's plan with proration.
func (s *SubscriptionService) ChangePlan(ctx context.Context, id string, params *SubscriptionChangePlanParams) (*SubscriptionMutationResult, error) {
	var resp DataResponse[SubscriptionMutationResult]
	err := s.client.request(ctx, "POST", "/subscriptions/"+id+"/change-plan", params, &resp)
	return &resp.Data, err
}

// UpdateSeats updates the seat quantity.
func (s *SubscriptionService) UpdateSeats(ctx context.Context, id string, params *SubscriptionSeatParams) (*SubscriptionMutationResult, error) {
	var resp DataResponse[SubscriptionMutationResult]
	err := s.client.request(ctx, "POST", "/subscriptions/"+id+"/seats", params, &resp)
	return &resp.Data, err
}
