package commerce

import "time"

// OfflineCertificate represents a certificate for offline license verification.
type OfflineCertificate struct {
	ID                  string    `json:"id"`
	LicenseID           string    `json:"license_id"`
	MachineID           string    `json:"machine_id"`
	Certificate         string    `json:"certificate"`
	CertificateHash     string    `json:"certificate_hash"`
	PolicyDurationHours int       `json:"policy_duration_hours"`
	GraceHours          int       `json:"grace_hours"`
	Status              string    `json:"status"`
	IssuedAt            time.Time `json:"issued_at"`
	ExpiresAt           time.Time `json:"expires_at"`
	LastVerifiedAt      *string   `json:"last_verified_at,omitempty"`
	RequiresApproval    bool      `json:"requires_approval"`
	ApprovedBy          *string   `json:"approved_by,omitempty"`
	ApprovedAt          *string   `json:"approved_at,omitempty"`
	RevokedBy           *string   `json:"revoked_by,omitempty"`
	RevokedAt           *string   `json:"revoked_at,omitempty"`
	RevokeReason        *string   `json:"revoke_reason,omitempty"`
	Metadata            Metadata  `json:"metadata,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// OfflineCertificateCreateParams are the parameters for issuing an offline certificate.
type OfflineCertificateCreateParams struct {
	LicenseID           string   `json:"license_id"`
	MachineID           string   `json:"machine_id"`
	PolicyDurationHours *int     `json:"policy_duration_hours,omitempty"`
	GraceHours          *int     `json:"grace_hours,omitempty"`
	Metadata            Metadata `json:"metadata,omitempty"`
}

// OfflineCertificateVerifyParams are the parameters for verifying a certificate.
type OfflineCertificateVerifyParams struct {
	Certificate string `json:"certificate"`
}

// OfflineCertificateVerifyResponse is the response from certificate verification.
type OfflineCertificateVerifyResponse struct {
	Valid   bool                `json:"valid"`
	Cert    *OfflineCertificate `json:"certificate,omitempty"`
	Error   string              `json:"error,omitempty"`
}

// OfflineCertificateListParams are the parameters for listing certificates.
type OfflineCertificateListParams struct {
	ListParams
	LicenseID *string `json:"license_id,omitempty"`
	MachineID *string `json:"machine_id,omitempty"`
}

// OfflineCertificateRevokeParams are the parameters for revoking a certificate.
type OfflineCertificateRevokeParams struct {
	Reason string `json:"reason"`
}
