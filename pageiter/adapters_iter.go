package pageiter

import (
	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/charge"
	"github.com/stripe/stripe-go/v82/customer"
	"github.com/stripe/stripe-go/v82/invoice"
	"github.com/stripe/stripe-go/v82/paymentintent"
	"github.com/stripe/stripe-go/v82/subscription"
)

// The constructors below adapt the resource iterators returned by the older,
// package-level list functions. Unlike the sequence-backed iterators they do
// not need to be closed, and they expose the current page through List and
// Meta.

// FromCustomerIter returns an Iterator over the customers of it.
func FromCustomerIter(it *customer.Iter) *Iterator[*stripe.Customer] {
	return New[*stripe.Customer](it)
}

// FromChargeIter returns an Iterator over the charges of it.
func FromChargeIter(it *charge.Iter) *Iterator[*stripe.Charge] {
	return New[*stripe.Charge](it)
}

// FromInvoiceIter returns an Iterator over the invoices of it.
func FromInvoiceIter(it *invoice.Iter) *Iterator[*stripe.Invoice] {
	return New[*stripe.Invoice](it)
}

// FromSubscriptionIter returns an Iterator over the subscriptions of it.
func FromSubscriptionIter(it *subscription.Iter) *Iterator[*stripe.Subscription] {
	return New[*stripe.Subscription](it)
}

// FromPaymentIntentIter returns an Iterator over the payment intents of it.
func FromPaymentIntentIter(it *paymentintent.Iter) *Iterator[*stripe.PaymentIntent] {
	return New[*stripe.PaymentIntent](it)
}
