package commerce

import "context"

// ProductService handles product-related API calls.
type ProductService struct {
	client *Client
}

// List retrieves a paginated list of products.
func (s *ProductService) List(ctx context.Context, params *ProductListParams) (*ListResponse[Product], error) {
	path := "/products"
	if params != nil {
		path = addListParams(path, &params.ListParams)
	}
	var resp ListResponse[Product]
	err := s.client.request(ctx, "GET", path, nil, &resp)
	return &resp, err
}

// Create creates a new product.
func (s *ProductService) Create(ctx context.Context, params *ProductCreateParams) (*Product, error) {
	var resp DataResponse[Product]
	err := s.client.request(ctx, "POST", "/products", params, &resp)
	return &resp.Data, err
}

// Get retrieves a product by ID.
func (s *ProductService) Get(ctx context.Context, id string) (*Product, error) {
	var resp DataResponse[Product]
	err := s.client.request(ctx, "GET", "/products/"+id, nil, &resp)
	return &resp.Data, err
}

// Update updates a product.
func (s *ProductService) Update(ctx context.Context, id string, params *ProductUpdateParams) (*Product, error) {
	var resp DataResponse[Product]
	err := s.client.request(ctx, "PATCH", "/products/"+id, params, &resp)
	return &resp.Data, err
}

// Delete soft-deletes a product.
func (s *ProductService) Delete(ctx context.Context, id string) error {
	return s.client.request(ctx, "DELETE", "/products/"+id, nil, nil)
}
