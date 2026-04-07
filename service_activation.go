package commerce

import "context"

// ActivationService handles activation-related API calls.
type ActivationService struct {
	client *Client
}

// Activate activates a license on a machine.
func (s *ActivationService) Activate(ctx context.Context, params *ActivateParams) (*ActivateResponse, error) {
	var resp DataResponse[ActivateResponse]
	err := s.client.request(ctx, "POST", "/activations", params, &resp)
	return &resp.Data, err
}

// DeactivateByKey deactivates by license key and machine fingerprint.
func (s *ActivationService) DeactivateByKey(ctx context.Context, params *DeactivateByKeyParams) error {
	return s.client.request(ctx, "POST", "/activations/deactivate", params, nil)
}

// List retrieves a paginated list of activations.
func (s *ActivationService) List(ctx context.Context, params *ActivationListParams) (*ListResponse[Activation], error) {
	path := "/activations"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.LicenseID != nil {
			path = addQueryParam(path, "license_id", *params.LicenseID)
		}
		if params.MachineID != nil {
			path = addQueryParam(path, "machine_id", *params.MachineID)
		}
	}
	var resp ListResponse[Activation]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Get retrieves an activation by ID.
func (s *ActivationService) Get(ctx context.Context, id string) (*Activation, error) {
	var resp DataResponse[Activation]
	err := s.client.request(ctx, "GET", "/activations/"+id, nil, &resp)
	return &resp.Data, err
}

// Deactivate deactivates an activation by ID.
func (s *ActivationService) Deactivate(ctx context.Context, id string) error {
	return s.client.request(ctx, "POST", "/activations/"+id+"/deactivate", nil, nil)
}
