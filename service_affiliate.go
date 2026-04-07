package commerce

import "context"

// CommissionPlanService handles commission plan-related API calls.
type CommissionPlanService struct {
	client *Client
}

// List retrieves a paginated list of commission plans.
func (s *CommissionPlanService) List(ctx context.Context, params *CommissionPlanListParams) (*ListResponse[CommissionPlan], error) {
	path := "/commission-plans"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[CommissionPlan]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new commission plan.
func (s *CommissionPlanService) Create(ctx context.Context, params *CommissionPlanCreateParams) (*CommissionPlan, error) {
	var resp DataResponse[CommissionPlan]
	err := s.client.request(ctx, "POST", "/commission-plans", params, &resp)
	return &resp.Data, err
}

// Get retrieves a commission plan by ID.
func (s *CommissionPlanService) Get(ctx context.Context, id string) (*CommissionPlan, error) {
	var resp DataResponse[CommissionPlan]
	err := s.client.request(ctx, "GET", "/commission-plans/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a commission plan.
func (s *CommissionPlanService) Update(ctx context.Context, id string, params *CommissionPlanUpdateParams) (*CommissionPlan, error) {
	var resp DataResponse[CommissionPlan]
	err := s.client.request(ctx, "PATCH", "/commission-plans/"+id, params, &resp)
	return &resp.Data, err
}

// Delete archives a commission plan.
func (s *CommissionPlanService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/commission-plans/"+id, nil, nil)
}

// AffiliateService handles affiliate-related API calls.
type AffiliateService struct {
	client *Client
}

// List retrieves a paginated list of affiliates.
func (s *AffiliateService) List(ctx context.Context, params *AffiliateListParams) (*ListResponse[Affiliate], error) {
	path := "/affiliates"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[Affiliate]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create signs up a new affiliate.
func (s *AffiliateService) Create(ctx context.Context, params *AffiliateCreateParams) (*Affiliate, error) {
	var resp DataResponse[Affiliate]
	err := s.client.request(ctx, "POST", "/affiliates", params, &resp)
	return &resp.Data, err
}

// Get retrieves an affiliate by ID.
func (s *AffiliateService) Get(ctx context.Context, id string) (*Affiliate, error) {
	var resp DataResponse[Affiliate]
	err := s.client.request(ctx, "GET", "/affiliates/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates an affiliate.
func (s *AffiliateService) Update(ctx context.Context, id string, params *AffiliateUpdateParams) (*Affiliate, error) {
	var resp DataResponse[Affiliate]
	err := s.client.request(ctx, "PATCH", "/affiliates/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes an affiliate.
func (s *AffiliateService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/affiliates/"+id, nil, nil)
}

// Approve approves a pending affiliate.
func (s *AffiliateService) Approve(ctx context.Context, id string) (*Affiliate, error) {
	var resp DataResponse[Affiliate]
	err := s.client.request(ctx, "POST", "/affiliates/"+id+"/approve", nil, &resp)
	return &resp.Data, err
}

// Reject rejects a pending affiliate.
func (s *AffiliateService) Reject(ctx context.Context, id string) (*Affiliate, error) {
	var resp DataResponse[Affiliate]
	err := s.client.request(ctx, "POST", "/affiliates/"+id+"/reject", nil, &resp)
	return &resp.Data, err
}

// Suspend suspends an affiliate.
func (s *AffiliateService) Suspend(ctx context.Context, id string) (*Affiliate, error) {
	var resp DataResponse[Affiliate]
	err := s.client.request(ctx, "POST", "/affiliates/"+id+"/suspend", nil, &resp)
	return &resp.Data, err
}

// Terminate terminates an affiliate.
func (s *AffiliateService) Terminate(ctx context.Context, id string) (*Affiliate, error) {
	var resp DataResponse[Affiliate]
	err := s.client.request(ctx, "POST", "/affiliates/"+id+"/terminate", nil, &resp)
	return &resp.Data, err
}

// AffiliateLinkService handles affiliate link-related API calls.
type AffiliateLinkService struct {
	client *Client
}

// List retrieves a paginated list of affiliate links.
func (s *AffiliateLinkService) List(ctx context.Context, params *AffiliateLinkListParams) (*ListResponse[AffiliateLink], error) {
	path := "/affiliate-links"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.AffiliateID != nil {
			path = addQueryParam(path, "affiliate_id", *params.AffiliateID)
		}
	}
	var resp ListResponse[AffiliateLink]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new affiliate link.
func (s *AffiliateLinkService) Create(ctx context.Context, params *AffiliateLinkCreateParams) (*AffiliateLink, error) {
	var resp DataResponse[AffiliateLink]
	err := s.client.request(ctx, "POST", "/affiliate-links", params, &resp)
	return &resp.Data, err
}

// Get retrieves an affiliate link by ID.
func (s *AffiliateLinkService) Get(ctx context.Context, id string) (*AffiliateLink, error) {
	var resp DataResponse[AffiliateLink]
	err := s.client.request(ctx, "GET", "/affiliate-links/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates an affiliate link.
func (s *AffiliateLinkService) Update(ctx context.Context, id string, params *AffiliateLinkUpdateParams) (*AffiliateLink, error) {
	var resp DataResponse[AffiliateLink]
	err := s.client.request(ctx, "PATCH", "/affiliate-links/"+id, params, &resp)
	return &resp.Data, err
}

// Disable disables an affiliate link.
func (s *AffiliateLinkService) Disable(ctx context.Context, id string) error {
	return s.client.request(ctx, "POST", "/affiliate-links/"+id+"/disable", nil, nil)
}

// AffiliateEventService handles affiliate event-related API calls.
type AffiliateEventService struct {
	client *Client
}

// List retrieves a paginated list of affiliate events.
func (s *AffiliateEventService) List(ctx context.Context, params *AffiliateEventListParams) (*ListResponse[AffiliateEvent], error) {
	path := "/affiliate-events"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.AffiliateID != nil {
			path = addQueryParam(path, "affiliate_id", *params.AffiliateID)
		}
		if params.LinkID != nil {
			path = addQueryParam(path, "link_id", *params.LinkID)
		}
		if params.EventType != nil {
			path = addQueryParam(path, "event_type", *params.EventType)
		}
	}
	var resp ListResponse[AffiliateEvent]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create records a new affiliate event.
func (s *AffiliateEventService) Create(ctx context.Context, params *AffiliateEventCreateParams) (*AffiliateEvent, error) {
	var resp DataResponse[AffiliateEvent]
	err := s.client.request(ctx, "POST", "/affiliate-events", params, &resp)
	return &resp.Data, err
}

// Get retrieves an affiliate event by ID.
func (s *AffiliateEventService) Get(ctx context.Context, id string) (*AffiliateEvent, error) {
	var resp DataResponse[AffiliateEvent]
	err := s.client.request(ctx, "GET", "/affiliate-events/"+id, nil, &resp)
	return &resp.Data, err
}

// Review marks an affiliate event as reviewed.
func (s *AffiliateEventService) Review(ctx context.Context, id string) (*AffiliateEvent, error) {
	var resp DataResponse[AffiliateEvent]
	err := s.client.request(ctx, "POST", "/affiliate-events/"+id+"/review", nil, &resp)
	return &resp.Data, err
}

// CommissionPayoutService handles commission payout-related API calls.
type CommissionPayoutService struct {
	client *Client
}

// List retrieves a paginated list of commission payouts.
func (s *CommissionPayoutService) List(ctx context.Context, params *CommissionPayoutListParams) (*ListResponse[CommissionPayout], error) {
	path := "/commission-payouts"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.PayeeType != nil {
			path = addQueryParam(path, "payee_type", *params.PayeeType)
		}
		if params.PayeeID != nil {
			path = addQueryParam(path, "payee_id", *params.PayeeID)
		}
	}
	var resp ListResponse[CommissionPayout]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new commission payout.
func (s *CommissionPayoutService) Create(ctx context.Context, params *CommissionPayoutCreateParams) (*CommissionPayout, error) {
	var resp DataResponse[CommissionPayout]
	err := s.client.request(ctx, "POST", "/commission-payouts", params, &resp)
	return &resp.Data, err
}

// Get retrieves a commission payout by ID.
func (s *CommissionPayoutService) Get(ctx context.Context, id string) (*CommissionPayout, error) {
	var resp DataResponse[CommissionPayout]
	err := s.client.request(ctx, "GET", "/commission-payouts/"+id, nil, &resp)
	return &resp.Data, err
}

// Approve approves a pending commission payout.
func (s *CommissionPayoutService) Approve(ctx context.Context, id string) (*CommissionPayout, error) {
	var resp DataResponse[CommissionPayout]
	err := s.client.request(ctx, "POST", "/commission-payouts/"+id+"/approve", nil, &resp)
	return &resp.Data, err
}

// Pay marks a commission payout as paid.
func (s *CommissionPayoutService) Pay(ctx context.Context, id string) (*CommissionPayout, error) {
	var resp DataResponse[CommissionPayout]
	err := s.client.request(ctx, "POST", "/commission-payouts/"+id+"/pay", nil, &resp)
	return &resp.Data, err
}

// Fail marks a commission payout as failed.
func (s *CommissionPayoutService) Fail(ctx context.Context, id string) (*CommissionPayout, error) {
	var resp DataResponse[CommissionPayout]
	err := s.client.request(ctx, "POST", "/commission-payouts/"+id+"/fail", nil, &resp)
	return &resp.Data, err
}

// Reverse reverses a commission payout.
func (s *CommissionPayoutService) Reverse(ctx context.Context, id string) (*CommissionPayout, error) {
	var resp DataResponse[CommissionPayout]
	err := s.client.request(ctx, "POST", "/commission-payouts/"+id+"/reverse", nil, &resp)
	return &resp.Data, err
}
