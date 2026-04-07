package commerce

import "context"

// ReferralProgramService handles referral program-related API calls.
type ReferralProgramService struct {
	client *Client
}

// List retrieves a paginated list of referral programs.
func (s *ReferralProgramService) List(ctx context.Context, params *ReferralProgramListParams) (*ListResponse[ReferralProgram], error) {
	path := "/referral-programs"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[ReferralProgram]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new referral program.
func (s *ReferralProgramService) Create(ctx context.Context, params *ReferralProgramCreateParams) (*ReferralProgram, error) {
	var resp DataResponse[ReferralProgram]
	err := s.client.request(ctx, "POST", "/referral-programs", params, &resp)
	return &resp.Data, err
}

// Get retrieves a referral program by ID.
func (s *ReferralProgramService) Get(ctx context.Context, id string) (*ReferralProgram, error) {
	var resp DataResponse[ReferralProgram]
	err := s.client.request(ctx, "GET", "/referral-programs/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a referral program.
func (s *ReferralProgramService) Update(ctx context.Context, id string, params *ReferralProgramUpdateParams) (*ReferralProgram, error) {
	var resp DataResponse[ReferralProgram]
	err := s.client.request(ctx, "PATCH", "/referral-programs/"+id, params, &resp)
	return &resp.Data, err
}

// Delete archives a referral program.
func (s *ReferralProgramService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/referral-programs/"+id, nil, nil)
}

// ReferralCodeService handles referral code-related API calls.
type ReferralCodeService struct {
	client *Client
}

// List retrieves a paginated list of referral codes.
func (s *ReferralCodeService) List(ctx context.Context, params *ReferralCodeListParams) (*ListResponse[ReferralCode], error) {
	path := "/referral-codes"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.ProgramID != nil {
			path = addQueryParam(path, "program_id", *params.ProgramID)
		}
	}
	var resp ListResponse[ReferralCode]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new referral code (auto-generates if code is empty).
func (s *ReferralCodeService) Create(ctx context.Context, params *ReferralCodeCreateParams) (*ReferralCode, error) {
	var resp DataResponse[ReferralCode]
	err := s.client.request(ctx, "POST", "/referral-codes", params, &resp)
	return &resp.Data, err
}

// Get retrieves a referral code by ID.
func (s *ReferralCodeService) Get(ctx context.Context, id string) (*ReferralCode, error) {
	var resp DataResponse[ReferralCode]
	err := s.client.request(ctx, "GET", "/referral-codes/"+id, nil, &resp)
	return &resp.Data, err
}

// Disable disables a referral code.
func (s *ReferralCodeService) Disable(ctx context.Context, id string) error {
	return s.client.request(ctx, "POST", "/referral-codes/"+id+"/disable", nil, nil)
}

// ReferralEventService handles referral event-related API calls.
type ReferralEventService struct {
	client *Client
}

// List retrieves a paginated list of referral events.
func (s *ReferralEventService) List(ctx context.Context, params *ReferralEventListParams) (*ListResponse[ReferralEvent], error) {
	path := "/referral-events"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.CodeID != nil {
			path = addQueryParam(path, "code_id", *params.CodeID)
		}
	}
	var resp ListResponse[ReferralEvent]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create records a new referral event.
func (s *ReferralEventService) Create(ctx context.Context, params *ReferralEventCreateParams) (*ReferralEvent, error) {
	var resp DataResponse[ReferralEvent]
	err := s.client.request(ctx, "POST", "/referral-events", params, &resp)
	return &resp.Data, err
}

// Get retrieves a referral event by ID.
func (s *ReferralEventService) Get(ctx context.Context, id string) (*ReferralEvent, error) {
	var resp DataResponse[ReferralEvent]
	err := s.client.request(ctx, "GET", "/referral-events/"+id, nil, &resp)
	return &resp.Data, err
}

// Qualify marks a referral event as qualified.
func (s *ReferralEventService) Qualify(ctx context.Context, id string) (*ReferralEvent, error) {
	var resp DataResponse[ReferralEvent]
	err := s.client.request(ctx, "POST", "/referral-events/"+id+"/qualify", nil, &resp)
	return &resp.Data, err
}

// Reward issues rewards for a qualified referral event.
func (s *ReferralEventService) Reward(ctx context.Context, id string) (*ReferralEvent, error) {
	var resp DataResponse[ReferralEvent]
	err := s.client.request(ctx, "POST", "/referral-events/"+id+"/reward", nil, &resp)
	return &resp.Data, err
}

// Reject rejects a referral event.
func (s *ReferralEventService) Reject(ctx context.Context, id string) (*ReferralEvent, error) {
	var resp DataResponse[ReferralEvent]
	err := s.client.request(ctx, "POST", "/referral-events/"+id+"/reject", nil, &resp)
	return &resp.Data, err
}
