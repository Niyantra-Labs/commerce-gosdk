// Package commerce provides a Go client SDK for the Niyantra Commerce platform.
//
// Niyantra Commerce is a self-hostable licensing, billing, and distribution
// platform for software vendors. This SDK enables programmatic access to all
// platform capabilities including license management, activation tracking,
// subscription lifecycle, usage metering, and more.
//
// Quick start:
//
//	client := commerce.NewClient(
//	    "sk_live_your_secret_key",
//	    commerce.WithBaseURL("https://commerce.example.com"),
//	)
//
//	// Issue a license
//	license, err := client.Licenses.Create(ctx, &commerce.LicenseCreateParams{
//	    ProductID:  "prod_abc123",
//	    CustomerID: "cust_xyz789",
//	    LicenseType: "perpetual",
//	    MaxActivations: commerce.Int(5),
//	})
//
//	// Validate a license
//	result, err := client.Licenses.Validate(ctx, &commerce.LicenseValidateParams{
//	    LicenseKey: "XXXX-XXXX-XXXX-XXXX",
//	})
package commerce

const (
	// Version is the SDK version.
	Version = "0.1.0"

	// DefaultBaseURL is the default API base URL.
	DefaultBaseURL = "http://localhost:9094"

	// APIV1Path is the v1 API path prefix.
	APIV1Path = "/api/v1"
)
