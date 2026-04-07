# Niyantra Commerce Go SDK - TODO

## Phase 1: Core SDK (Complete)

### 1.1 Project Setup
- [x] Initialize Go module
- [x] Set up directory structure (flat package layout)
- [x] Create Makefile with test, lint, fmt, vet, tidy, build targets
- [x] Create LICENSE (MIT)
- [x] Create .gitignore

### 1.2 Type System & Models
- [x] Shared types: ListParams, ListResponse, APIError, DataResponse, Metadata
- [x] Pointer helper functions: String, Int, Int64, Bool, Float64, Time
- [x] Organization model + create/update/list params
- [x] Product model + create/update/list params
- [x] Plan model + create/update/list/compare params
- [x] Customer model + create/update/list params
- [x] Contact model + create params
- [x] License model + create/bulk-create/validate/revoke/suspend params
- [x] LicenseValidationResponse + ResolvedFeature
- [x] Activation model + activate/deactivate params
- [x] Machine model + create/update/list params
- [x] Subscription model + create/update/renew/pause/resume/cancel/change-plan/seats params
- [x] SubscriptionMutationResult + ProrationPreview
- [x] Entitlement model + create/update/list/override params
- [x] Addon model + create/update/list params
- [x] LicenseAddon + purchase params
- [x] UsageMeter model + create/update/list params
- [x] UsageReport, UsageReportBatch, UsageSummary
- [x] UsageAdjustment + UsageCredit models
- [x] Order model + LineItem + create/update/list params
- [x] Payment model + refund/reconcile params
- [x] Invoice model + list params
- [x] WebhookEndpoint + WebhookEvent models + create/update/list params
- [x] WebhookEventEnvelope + event type constants
- [x] Application + APIKey models + create/list/revoke params
- [x] OfflineCertificate model + create/verify/list/revoke params
- [x] ReferralProgram, ReferralCode, ReferralEvent models + params
- [x] CommissionPlan, Affiliate, AffiliateLink, AffiliateEvent models + params
- [x] CommissionPayout model + create/list params
- [x] AuditLog model + list params
- [x] SigningKeyResponse

### 1.3 HTTP Client
- [x] Client struct with all service namespaces
- [x] Option pattern (WithBaseURL, WithHTTPClient, WithBearerToken, etc.)
- [x] NewClient constructor with service initialization
- [x] API key authentication (X-API-Key header)
- [x] JWT bearer token authentication (Authorization header)
- [x] Organization scoping (X-Org-ID header)
- [x] Client-side rate limiting (golang.org/x/time/rate)
- [x] Automatic retry with exponential backoff for 429/5xx
- [x] Retry-After header respect
- [x] JSON request body marshaling
- [x] JSON response body unmarshaling
- [x] Error response parsing to *APIError
- [x] URL query parameter helpers (addListParams, addQueryParam)
- [x] Thread-safe org ID updates (SetOrgID)
- [x] Custom User-Agent header

