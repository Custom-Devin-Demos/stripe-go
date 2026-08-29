package pageiter

import (
	"errors"
	"testing"

	assert "github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v82"
)

var errTest = errors.New("test error")

// testSource is a Source backed by a fixed slice of items. It deliberately does
// not implement metaSource, so that it also covers the case of a source without
// pagination metadata.
type testSource struct {
	items []interface{}
	err   error
	cur   interface{}
	pos   int
}

func (s *testSource) Next() bool {
	if s.pos >= len(s.items) {
		s.cur = nil
		return false
	}
	s.cur = s.items[s.pos]
	s.pos++
	return true
}

func (s *testSource) Current() interface{} { return s.cur }
func (s *testSource) Err() error           { return s.err }

// testMetaSource is a Source that also exposes pagination metadata, like
// *stripe.Iter does.
type testMetaSource struct {
	testSource
	list stripe.ListContainer
	meta *stripe.ListMeta
}

func (s *testMetaSource) List() stripe.ListContainer { return s.list }
func (s *testMetaSource) Meta() *stripe.ListMeta     { return s.meta }

func customers(ids ...string) []interface{} {
	items := make([]interface{}, len(ids))
	for i, id := range ids {
		items[i] = &stripe.Customer{ID: id}
	}
	return items
}

func ids(cs []*stripe.Customer) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}

func TestIteratorEmpty(t *testing.T) {
	it := New[*stripe.Customer](&testSource{})

	assert.False(t, it.Next())
	assert.Nil(t, it.Current())
	assert.NoError(t, it.Err())
}

func TestIteratorEmptyErr(t *testing.T) {
	it := New[*stripe.Customer](&testSource{err: errTest})

	assert.False(t, it.Next())
	assert.Equal(t, errTest, it.Err())
}

func TestIteratorYieldsTypedItems(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1", "cus_2")})

	assert.Nil(t, it.Current())

	assert.True(t, it.Next())
	assert.Equal(t, "cus_1", it.Current().ID)

	assert.True(t, it.Next())
	assert.Equal(t, "cus_2", it.Current().ID)

	assert.False(t, it.Next())
	assert.Nil(t, it.Current())
	assert.NoError(t, it.Err())
}

func TestIteratorItemsThenErr(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1"), err: errTest})

	got, err := it.Collect()
	assert.Equal(t, []string{"cus_1"}, ids(got))
	assert.Equal(t, errTest, err)
	assert.Equal(t, errTest, it.Err())
}

func TestIteratorStopsAfterErr(t *testing.T) {
	src := &testSource{items: customers("cus_1"), err: errTest}
	it := New[*stripe.Customer](src)

	assert.True(t, it.Next())
	assert.False(t, it.Next())

	// Once the iteration has ended the source is left alone, even if it would
	// happily keep going.
	src.items = append(src.items, customers("cus_2")...)
	assert.False(t, it.Next())
	assert.Equal(t, errTest, it.Err())
}

func TestIteratorTypeMismatch(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: []interface{}{&stripe.Charge{ID: "ch_1"}}})

	assert.False(t, it.Next())
	assert.Nil(t, it.Current())

	var typeErr *TypeError
	assert.True(t, errors.As(it.Err(), &typeErr))
	assert.Equal(t, "*stripe.Customer", typeErr.Expected)
	assert.Equal(t, "*stripe.Charge", typeErr.Actual)
	assert.Equal(t,
		"pageiter: source yielded *stripe.Charge, expected *stripe.Customer",
		typeErr.Error())
}

func TestIteratorCollect(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1", "cus_2", "cus_3")})

	got, err := it.Collect()
	assert.NoError(t, err)
	assert.Equal(t, []string{"cus_1", "cus_2", "cus_3"}, ids(got))

	// A second call returns nothing, since the iterator has been consumed.
	got, err = it.Collect()
	assert.NoError(t, err)
	assert.Empty(t, got)
}

func TestIteratorAll(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1", "cus_2")})

	var got []*stripe.Customer
	it.All()(func(c *stripe.Customer) bool {
		got = append(got, c)
		return true
	})

	assert.Equal(t, []string{"cus_1", "cus_2"}, ids(got))
	assert.NoError(t, it.Err())
}

func TestIteratorAllStopsEarly(t *testing.T) {
	src := &testSource{items: customers("cus_1", "cus_2", "cus_3")}
	it := New[*stripe.Customer](src)

	var got []*stripe.Customer
	it.All()(func(c *stripe.Customer) bool {
		got = append(got, c)
		return false
	})

	assert.Equal(t, []string{"cus_1"}, ids(got))

	// Stopping the sequence leaves the iterator usable, and doesn't read ahead
	// in the source.
	assert.True(t, it.Next())
	assert.Equal(t, "cus_2", it.Current().ID)
}

func TestIteratorAllErr(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1"), err: errTest})

	var count int
	it.All()(func(c *stripe.Customer) bool {
		count++
		return true
	})

	assert.Equal(t, 1, count)
	assert.Equal(t, errTest, it.Err())
}

func TestIteratorListAndMeta(t *testing.T) {
	list := &stripe.CustomerList{}
	meta := &stripe.ListMeta{HasMore: true, URL: "/v1/customers"}
	src := &testMetaSource{
		testSource: testSource{items: customers("cus_1")},
		list:       list,
		meta:       meta,
	}
	it := New[*stripe.Customer](src)

	assert.True(t, it.Next())
	assert.Equal(t, list, it.List())
	assert.Equal(t, meta, it.Meta())
}

func TestIteratorListAndMetaUnsupported(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1")})

	assert.True(t, it.Next())
	assert.Nil(t, it.List())
	assert.Nil(t, it.Meta())
}

func TestIteratorClose(t *testing.T) {
	it := New[*stripe.Customer](&testSource{items: customers("cus_1", "cus_2")})

	assert.True(t, it.Next())
	it.Close()

	assert.False(t, it.Next())
	assert.NoError(t, it.Err())

	// Closing twice is safe.
	it.Close()
}
