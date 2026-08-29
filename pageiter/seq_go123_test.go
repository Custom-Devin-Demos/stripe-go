//go:build go1.23

package pageiter

import (
	"iter"
	"testing"

	assert "github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v82"
)

func TestIteratorAllSeq(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1", "cus_2")})

	var seq iter.Seq[*stripe.Customer] = it.AllSeq()

	var got []*stripe.Customer
	seq(func(c *stripe.Customer) bool {
		got = append(got, c)
		return true
	})

	assert.Equal(t, []string{"cus_1", "cus_2"}, ids(got))
	assert.NoError(t, it.Err())
}
