package commerce

import "time"

// Machine represents a physical or virtual machine that hosts license activations.
type Machine struct {
	ID          string    `json:"id"`
	Fingerprint string    `json:"fingerprint"`
	Hostname    *string   `json:"hostname,omitempty"`
	OS          *string   `json:"os,omitempty"`
	OSVersion   *string   `json:"os_version,omitempty"`
	Arch        *string   `json:"arch,omitempty"`
	IPAddress   *string   `json:"ip_address,omitempty"`
	Cores       *int      `json:"cores,omitempty"`
	MemoryMB    *int64    `json:"memory_mb,omitempty"`
	Metadata    Metadata  `json:"metadata,omitempty"`
	FirstSeenAt time.Time `json:"first_seen_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// MachineCreateParams are the parameters for registering a machine manually.
type MachineCreateParams struct {
	Fingerprint string   `json:"fingerprint"`
	Hostname    *string  `json:"hostname,omitempty"`
	OS          *string  `json:"os,omitempty"`
	OSVersion   *string  `json:"os_version,omitempty"`
	Arch        *string  `json:"arch,omitempty"`
	IPAddress   *string  `json:"ip_address,omitempty"`
	Cores       *int     `json:"cores,omitempty"`
	MemoryMB    *int64   `json:"memory_mb,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// MachineUpdateParams are the parameters for updating a machine.
type MachineUpdateParams struct {
	Hostname  *string  `json:"hostname,omitempty"`
	OS        *string  `json:"os,omitempty"`
	OSVersion *string  `json:"os_version,omitempty"`
	Arch      *string  `json:"arch,omitempty"`
	IPAddress *string  `json:"ip_address,omitempty"`
	Cores     *int     `json:"cores,omitempty"`
	MemoryMB  *int64   `json:"memory_mb,omitempty"`
	Metadata  Metadata `json:"metadata,omitempty"`
}

// MachineListParams are the parameters for listing machines.
type MachineListParams struct {
	ListParams
}
