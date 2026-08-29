// Package pageiter provides a type-safe, auto-paginating iterator over
// Stripe's v1 list endpoints.
//
// The v1 list APIs are exposed in two shapes: the pull-style iterators built
// on [stripe.Iter], whose Current method returns an interface{} that callers
// have to type assert, and the push-style sequences returned by the services
// hanging off [stripe.Client], which are convenient to range over on Go 1.23+
// but awkward to drive step by step. Iterator wraps either of them and yields
// values of a concrete type:
//
//	it := pageiter.Customers(ctx, sc, &stripe.CustomerListParams{})
//	defer it.Close()
//	for it.Next() {
//		fmt.Println(it.Current().ID)
//	}
//	if err := it.Err(); err != nil {
//		return err
//	}
//
// Pagination happens transparently: additional pages are fetched as the
// iterator is advanced past the end of the current one. Iterators are not
// thread-safe, so a single iterator should not be consumed from multiple
// goroutines.
package pageiter

import (
	"fmt"

	stripe "github.com/stripe/stripe-go/v82"
)

// Source is the behavior Iterator needs from a v1 list iterator. It is
// implemented by [stripe.Iter] and by the resource-specific iterators that
// embed it, such as *customer.Iter.
type Source interface {
	// Next advances to the next item, returning false at the end of the list.
	Next() bool

	// Current returns the item Next advanced to.
	Current() interface{}

	// Err returns the error, if any, that ended the iteration.
	Err() error
}

// metaSource is implemented by sources that expose the pagination metadata of
// the page they are currently reading, such as [stripe.Iter].
type metaSource interface {
	List() stripe.ListContainer
	Meta() *stripe.ListMeta
}

// closeSource is implemented by sources that hold resources, such as the
// sources built by FromSeq2.
type closeSource interface {
	close()
}

// TypeError is returned by Err when a source yields an item whose type does
// not match the type the Iterator was instantiated with. It signals that the
// iterator and the source it wraps disagree about the resource being listed.
type TypeError struct {
	// Expected is the type the Iterator yields.
	Expected string

	// Actual is the type the source yielded.
	Actual string
}

func (e *TypeError) Error() string {
	return fmt.Sprintf("pageiter: source yielded %s, expected %s", e.Actual, e.Expected)
}

// Iterator steps through the items of a paginated list, yielding values of
// type T. Use New to wrap a [stripe.Iter], FromSeq2 to wrap a
// [stripe.Seq2] returned by a [stripe.Client] service, or one of the
// resource-specific constructors such as Customers.
type Iterator[T any] struct {
	src  Source
	cur  T
	err  error
	done bool
}

// New returns an Iterator yielding items of type T from src.
//
// T must match the type the source yields, which for Stripe resources is a
// pointer, for example New[*stripe.Customer]. A mismatch is reported by Err as
// a *TypeError rather than a panic.
func New[T any](src Source) *Iterator[T] {
	return &Iterator[T]{src: src}
}

// Next advances the iterator to the next item, which is then available through
// Current, fetching the next page of items if the current one is exhausted. It
// returns false when the list is exhausted or when an error occurs, in which
// case Err reports what happened.
func (it *Iterator[T]) Next() bool {
	if it.done {
		return false
	}

	var zero T

	if !it.src.Next() {
		it.done = true
		it.cur = zero
		it.err = it.src.Err()
		return false
	}

	cur, ok := it.src.Current().(T)
	if !ok {
		it.done = true
		it.cur = zero
		it.err = &TypeError{
			Expected: fmt.Sprintf("%T", zero),
			Actual:   fmt.Sprintf("%T", it.src.Current()),
		}
		return false
	}

	it.cur = cur
	return true
}

// Current returns the item the last call to Next advanced to. It returns the
// zero value of T before the first call to Next and after Next returns false.
func (it *Iterator[T]) Current() T {
	return it.cur
}

// Err returns the error, if any, that ended the iteration. It must be
// inspected after Next returns false.
func (it *Iterator[T]) Err() error {
	return it.err
}

// List returns the list object the iterator is currently reading from, or nil
// if the underlying source does not expose one. The list object changes as
// pagination progresses.
func (it *Iterator[T]) List() stripe.ListContainer {
	if src, ok := it.src.(metaSource); ok {
		return src.List()
	}
	return nil
}

// Meta returns the metadata of the page the iterator is currently reading, or
// nil if the underlying source does not expose it.
func (it *Iterator[T]) Meta() *stripe.ListMeta {
	if src, ok := it.src.(metaSource); ok {
		return src.Meta()
	}
	return nil
}

// Close releases the resources held by the iterator. It is only required for
// iterators that were not consumed to completion, and only has an effect on
// iterators built from a [stripe.Seq2]; calling it is always safe.
func (it *Iterator[T]) Close() {
	it.done = true
	if src, ok := it.src.(closeSource); ok {
		src.close()
	}
}

// Collect consumes the iterator and returns every remaining item. It returns
// the items read before the error, if one occurs.
func (it *Iterator[T]) Collect() ([]T, error) {
	var items []T
	for it.Next() {
		items = append(items, it.cur)
	}
	return items, it.err
}

// Seq is structurally identical to the standard library's iter.Seq, and is
// used as the return type of All so that the package builds on Go versions
// that predate the iter package. On Go 1.23+ a Seq can be ranged over
// directly, or converted with AllSeq if an iter.Seq is needed:
//
//	for c := range it.All() {
//		fmt.Println(c.ID)
//	}
//
// On older versions of Go, call the sequence with a yield function that
// returns true to continue iterating and false to stop.
type Seq[T any] func(yield func(T) bool)

// All returns a sequence over the remaining items of the iterator, fetching
// pages as needed. Iteration stops at the end of the list or at the first
// error; check Err once the sequence has been consumed.
func (it *Iterator[T]) All() Seq[T] {
	return func(yield func(T) bool) {
		for it.Next() {
			if !yield(it.cur) {
				return
			}
		}
	}
}
