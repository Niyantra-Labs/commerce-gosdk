package commerce

import "context"

// CustomerService handles customer-related API calls.
type CustomerService struct {
	client *Client
}

// List retrieves a paginated list of customers.
func (s *CustomerService) List(ctx context.Context, params *CustomerListParams) (*ListResponse[Customer], error) {
	path := "/customers"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[Customer]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new customer.
func (s *CustomerService) Create(ctx context.Context, params *CustomerCreateParams) (*Customer, error) {
	var resp DataResponse[Customer]
	err := s.client.request(ctx, "POST", "/customers", params, &resp)
	return &resp.Data, err
}

// Get retrieves a customer by ID.
func (s *CustomerService) Get(ctx context.Context, id string) (*Customer, error) {
	var resp DataResponse[Customer]
	err := s.client.request(ctx, "GET", "/customers/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a customer.
func (s *CustomerService) Update(ctx context.Context, id string, params *CustomerUpdateParams) (*Customer, error) {
	var resp DataResponse[Customer]
	err := s.client.request(ctx, "PATCH", "/customers/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes a customer.
func (s *CustomerService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/customers/"+id, nil, nil)
}

// ContactService handles customer contact-related API calls.
type ContactService struct {
	client *Client
}

// ListContacts lists contacts for a customer.
func (s *ContactService) ListContacts(ctx context.Context, customerID string) (*ListResponse[Contact], error) {
	var resp ListResponse[Contact]
	err := s.client.request(ctx, "GET", "/customers/"+customerID+"/contacts", nil, &resp)
	return &resp, err
}

// AddContact adds a contact to a customer.
func (s *ContactService) AddContact(ctx context.Context, customerID string, params *ContactCreateParams) (*Contact, error) {
	var resp DataResponse[Contact]
	err := s.client.request(ctx, "POST", "/customers/"+customerID+"/contacts", params, &resp)
	return &resp.Data, err
}

// DeleteContact removes a contact.
func (s *ContactService) DeleteContact(ctx context.Context, contactID string) error {
	return s.client.request(ctx, "DELETE", "/contacts/"+contactID, nil, nil)
}
