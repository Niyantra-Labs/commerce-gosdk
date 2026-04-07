package commerce

import "context"

// MachineService handles machine-related API calls.
type MachineService struct {
	client *Client
}

// List retrieves a paginated list of machines.
func (s *MachineService) List(ctx context.Context, params *MachineListParams) (*ListResponse[Machine], error) {
	path := "/machines"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[Machine]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create manually registers a machine.
func (s *MachineService) Create(ctx context.Context, params *MachineCreateParams) (*Machine, error) {
	var resp DataResponse[Machine]
	err := s.client.request(ctx, "POST", "/machines", params, &resp)
	return &resp.Data, err
}

// Get retrieves a machine by ID.
func (s *MachineService) Get(ctx context.Context, id string) (*Machine, error) {
	var resp DataResponse[Machine]
	err := s.client.request(ctx, "GET", "/machines/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a machine.
func (s *MachineService) Update(ctx context.Context, id string, params *MachineUpdateParams) (*Machine, error) {
	var resp DataResponse[Machine]
	err := s.client.request(ctx, "PATCH", "/machines/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes a machine.
func (s *MachineService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/machines/"+id, nil, nil)
}

// Decommission decommissions a machine, deactivating all activations and revoking certs.
func (s *MachineService) Decommission(ctx context.Context, id string) error {
	return s.client.request(ctx, "POST", "/machines/"+id+"/decommission", nil, nil)
}
