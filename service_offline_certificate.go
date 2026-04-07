package commerce

import "context"

// OfflineCertificateService handles offline certificate-related API calls.
type OfflineCertificateService struct {
	client *Client
}

// Issue issues a new offline certificate.
func (s *OfflineCertificateService) Issue(ctx context.Context, params *OfflineCertificateCreateParams) (*OfflineCertificate, error) {
	var resp DataResponse[OfflineCertificate]
	err := s.client.request(ctx, "POST", "/offline-certificates", params, &resp)
	return &resp.Data, err
}

// Verify verifies an offline certificate with the server.
func (s *OfflineCertificateService) Verify(ctx context.Context, params *OfflineCertificateVerifyParams) (*OfflineCertificateVerifyResponse, error) {
	var resp DataResponse[OfflineCertificateVerifyResponse]
	err := s.client.request(ctx, "POST", "/offline-certificates/verify", params, &resp)
	return &resp.Data, err
}

// List retrieves a paginated list of offline certificates.
func (s *OfflineCertificateService) List(ctx context.Context, params *OfflineCertificateListParams) (*ListResponse[OfflineCertificate], error) {
	path := "/offline-certificates"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.LicenseID != nil {
			path = addQueryParam(path, "license_id", *params.LicenseID)
		}
		if params.MachineID != nil {
			path = addQueryParam(path, "machine_id", *params.MachineID)
		}
	}
	var resp ListResponse[OfflineCertificate]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Get retrieves an offline certificate by ID.
func (s *OfflineCertificateService) Get(ctx context.Context, id string) (*OfflineCertificate, error) {
	var resp DataResponse[OfflineCertificate]
	err := s.client.request(ctx, "GET", "/offline-certificates/"+id, nil, &resp)
	return &resp.Data, err
}

// Approve approves an offline certificate (admin).
func (s *OfflineCertificateService) Approve(ctx context.Context, id string) (*OfflineCertificate, error) {
	var resp DataResponse[OfflineCertificate]
	err := s.client.request(ctx, "POST", "/offline-certificates/"+id+"/approve", nil, &resp)
	return &resp.Data, err
}

// Revoke revokes an offline certificate.
func (s *OfflineCertificateService) Revoke(ctx context.Context, id string, params *OfflineCertificateRevokeParams) (*OfflineCertificate, error) {
	var resp DataResponse[OfflineCertificate]
	err := s.client.request(ctx, "POST", "/offline-certificates/"+id+"/revoke", params, &resp)
	return &resp.Data, err
}

// Reissue reissues an offline certificate.
func (s *OfflineCertificateService) Reissue(ctx context.Context, id string) (*OfflineCertificate, error) {
	var resp DataResponse[OfflineCertificate]
	err := s.client.request(ctx, "POST", "/offline-certificates/"+id+"/reissue", nil, &resp)
	return &resp.Data, err
}
