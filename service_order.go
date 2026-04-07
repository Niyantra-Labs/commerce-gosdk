package commerce

import "context"

// OrderService handles order-related API calls.
type OrderService struct {
	client *Client
}

// List retrieves a paginated list of orders.
func (s *OrderService) List(ctx context.Context, params *OrderListParams) (*ListResponse[Order], error) {
	path := "/orders"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.CustomerID != nil {
			path = addQueryParam(path, "customer_id", *params.CustomerID)
		}
		if params.ProductID != nil {
			path = addQueryParam(path, "product_id", *params.ProductID)
		}
	}
	var resp ListResponse[Order]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new order.
func (s *OrderService) Create(ctx context.Context, params *OrderCreateParams) (*Order, error) {
	var resp DataResponse[Order]
	err := s.client.request(ctx, "POST", "/orders", params, &resp)
	return &resp.Data, err
}

// Get retrieves an order by ID.
func (s *OrderService) Get(ctx context.Context, id string) (*Order, error) {
	var resp DataResponse[Order]
	err := s.client.request(ctx, "GET", "/orders/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates an order.
func (s *OrderService) Update(ctx context.Context, id string, params *OrderUpdateParams) (*Order, error) {
	var resp DataResponse[Order]
	err := s.client.request(ctx, "PATCH", "/orders/"+id, params, &resp)
	return &resp.Data, err
}

// Pay triggers payment for an order.
func (s *OrderService) Pay(ctx context.Context, id string) (*Order, error) {
	var resp DataResponse[Order]
	err := s.client.request(ctx, "POST", "/orders/"+id+"/pay", nil, &resp)
	return &resp.Data, err
}

// PaymentService handles payment-related API calls.
type PaymentService struct {
	client *Client
}

// List retrieves a paginated list of payments.
func (s *PaymentService) List(ctx context.Context, params *PaymentListParams) (*ListResponse[Payment], error) {
	path := "/payments"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.OrderID != nil {
			path = addQueryParam(path, "order_id", *params.OrderID)
		}
	}
	var resp ListResponse[Payment]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Refund refunds a payment (full or partial).
func (s *PaymentService) Refund(ctx context.Context, id string, params *PaymentRefundParams) (*Payment, error) {
	var resp DataResponse[Payment]
	err := s.client.request(ctx, "POST", "/payments/"+id+"/refund", params, &resp)
	return &resp.Data, err
}

// Reconcile manually reconciles a payment.
func (s *PaymentService) Reconcile(ctx context.Context, id string, params *PaymentReconcileParams) (*Payment, error) {
	var resp DataResponse[Payment]
	err := s.client.request(ctx, "POST", "/payments/"+id+"/reconcile", params, &resp)
	return &resp.Data, err
}

// InvoiceService handles invoice-related API calls.
type InvoiceService struct {
	client *Client
}

// List retrieves a paginated list of invoices.
func (s *InvoiceService) List(ctx context.Context, params *InvoiceListParams) (*ListResponse[Invoice], error) {
	path := "/invoices"
	if params != nil {
		path = addListParams(path, &params.ListParams)
		if params.CustomerID != nil {
			path = addQueryParam(path, "customer_id", *params.CustomerID)
		}
		if params.SubscriptionID != nil {
			path = addQueryParam(path, "subscription_id", *params.SubscriptionID)
		}
	}
	var resp ListResponse[Invoice]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Get retrieves an invoice by ID.
func (s *InvoiceService) Get(ctx context.Context, id string) (*Invoice, error) {
	var resp DataResponse[Invoice]
	err := s.client.request(ctx, "GET", "/invoices/"+id, nil, &resp)
	return &resp.Data, err
}

// Send sends an invoice to the customer.
func (s *InvoiceService) Send(ctx context.Context, id string) error {
	return s.client.request(ctx, "POST", "/invoices/"+id+"/send", nil, nil)
}
