package commerce

import "context"

// AuditLogService handles audit log-related API calls.
type AuditLogService struct {
	client *Client
}

// List retrieves a paginated list of audit logs.
func (s *AuditLogService) List(ctx context.Context, params *AuditLogListParams) (*ListResponse[AuditLog], error) {
	path := "/audit-logs"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.Action != nil {
			path = addQueryParam(path, "action", *params.Action)
		}
		if params.TargetType != nil {
			path = addQueryParam(path, "target_type", *params.TargetType)
		}
		if params.TargetID != nil {
			path = addQueryParam(path, "target_id", *params.TargetID)
		}
		if params.ActorID != nil {
			path = addQueryParam(path, "actor_id", *params.ActorID)
		}
		if params.Severity != nil {
			path = addQueryParam(path, "severity", *params.Severity)
		}
		if params.Category != nil {
			path = addQueryParam(path, "category", *params.Category)
		}
	}
	var resp ListResponse[AuditLog]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// SystemService handles system-level API calls.
type SystemService struct {
	client *Client
}

// SigningKey exports the platform's public Ed25519 signing key.
func (s *SystemService) SigningKey(ctx context.Context) (*SigningKeyResponse, error) {
	var resp DataResponse[SigningKeyResponse]
	err := s.client.request(ctx, "GET", "/signing-key", nil, &resp)
	return &resp.Data, err
}

// Health checks if the API server is healthy.
func (s *SystemService) Health(ctx context.Context) error {
	return s.client.requestRaw(ctx, "GET", "/health", nil, nil)
}
