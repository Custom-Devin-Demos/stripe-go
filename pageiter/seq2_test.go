package pageiter

import (
	"testing"
	"time"

	assert "github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v82"
)

// customerSeq builds a sequence like the ones returned by the v1 services on
// [stripe.Client]: the items first, then err (if any) paired with a nil item.
// It reports how far the sequence was driven through yielded, and signals that
// it returned through done.
func customerSeq(err error, cs []*stripe.Customer) (stripe.Seq2[*stripe.Customer, error], *[]string, chan struct{}) {
	var yielded []string
	done := make(chan struct{})

	seq := func(yield func(*stripe.Customer, error) bool) {
		defer close(done)
		for _, c := range cs {
			yielded = append(yielded, c.ID)
			if !yield(c, nil) {
				return
			}
		}
		if err != nil {
			yield(nil, err)
		}
	}

	return seq, &yielded, done
}

func assertClosed(t *testing.T, done chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("sequence was never released")
	}
}

func TestFromSeq2(t *testing.T) {
	seq, _, done := customerSeq(nil, []*stripe.Customer{{ID: "cus_1"}, {ID: "cus_2"}})
	it := FromSeq2(seq)
	defer it.Close()

	got, err := it.Collect()
	assert.NoError(t, err)
	assert.Equal(t, []string{"cus_1", "cus_2"}, ids(got))
	assertClosed(t, done)
}

func TestFromSeq2Empty(t *testing.T) {
	seq, _, done := customerSeq(nil, nil)
	it := FromSeq2(seq)
	defer it.Close()

	assert.False(t, it.Next())
	assert.Nil(t, it.Current())
	assert.NoError(t, it.Err())
	assertClosed(t, done)
}

func TestFromSeq2Err(t *testing.T) {
	seq, _, done := customerSeq(errTest, []*stripe.Customer{{ID: "cus_1"}})
	it := FromSeq2(seq)
	defer it.Close()

	got, err := it.Collect()
	assert.Equal(t, []string{"cus_1"}, ids(got))
	assert.Equal(t, errTest, err)
	assertClosed(t, done)
}

func TestFromSeq2ErrOnFirstItem(t *testing.T) {
	seq, _, done := customerSeq(errTest, nil)
	it := FromSeq2(seq)
	defer it.Close()

	assert.False(t, it.Next())
	assert.Equal(t, errTest, it.Err())
	assertClosed(t, done)
}

func TestFromSeq2Lazy(t *testing.T) {
	seq, yielded, done := customerSeq(nil, []*stripe.Customer{{ID: "cus_1"}, {ID: "cus_2"}, {ID: "cus_3"}})
	it := FromSeq2(seq)

	assert.True(t, it.Next())
	assert.Equal(t, "cus_1", it.Current().ID)

	// Closing early releases the goroutine driving the sequence, so the items
	// past the one waiting to be handed over are never produced.
	it.Close()
	assertClosed(t, done)
	assert.False(t, it.Next())
	assert.Equal(t, []string{"cus_1", "cus_2"}, *yielded)
}
