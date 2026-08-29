package pageiter

import (
	"sync"

	stripe "github.com/stripe/stripe-go/v82"
)

// seqItem is a single item pulled out of a [stripe.Seq2].
type seqItem[T any] struct {
	value T
	err   error
}

// seqSource turns the push-style sequences returned by the [stripe.Client]
// services into a Source that can be advanced one item at a time.
//
// The sequence is driven by a goroutine that hands items over one at a time and
// exits when the sequence is exhausted or when close is called.
type seqSource[T any] struct {
	items chan seqItem[T]
	stop  chan struct{}
	once  sync.Once
	cur   T
	err   error
}

func newSeqSource[T any](seq stripe.Seq2[T, error]) *seqSource[T] {
	src := &seqSource[T]{
		items: make(chan seqItem[T]),
		stop:  make(chan struct{}),
	}

	go func() {
		defer close(src.items)
		seq(func(value T, err error) bool {
			select {
			case src.items <- seqItem[T]{value: value, err: err}:
				return true
			case <-src.stop:
				return false
			}
		})
	}()

	return src
}

func (s *seqSource[T]) Next() bool {
	item, ok := <-s.items
	if !ok {
		return false
	}
	if item.err != nil {
		s.err = item.err
		s.close()
		return false
	}
	s.cur = item.value
	return true
}

func (s *seqSource[T]) Current() interface{} {
	return s.cur
}

func (s *seqSource[T]) Err() error {
	return s.err
}

func (s *seqSource[T]) close() {
	s.once.Do(func() { close(s.stop) })
}

// FromSeq2 adapts a sequence returned by one of the v1 list methods on
// [stripe.Client], such as sc.V1Customers.List, into an Iterator.
//
// The sequence is consumed by a background goroutine, so callers that stop
// before the iterator is exhausted must call Close to release it.
func FromSeq2[T any](seq stripe.Seq2[T, error]) *Iterator[T] {
	return New[T](newSeqSource[T](seq))
}
