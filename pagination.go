package pushee

import "context"

// Page is one page of a cursor list: {"data": [...], "next_cursor": ...}.
type Page[T any] struct {
	Data       []T     `json:"data"`
	NextCursor *string `json:"next_cursor"`
}

// HasMore reports whether a next page may exist.
func (p *Page[T]) HasMore() bool { return p != nil && p.NextCursor != nil && *p.NextCursor != "" }

// Iter walks every item of a cursor list, fetching pages as needed:
//
//	it := client.Notifications.Iter(ctx, nil)
//	for it.Next() {
//		n := it.Current()
//	}
//	if err := it.Err(); err != nil { ... }
type Iter[T any] struct {
	ctx    context.Context
	fetch  func(ctx context.Context, cursor string) (*Page[T], error)
	items  []T
	idx    int
	cursor string
	done   bool
	cur    T
	err    error
}

func newIter[T any](ctx context.Context, cursor string, fetch func(ctx context.Context, cursor string) (*Page[T], error)) *Iter[T] {
	return &Iter[T]{ctx: ctx, fetch: fetch, cursor: cursor}
}

// Next advances to the next item. It returns false at the end or on an error.
func (it *Iter[T]) Next() bool {
	for {
		if it.err != nil {
			return false
		}
		if it.idx < len(it.items) {
			it.cur = it.items[it.idx]
			it.idx++
			return true
		}
		if it.done {
			return false
		}
		page, err := it.fetch(it.ctx, it.cursor)
		if err != nil {
			it.err = err
			return false
		}
		it.items, it.idx = page.Data, 0
		if !page.HasMore() || *page.NextCursor == it.cursor {
			it.done = true
		} else {
			it.cursor = *page.NextCursor
		}
	}
}

// Current returns the item Next moved to.
func (it *Iter[T]) Current() T { return it.cur }

// Err returns the error that stopped the iteration, if any.
func (it *Iter[T]) Err() error { return it.err }

func collect[T any](it *Iter[T]) ([]T, error) {
	var all []T
	for it.Next() {
		all = append(all, it.Current())
	}
	return all, it.Err()
}
