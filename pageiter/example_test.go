package pageiter_test

import (
	"context"
	"log"

	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/customer"
	"github.com/stripe/stripe-go/v82/pageiter"
)

// Iterating over a resource with one of the resource-specific constructors.
func ExampleIterator() {
	sc := stripe.NewClient("sk_key")

	it := pageiter.Customers(context.TODO(), sc, &stripe.CustomerListParams{
		ListParams: stripe.ListParams{Limit: stripe.Int64(100)},
	})
	defer it.Close()

	for it.Next() {
		// it.Current() is a *stripe.Customer, no type assertion needed.
		log.Printf("%s %s\n", it.Current().ID, it.Current().Email)
	}
	if err := it.Err(); err != nil {
		log.Fatal(err)
	}
}

// Collect reads every remaining item of a list into a slice.
func ExampleIterator_Collect() {
	sc := stripe.NewClient("sk_key")

	it := pageiter.Invoices(context.TODO(), sc, &stripe.InvoiceListParams{
		Status: stripe.String(string(stripe.InvoiceStatusOpen)),
	})
	defer it.Close()

	invoices, err := it.Collect()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%d open invoices\n", len(invoices))
}

// All returns a sequence that can be ranged over directly on Go 1.23+:
//
//	for sub := range it.All() {
//		log.Println(sub.ID)
//	}
//
// On older versions of Go, call the sequence with a yield function.
func ExampleIterator_All() {
	sc := stripe.NewClient("sk_key")

	it := pageiter.Subscriptions(context.TODO(), sc, &stripe.SubscriptionListParams{
		Status: stripe.String(string(stripe.SubscriptionStatusActive)),
	})
	defer it.Close()

	it.All()(func(sub *stripe.Subscription) bool {
		log.Println(sub.ID)
		return true
	})
	if err := it.Err(); err != nil {
		log.Fatal(err)
	}
}

// FromSeq2 wraps any list method on stripe.Client, including the ones without a
// resource-specific constructor in this package.
func ExampleFromSeq2() {
	sc := stripe.NewClient("sk_key")

	it := pageiter.FromSeq2(sc.V1Refunds.List(context.TODO(), &stripe.RefundListParams{}))
	defer it.Close()

	for it.Next() {
		log.Println(it.Current().ID)
	}
	if err := it.Err(); err != nil {
		log.Fatal(err)
	}
}

// The older, package-level list functions return iterators that can be wrapped
// too, which additionally gives access to the metadata of the current page.
func ExampleFromCustomerIter() {
	stripe.Key = "sk_key"

	it := pageiter.FromCustomerIter(customer.List(&stripe.CustomerListParams{}))

	for it.Next() {
		log.Printf("%s (page %s)\n", it.Current().ID, it.Meta().URL)
	}
	if err := it.Err(); err != nil {
		log.Fatal(err)
	}
}
