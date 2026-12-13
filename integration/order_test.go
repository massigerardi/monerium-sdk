package integration

import (
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// signedRedeemOrder returns a signed request to redeem EUR 1 from w to
// iban. The message timestamp is the current minute, with zero seconds.
func signedRedeemOrder(t *testing.T, w wallet, iban string) monerium.PlaceOrderRequest {
	t.Helper()
	order := monerium.RedeemOrder{
		Address:  w.address,
		Chain:    w.chain,
		Currency: monerium.CurrencyEUR,
		Amount:   "1",
		IBAN:     monerium.IBAN(iban),
		Details: monerium.CounterpartDetails{
			FirstName: "Sandbox",
			LastName:  "Tester",
			Country:   "IS",
		},
		At: time.Now().UTC().Truncate(time.Minute),
	}
	return order.Request(signMessage(t, w.key, order.Message()))
}

// countOrders returns how many orders ListOrders returns for address.
func countOrders(t *testing.T, client *monerium.Client, address string) int {
	t.Helper()
	orders, err := client.ListOrders(t.Context(), &monerium.ListOrdersOptions{Address: address})
	if err != nil {
		t.Fatalf("ListOrders(%s): %v", address, err)
	}
	return len(orders)
}

func TestRedeemOrder(t *testing.T) {
	env := requireEnv(t, envClientID, envClientSecret, envChain, envPrivateKey, envRedeemIBAN)
	client := newSandboxClient(t, env)
	w := linkedWallet(t, client, env)
	before := countOrders(t, client, w.address)

	request := signedRedeemOrder(t, w, env[envRedeemIBAN])
	result, err := client.PlaceOrder(t.Context(), request)
	if err != nil {
		t.Fatalf("PlaceOrder (id %s): %v", result.ID, err)
	}
	if result.Pending {
		t.Fatalf("PlaceOrder (id %s) is pending, want a placed EOA order", result.ID)
	}
	if result.DecodeError != nil {
		t.Fatalf("PlaceOrder (id %s) DecodeError: %v", result.ID, result.DecodeError)
	}
	if result.Order == nil {
		t.Fatalf("PlaceOrder (id %s) returned no order", result.ID)
	}
	if result.Order.ID != result.ID {
		t.Fatalf("PlaceOrder order ID = %s, want %s", result.Order.ID, result.ID)
	}

	order, err := client.GetOrder(t.Context(), result.ID)
	if err != nil {
		t.Fatalf("GetOrder(%s): %v", result.ID, err)
	}
	if order.ID != result.ID {
		t.Fatalf("GetOrder(%s) ID = %s", result.ID, order.ID)
	}

	request.ID = result.ID
	again, err := client.PlaceOrder(t.Context(), request)
	t.Logf("PlaceOrder again with id %s: error %v, pending %t, decode error %v, order returned %t",
		result.ID, err, again.Pending, again.DecodeError, again.Order != nil)

	if after := countOrders(t, client, w.address); after != before+1 {
		t.Fatalf("ListOrders(%s) holds %d orders, want %d (one more than before)", w.address, after, before+1)
	}
}