### 1.4 Service Implementations
- [x] OrganizationService: List, Create, Get, Update, Delete
- [x] ProductService: List, Create, Get, Update, Delete
- [x] PlanService: List, Create, Get, Update, Delete, Compare
- [x] CustomerService: List, Create, Get, Update, Delete
- [x] ContactService: ListContacts, AddContact, DeleteContact
- [x] LicenseService: List, Create, BulkCreate, Get, Revoke, Suspend, Reactivate, Reissue, Features, Validate, ListAddons, PurchaseAddon, GetUsage, UpsertEntitlementOverride
- [x] ActivationService: Activate, DeactivateByKey, List, Get, Deactivate
- [x] MachineService: List, Create, Get, Update, Delete, Decommission
- [x] SubscriptionService: List, Create, Get, Update, Renew, Pause, Resume, Cancel, ChangePlan, UpdateSeats
- [x] EntitlementService: List, Create, Get, Update, Delete
- [x] AddonService: List, Create, Get, Update, Delete
- [x] UsageMeterService: List, Create, Get, Update, Delete
- [x] UsageService: CreateAdjustment, GrantCredits
- [x] OrderService: List, Create, Get, Update, Pay
- [x] PaymentService: List, Refund, Reconcile
- [x] InvoiceService: List, Get, Send
- [x] WebhookEndpointService: List, Create, Get, Update, Delete
- [x] WebhookEventService: List, Get, Retry
- [x] ApplicationService: List, Create, Get, Update, Delete
- [x] APIKeyService: List, Create, Get, Rotate, Revoke, Delete
- [x] OfflineCertificateService: Issue, Verify, List, Get, Approve, Revoke, Reissue
- [x] ReferralProgramService: List, Create, Get, Update, Delete
- [x] ReferralCodeService: List, Create, Get, Disable
- [x] ReferralEventService: List, Create, Get, Qualify, Reward, Reject
- [x] CommissionPlanService: List, Create, Get, Update, Delete
- [x] AffiliateService: List, Create, Get, Update, Delete, Approve, Reject, Suspend, Terminate
- [x] AffiliateLinkService: List, Create, Get, Update, Disable
- [x] AffiliateEventService: List, Create, Get, Review
- [x] CommissionPayoutService: List, Create, Get, Approve, Pay, Fail, Reverse
- [x] AuditLogService: List
- [x] SystemService: SigningKey, Health

### 1.5 Specialized Features
- [x] UsageReporter: HMAC-SHA256 signed usage report ingestion
- [x] WebhookVerifier: HMAC-SHA256 signature verification for incoming webhooks
- [x] OfflineVerifier: Ed25519 certificate verification (no network required)
- [x] Iterator: Generic pagination iterator with Collect() support

### 1.6 Documentation
- [x] README.md with full API reference
- [x] Developer guide (doc/developer-guide.md)
- [x] Example: quickstart (license management)
- [x] Example: usage_reporting (HMAC-signed)
- [x] Example: webhook_handler (signature verification)
- [x] Example: offline_verification (Ed25519)
- [x] Example: pagination (iterator)
- [x] Example: subscription_lifecycle

---

## Phase 2: Testing

### 2.1 Unit Tests
- [ ] Client construction and option tests
- [ ] Request building tests (headers, auth, URL construction)
- [ ] Error parsing tests
- [ ] Retry logic tests (429, 5xx, backoff)
- [ ] Rate limiter tests
- [ ] Query parameter building tests
- [ ] Pointer helper tests

### 2.2 Service Tests (with httptest)
- [ ] Organization CRUD tests
- [ ] Product CRUD tests
- [ ] Plan CRUD + Compare tests
- [ ] Customer CRUD + Contact tests
- [ ] License CRUD + Validate + BulkCreate tests
- [ ] Activation Activate/Deactivate tests
- [ ] Machine CRUD + Decommission tests
- [ ] Subscription lifecycle tests (create, renew, pause, resume, cancel, change-plan, seats)
- [ ] Entitlement CRUD + Override tests
- [ ] Addon CRUD + Purchase tests
- [ ] UsageMeter CRUD tests
- [ ] Usage Adjustment + Credit tests
- [ ] Order CRUD + Pay tests
- [ ] Payment List + Refund + Reconcile tests
- [ ] Invoice List + Get + Send tests
- [ ] Webhook Endpoint CRUD tests
- [ ] Webhook Event List + Get + Retry tests
- [ ] Application + APIKey CRUD tests
- [ ] OfflineCertificate lifecycle tests
- [ ] Referral Program/Code/Event tests
- [ ] Affiliate/Link/Event/Payout tests
- [ ] AuditLog List tests
- [ ] System SigningKey + Health tests

