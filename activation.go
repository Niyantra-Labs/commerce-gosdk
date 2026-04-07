package commerce

import "time"

// Activation represents an active license activation on a machine.
type Activation struct {
	ID                   string    `json:"id"`
	LicenseID            string    `json:"license_id"`
	MachineID            string    `json:"machine_id"`
	Status               string    `json:"status"`
	IPAddress            *string   `json:"ip_address,omitempty"`
	UserAgent            *string   `json:"user_agent,omitempty"`
	Environment          *string   `json:"environment,omitempty"`
	ActivatedAt          time.Time `json:"activated_at"`
	DeactivatedAt        *string   `json:"deactivated_at,omitempty"`
	DeactivationReason   *string   `json:"deactivation_reason,omitempty"`
	LastCheckInAt        *string   `json:"last_check_in_at,omitempty"`
	Metadata             Metadata  `json:"metadata,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// ActivateParams are the parameters for activating a license on a machine.
type ActivateParams struct {
	LicenseKey  string   `json:"license_key"`
	Fingerprint string   `json:"fingerprint"`
	Hostname    *string  `json:"hostname,omitempty"`
	OS          *string  `json:"os,omitempty"`
	OSVersion   *string  `json:"os_version,omitempty"`
	Arch        *string  `json:"arch,omitempty"`
	Cores       *int     `json:"cores,omitempty"`
	MemoryMB    *int64   `json:"memory_mb,omitempty"`
	Environment *string  `json:"environment,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// ActivateResponse is the response from an activation request.
type ActivateResponse struct {
	Activation *Activation `json:"activation,omitempty"`
	Machine    *Machine    `json:"machine,omitempty"`
	License    *License    `json:"license,omitempty"`
	Error      string      `json:"error,omitempty"`
}

// DeactivateByKeyParams deactivates by license key and machine fingerprint.
type DeactivateByKeyParams struct {
	LicenseKey  string `json:"license_key"`
	Fingerprint string `json:"fingerprint"`
	Reason      string `json:"reason,omitempty"`
}

// ActivationListParams are the parameters for listing activations.
type ActivationListParams struct {
	ListParams
	LicenseID *string `json:"license_id,omitempty"`
	MachineID *string `json:"machine_id,omitempty"`
}
