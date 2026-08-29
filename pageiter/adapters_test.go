package pageiter

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	assert "github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/charge"
	"github.com/stripe/stripe-go/v82/customer"
	"github.com/stripe/stripe-go/v82/invoice"
	"github.com/stripe/stripe-go/v82/paymentintent"
	"github.com/stripe/stripe-go/v82/subscription"
	. "github.com/stripe/stripe-go/v82/testing"
)

func TestCustomers(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	it := Customers(context.TODO(), sc, &stripe.CustomerListParams{})
	defer it.Close()

	assert.True(t, it.Next())
	assert.NotNil(t, it.Current())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
}

func TestCharges(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	it := Charges(context.TODO(), sc, &stripe.ChargeListParams{})
	defer it.Close()

	assert.True(t, it.Next())
	assert.NotNil(t, it.Current())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
}

func TestInvoices(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	it := Invoices(context.TODO(), sc, &stripe.InvoiceListParams{})
	defer it.Close()

	assert.True(t, it.Next())
	assert.NotNil(t, it.Current())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
}

func TestSubscriptions(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	it := Subscriptions(context.TODO(), sc, &stripe.SubscriptionListParams{})
	defer it.Close()

	assert.True(t, it.Next())
	assert.NotNil(t, it.Current())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
}

func TestPaymentIntents(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	it := PaymentIntents(context.TODO(), sc, &stripe.PaymentIntentListParams{})
	defer it.Close()

	assert.True(t, it.Next())
	assert.NotNil(t, it.Current())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
}

func TestFromCustomerIter(t *testing.T) {
	it := FromCustomerIter(customer.List(&stripe.CustomerListParams{}))

	assert.True(t, it.Next())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
	assert.NotNil(t, it.Meta())
	assert.IsType(t, &stripe.CustomerList{}, it.List())
}

func TestFromChargeIter(t *testing.T) {
	it := FromChargeIter(charge.List(&stripe.ChargeListParams{}))

	assert.True(t, it.Next())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
	assert.IsType(t, &stripe.ChargeList{}, it.List())
}

func TestFromInvoiceIter(t *testing.T) {
	it := FromInvoiceIter(invoice.List(&stripe.InvoiceListParams{}))

	assert.True(t, it.Next())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
	assert.IsType(t, &stripe.InvoiceList{}, it.List())
}

func TestFromSubscriptionIter(t *testing.T) {
	it := FromSubscriptionIter(subscription.List(&stripe.SubscriptionListParams{}))

	assert.True(t, it.Next())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
	assert.IsType(t, &stripe.SubscriptionList{}, it.List())
}

func TestFromPaymentIntentIter(t *testing.T) {
	it := FromPaymentIntentIter(paymentintent.List(&stripe.PaymentIntentListParams{}))

	assert.True(t, it.Next())
	assert.NotEmpty(t, it.Current().ID)
	assert.NoError(t, it.Err())
	assert.IsType(t, &stripe.PaymentIntentList{}, it.List())
}

// TestAutoPagination checks that an iterator built from a v1 service keeps
// fetching pages until the list is exhausted, and that it pages forward from the
// last item it saw.
func TestAutoPagination(t *testing.T) {
	var requests []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.RawQuery)

		var body string
		switch len(requests) {
		case 1:
			body = customerListJSON(true, "cus_1", "cus_2")
		default:
			body = customerListJSON(false, "cus_3")
		}

		_, err := w.Write([]byte(body))
		assert.NoError(t, err)
	}))
	defer server.Close()

	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		URL: stripe.String(server.URL),
	})
	sc := stripe.NewClient(TestAPIKey, stripe.WithBackends(backends))

	it := Customers(context.TODO(), sc, &stripe.CustomerListParams{
		ListParams: stripe.ListParams{Limit: stripe.Int64(2)},
	})
	defer it.Close()

	got, err := it.Collect()
	assert.NoError(t, err)
	assert.Equal(t, []string{"cus_1", "cus_2", "cus_3"}, ids(got))

	assert.Equal(t, []string{"limit=2", "limit=2&starting_after=cus_2"}, requests)
}

func customerListJSON(hasMore bool, ids ...string) string {
	data := ""
	for i, id := range ids {
		if i > 0 {
			data += ","
		}
		data += fmt.Sprintf(`{"id": %q, "object": "customer"}`, id)
	}
	return fmt.Sprintf(
		`{"object": "list", "url": "/v1/customers", "has_more": %t, "data": [%s]}`,
		hasMore, data)
}
