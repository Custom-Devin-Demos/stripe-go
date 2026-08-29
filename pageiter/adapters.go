package pageiter

import (
	"context"

	stripe "github.com/stripe/stripe-go/v82"
)

// Customers returns an Iterator over the customers matching params.
//
// Close should be called if the iterator is not consumed to completion.
func Customers(ctx context.Context, sc *stripe.Client, params *stripe.CustomerListParams) *Iterator[*stripe.Customer] {
	return FromSeq2(sc.V1Customers.List(ctx, params))
}

// Charges returns an Iterator over the charges matching params.
//
// Close should be called if the iterator is not consumed to completion.
func Charges(ctx context.Context, sc *stripe.Client, params *stripe.ChargeListParams) *Iterator[*stripe.Charge] {
	return FromSeq2(sc.V1Charges.List(ctx, params))
}

// Invoices returns an Iterator over the invoices matching params.
//
// Close should be called if the iterator is not consumed to completion.
func Invoices(ctx context.Context, sc *stripe.Client, params *stripe.InvoiceListParams) *Iterator[*stripe.Invoice] {
	return FromSeq2(sc.V1Invoices.List(ctx, params))
}

// Subscriptions returns an Iterator over the subscriptions matching params.
//
// Close should be called if the iterator is not consumed to completion.
func Subscriptions(ctx context.Context, sc *stripe.Client, params *stripe.SubscriptionListParams) *Iterator[*stripe.Subscription] {
	return FromSeq2(sc.V1Subscriptions.List(ctx, params))
}

// PaymentIntents returns an Iterator over the payment intents matching params.
//
// Close should be called if the iterator is not consumed to completion.
func PaymentIntents(ctx context.Context, sc *stripe.Client, params *stripe.PaymentIntentListParams) *Iterator[*stripe.PaymentIntent] {
	return FromSeq2(sc.V1PaymentIntents.List(ctx, params))
}
