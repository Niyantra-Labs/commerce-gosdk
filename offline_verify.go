package commerce

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var (
	// ErrOfflineInvalidSignature is returned when the certificate signature is invalid.
	ErrOfflineInvalidSignature = errors.New("offline: invalid certificate signature")

	// ErrOfflineCertificateExpired is returned when the certificate has expired.
	ErrOfflineCertificateExpired = errors.New("offline: certificate expired")

	// ErrOfflineMachineNotMatch is returned when the machine fingerprint doesn't match.
	ErrOfflineMachineNotMatch = errors.New("offline: machine fingerprint mismatch")

	// ErrOfflineLicenseRevoked is returned when the license in the certificate is revoked.
	ErrOfflineLicenseRevoked = errors.New("offline: license is revoked")
)

// OfflineCertificatePayload represents the signed payload inside an offline certificate.
type OfflineCertificatePayload struct {
	LicenseID    string    `json:"license_id"`
	LicenseKey   string    `json:"license_key"`
	ProductID    string    `json:"product_id"`
	CustomerID   string    `json:"customer_id"`
	MachineID    string    `json:"machine_id"`
	Fingerprint  string    `json:"fingerprint"`
	LicenseType  string    `json:"license_type"`
	Status       string    `json:"status"`
	Features     Metadata  `json:"features,omitempty"`
	IssuedAt     time.Time `json:"issued_at"`
	ExpiresAt    time.Time `json:"expires_at"`
	GraceEndAt   time.Time `json:"grace_end_at"`
}

// OfflineVerifier verifies offline certificates locally using the platform's
// Ed25519 public key without requiring network access.
//
// Usage:
//
//	// Fetch public key once (with network)
//	keyResp, _ := client.System.SigningKey(ctx)
//
//	verifier, err := commerce.NewOfflineVerifier(keyResp.PublicKey)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Verify offline (no network needed)
//	payload, err := verifier.Verify(certificateString, "machine-fingerprint")
//	if err != nil {
//	    log.Fatal("License verification failed:", err)
//	}
//
//	fmt.Println("License valid until:", payload.ExpiresAt)
type OfflineVerifier struct {
	publicKey ed25519.PublicKey
}

// NewOfflineVerifier creates a verifier from a base64-encoded Ed25519 public key.
func NewOfflineVerifier(base64PublicKey string) (*OfflineVerifier, error) {
	decoded, err := base64.StdEncoding.DecodeString(base64PublicKey)
	if err != nil {
		return nil, fmt.Errorf("offline: decode public key: %w", err)
	}

	if len(decoded) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("offline: invalid public key size: got %d, want %d", len(decoded), ed25519.PublicKeySize)
	}

	return &OfflineVerifier{
		publicKey: ed25519.PublicKey(decoded),
	}, nil
}

// NewOfflineVerifierFromBytes creates a verifier from raw Ed25519 public key bytes.
func NewOfflineVerifierFromBytes(publicKey []byte) (*OfflineVerifier, error) {
	if len(publicKey) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("offline: invalid public key size: got %d, want %d", len(publicKey), ed25519.PublicKeySize)
	}
	return &OfflineVerifier{
		publicKey: ed25519.PublicKey(publicKey),
	}, nil
}

// Verify decodes and verifies an offline certificate against the public key,
// checks expiry (including grace period), and optionally matches the machine fingerprint.
//
// The certificate string format is: base64(payload) + "." + base64(signature)
func (v *OfflineVerifier) Verify(certificate string, machineFingerprint string) (*OfflineCertificatePayload, error) {
	// Split certificate into payload and signature
	parts := splitCertificate(certificate)
	if len(parts) != 2 {
		return nil, fmt.Errorf("offline: malformed certificate: expected 2 parts, got %d", len(parts))
	}

	payloadBytes, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("offline: decode payload: %w", err)
	}

	sigBytes, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("offline: decode signature: %w", err)
	}

	// Verify Ed25519 signature
	if !ed25519.Verify(v.publicKey, payloadBytes, sigBytes) {
		return nil, ErrOfflineInvalidSignature
	}

	// Parse payload
	var payload OfflineCertificatePayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil, fmt.Errorf("offline: parse payload: %w", err)
	}

	// Check if license is revoked
	if payload.Status == "revoked" {
		return &payload, ErrOfflineLicenseRevoked
	}

	// Check expiry (with grace period)
	now := time.Now()
	if now.After(payload.GraceEndAt) {
		return &payload, ErrOfflineCertificateExpired
	}

	// Verify machine fingerprint if provided
	if machineFingerprint != "" && payload.Fingerprint != machineFingerprint {
		return &payload, ErrOfflineMachineNotMatch
	}

	return &payload, nil
}

// IsExpired checks if the certificate is expired (without grace period).
func (v *OfflineVerifier) IsExpired(payload *OfflineCertificatePayload) bool {
	return time.Now().After(payload.ExpiresAt)
}

// IsInGracePeriod checks if the certificate is past expiry but within grace period.
func (v *OfflineVerifier) IsInGracePeriod(payload *OfflineCertificatePayload) bool {
	now := time.Now()
	return now.After(payload.ExpiresAt) && now.Before(payload.GraceEndAt)
}

func splitCertificate(cert string) []string {
	for i := len(cert) - 1; i >= 0; i-- {
		if cert[i] == '.' {
			return []string{cert[:i], cert[i+1:]}
		}
	}
	return []string{cert}
}
