package monerium_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleRedeemOrder() {
	order := monerium.RedeemOrder{
		Address:  "0x59cFC8E5B4A3A1E1F1b6A2f5E7e0C9B1d2a3F4e5",
		Chain:    monerium.ChainSepolia,
		Currency: monerium.CurrencyEUR,
		Amount:   "1.23",
		IBAN:     "ee12 7310 1381 5551 2606 6826 02",
		Details: monerium.CounterpartDetails{
			FirstName: "Jane",
			LastName:  "Doe",
			Country:   "IS",
		},
		At: time.Date(2024, time.July, 12, 12, 2, 49, 0, time.UTC),
	}
	// Sign order.Message() with the wallet at order.Address, then build the
	// POST /orders body from the same value:
	//
	//	body := order.Request(signature)
	fmt.Println(order.Message())
	// Output: Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z
}

func ExampleCrossChainOrder() {
	order := monerium.CrossChainOrder{
		Address:   "0x59cFC8E5B4A3A1E1F1b6A2f5E7e0C9B1d2a3F4e5",
		Chain:     monerium.ChainGnosis,
		Currency:  monerium.CurrencyEUR,
		Amount:    "1.23",
		ToAddress: "0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760",
		ToChain:   monerium.ChainEthereum,
		At:        time.Date(2024, time.July, 12, 12, 2, 49, 0, time.UTC),
	}
	// Sign order.Message() with the wallet at order.Address, then build the
	// POST /orders body from the same value:
	//
	//	body := order.Request(signature)
	fmt.Println(order.Message())
	// Output: Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z
}

func ExampleClient_PlaceOrder() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Validate what goes into the signed message before showing it to the
	// user: the amount (plus your own limits), the IBAN, and that the
	// address is the user's linked wallet address.
	amount, err := monerium.ParseAmount("1.23")
	if err != nil {
		log.Fatal(err)
	}
	iban := monerium.NormalizeIBAN("GB82 WEST 1234 5698 7654 32")
	if !iban.Valid() {
		log.Fatal("invalid IBAN")
	}
	order := monerium.RedeemOrder{
		Address:  "0x-your-linked-wallet-address",
		Chain:    monerium.ChainSepolia,
		Currency: monerium.CurrencyEUR,
		Amount:   amount,
		IBAN:     iban,
		Details: monerium.CounterpartDetails{
			FirstName: "Jane",
			LastName:  "Doe",
			Country:   "IS",
		},
		At: time.Now(),
	}
	// Have the user sign order.Message() with the wallet at order.Address.
	signature := "0x-signature-of-order-message"

	result, err := client.PlaceOrder(context.Background(), order.Request(signature))
	if err != nil {
		// The request is never retried. Keep result.ID and look the order
		// up by it before placing it again; a 404 soon after a timeout is
		// inconclusive. If you do place it again, set the request's ID to
		// result.ID so the retry carries the same order ID.
		log.Printf("place order %s: %v", result.ID, err)
		return
	}
	if result.Pending {
		fmt.Println("order", result.ID, "is waiting for its Safe/multisig signature")
		return
	}
	if result.DecodeError != nil {
		// The order may have been placed, but its body did not decode or
		// did not carry result.ID. Do not place it again; look it up by
		// result.ID.
		log.Printf("order %s placed: %v", result.ID, result.DecodeError)
		return
	}
	fmt.Println("order", result.Order.ID, "is", result.Order.State)
}

func ExampleClient_ListOrders() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	orders, err := client.ListOrders(context.Background(), &monerium.ListOrdersOptions{
		Address: "0x-your-linked-wallet-address",
		State:   monerium.OrderStateProcessed,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, order := range orders {
		fmt.Println(order.ID, order.Kind, order.Amount, order.State)
	}
}

func ExampleClient_GetOrder() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Look an order up by the ID PlaceOrder returned, for example after
	// PlaceOrder failed, before placing it again.
	order, err := client.GetOrder(context.Background(), "1f9b8a2e-3c4d-4e5f-8a6b-7c8d9e0f1a2b")
	if errors.Is(err, monerium.ErrNotFound) {
		// Soon after a failed PlaceOrder a 404 is inconclusive: Monerium may
		// still be processing the POST. Look again later or wait for the
		// order webhooks before treating the order as not placed.
		fmt.Println("order not found yet")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("order", order.ID, "is", order.State)
}

func ExampleClient_ListOrderPayments() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	payments, err := client.ListOrderPayments(context.Background(), "1f9b8a2e-3c4d-4e5f-8a6b-7c8d9e0f1a2b")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("payments:", payments.Total)
	for _, payment := range payments.Payments {
		fmt.Println(payment.Direction, payment.Type, payment.Amount, payment.Reference, payment.Meta.ProcessedAt)
	}
}

func ExampleClient_AddOrderPayment() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Issue orders are Beta and need the order.create.issue scope on the
	// application. The address must be linked to a profile with approved KYC.
	order := monerium.IssueOrder{
		Address:  "0x-your-linked-wallet-address",
		Chain:    monerium.ChainSepolia,
		Currency: monerium.CurrencyEUR,
		Amount:   "4",
		IBAN:     "EE12 7310 1381 5551 2606 6826 02",
		Details: monerium.CounterpartDetails{
			FirstName: "Jane",
			LastName:  "Doe",
			Country:   "IS",
		},
	}
	result, err := client.PlaceOrder(context.Background(), order.Request())
	if err != nil {
		// The request is never retried. Keep result.ID and look the order
		// up by it before placing it again; a 404 soon after a timeout is
		// inconclusive. If you do place it again, set the request's ID to
		// result.ID so the retry carries the same order ID.
		log.Printf("place order %s: %v", result.ID, err)
		return
	}
	if result.Pending {
		fmt.Println("order", result.ID, "was accepted without a body")
		return
	}
	if result.DecodeError != nil {
		// The order may have been placed, but its body did not decode or
		// did not carry result.ID. Do not place it again; look it up by
		// result.ID.
		log.Printf("order %s placed: %v", result.ID, result.DecodeError)
		return
	}
	updated, err := client.AddOrderPayment(context.Background(), result.ID, monerium.AddOrderPaymentRequest{
		// ExternalID is your application's own UUID for the payment it
		// received from the payer.
		ExternalID: "7d2c5f0e-1a3b-4c5d-9e6f-0a1b2c3d4e5f",
		Amount:     order.Amount,
		Currency:   order.Currency,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("order", updated.ID, "is", updated.State)
}