### 2.3 Specialized Feature Tests
- [ ] UsageReporter HMAC signature generation tests
- [ ] UsageReporter retry behavior tests
- [ ] WebhookVerifier signature verification tests
- [ ] WebhookVerifier timestamp tolerance tests
- [ ] WebhookVerifier edge cases (missing headers, expired, tampered)
- [ ] OfflineVerifier Ed25519 verification tests
- [ ] OfflineVerifier expiry + grace period tests
- [ ] OfflineVerifier machine fingerprint matching tests
- [ ] Iterator pagination tests (empty, single page, multi-page)
- [ ] Iterator error handling tests
- [ ] Iterator Collect() tests

### 2.4 Integration Tests
- [ ] Set up test fixtures and helpers
- [ ] End-to-end license lifecycle test (create -> validate -> activate -> deactivate)
- [ ] End-to-end subscription lifecycle test
- [ ] End-to-end usage reporting test
- [ ] End-to-end webhook delivery test

---

## Phase 3: Enhancements

### 3.1 Observability
- [ ] Structured logging interface (pluggable slog handler)
- [ ] Request/response debug logging (when WithDebug enabled)
- [ ] Request timing metrics
- [ ] Retry attempt logging
- [ ] OpenTelemetry span integration (optional dependency)

### 3.2 Advanced Client Features
- [ ] Request middleware/interceptor support
- [ ] Custom header injection per-request
- [ ] Proxy support (HTTP_PROXY, HTTPS_PROXY)
- [ ] Connection keep-alive tuning
- [ ] Configurable max retries and backoff parameters
- [ ] Idempotency key auto-generation for POST requests
- [ ] Request ID propagation (X-Request-ID)

### 3.3 Developer Experience
- [ ] godoc examples for all major types and methods
- [ ] Typed event data for webhook handling (type-switch helpers)
- [ ] Builder pattern for complex params (optional)
- [ ] Batch operation helpers (parallel license creation)
- [ ] CLI tool for SDK testing/exploration
- [ ] Contributing guide (CONTRIBUTING.md)

### 3.4 Additional Helpers
- [ ] Machine fingerprint generation utility (cross-platform)
- [ ] License key format validator (XXXX-XXXX-XXXX-XXXX regex)
- [ ] Offline certificate caching/storage helper
- [ ] Webhook event router (type-safe event dispatch)
- [ ] Subscription proration calculator (client-side preview)

---

## Phase 4: CI/CD & Release

### 4.1 CI Pipeline
- [ ] GitHub Actions workflow: lint, test, build on Go 1.22+
- [ ] Test coverage reporting (codecov or similar)
- [ ] Race condition detection (go test -race)
- [ ] Dependency vulnerability scanning (govulncheck)
- [ ] golangci-lint configuration (.golangci.yml)

### 4.2 Release Management
- [ ] Semantic versioning with git tags
- [ ] Changelog generation (CHANGELOG.md)
- [ ] Go module proxy verification
- [ ] Release automation (goreleaser or manual)
- [ ] pkg.go.dev documentation verification

### 4.3 Quality Gates
- [ ] Minimum 80% test coverage
- [ ] Zero linter warnings
- [ ] API compatibility checks (apidiff)
- [ ] Breaking change detection between releases
- [ ] Security audit of crypto operations

---

## Phase 5: Advanced Features

### 5.1 Code Generation
- [ ] OpenAPI spec-driven code generation pipeline
- [ ] Auto-generate models from Commerce server's Go types
- [ ] Sync SDK types with server schema changes
- [ ] Generated mock implementations for testing

### 5.2 Performance
- [ ] Connection pooling benchmarks
- [ ] Concurrent request throughput benchmarks
- [ ] Memory allocation profiling
- [ ] Large batch operation optimization
- [ ] Response streaming for large lists

### 5.3 Ecosystem
- [ ] gRPC client support (when Commerce adds gRPC)
- [ ] GraphQL client support (when Commerce adds GraphQL)
- [ ] Event streaming / SSE client (real-time updates)
- [ ] Multi-region client with failover
- [ ] Admin SDK variant (higher-level abstractions)
