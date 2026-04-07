package commerce

import "context"

// PageFunc is a function that fetches a page of results.
// It receives the current offset and limit, and returns items and total count.
type PageFunc[T any] func(ctx context.Context, offset, limit int) ([]T, int, error)

// Iterator provides automatic pagination over list endpoints.
//
// Usage:
//
//	iter := commerce.NewIterator(25, func(ctx context.Context, offset, limit int) ([]commerce.License, int, error) {
//	    resp, err := client.Licenses.List(ctx, &commerce.LicenseListParams{
//	        ListParams: commerce.ListParams{
//	            Offset: commerce.Int(offset),
//	            Limit:  commerce.Int(limit),
//	        },
//	        ProductID: commerce.String("prod_abc"),
//	    })
//	    if err != nil {
//	        return nil, 0, err
//	    }
//	    return resp.Data, resp.Total, nil
//	})
//
//	for iter.Next(ctx) {
//	    license := iter.Current()
//	    fmt.Println(license.LicenseKey)
//	}
//	if err := iter.Err(); err != nil {
//	    log.Fatal(err)
//	}
type Iterator[T any] struct {
	pageSize int
	fetch    PageFunc[T]

	// state
	offset  int
	total   int
	items   []T
	index   int
	err     error
	started bool
	done    bool
}

// NewIterator creates an Iterator that automatically pages through results.
func NewIterator[T any](pageSize int, fetch PageFunc[T]) *Iterator[T] {
	if pageSize <= 0 {
		pageSize = 25
	}
	return &Iterator[T]{
		pageSize: pageSize,
		fetch:    fetch,
	}
}

// Next advances the iterator to the next item. Returns false when there are
// no more items or an error occurred.
func (it *Iterator[T]) Next(ctx context.Context) bool {
	if it.done || it.err != nil {
		return false
	}

	// Move to next item in current page
	if it.started && it.index < len(it.items)-1 {
		it.index++
		return true
	}

	// Check if we've consumed all items
	if it.started && it.offset >= it.total {
		it.done = true
		return false
	}

	// Fetch next page
	items, total, err := it.fetch(ctx, it.offset, it.pageSize)
	if err != nil {
		it.err = err
		return false
	}

	it.started = true
	it.total = total
	it.items = items
	it.index = 0
	it.offset += len(items)

	if len(items) == 0 {
		it.done = true
		return false
	}

	return true
}

// Current returns the current item. Must be called after Next returns true.
func (it *Iterator[T]) Current() T {
	return it.items[it.index]
}

// Err returns the first error encountered during iteration.
func (it *Iterator[T]) Err() error {
	return it.err
}

// Total returns the total number of items (as reported by the server).
// Only valid after the first call to Next.
func (it *Iterator[T]) Total() int {
	return it.total
}

// Collect exhausts the iterator and returns all items.
func (it *Iterator[T]) Collect(ctx context.Context) ([]T, error) {
	var all []T
	for it.Next(ctx) {
		all = append(all, it.Current())
	}
	return all, it.Err()
}
