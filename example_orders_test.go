package monerium_test

import (
	"fmt"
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
