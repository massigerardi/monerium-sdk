package integration

import (
	"errors"
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// signedRedeemOrder returns a signed request to redeem amount EUR from w
// to iban. The message timestamp is the current minute, with zero seconds,
// so orders signed within one minute need different amounts to avoid
// Monerium's "Duplicate order" refusal.
func signedRedeemOrder(t *testing.T, w wallet, iban string, amount monerium.Amount) monerium.PlaceOrderRequest {
	t.Helper()
	order := monerium.RedeemOrder{
		Address:  w.address,
		Chain:    w.chain,
		Currency: monerium.CurrencyEUR,
		Amount:   amount,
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

// ordersWithID returns how many of the orders ListOrders returns for
// profile have the ID id. Orders with other IDs are ignored.
func ordersWithID(t *testing.T, client *monerium.Client, profile, id string) int {
	t.Helper()
	orders, err := client.ListOrders(t.Context(), &monerium.ListOrdersOptions{Profile: profile})
	if err != nil {
		t.Fatalf("ListOrders(profile %s): %v", profile, err)
	}
	count := 0
	for _, order := range orders {
		if order.ID == id {
			count++
		}
	}
	return count
}

// assertPlacedAgain fails t unless placing order id a second time with the
// same ID was refused with a 4xx or returned that same order.
func assertPlacedAgain(t *testing.T, id string, again monerium.PlaceOrderResult, err error) {
	t.Helper()
	if again.ID != id {
		t.Fatalf("PlaceOrder again ID = %s, want %s", again.ID, id)
	}
	if err != nil {
		apiErr, ok := errors.AsType[*monerium.APIError](err)
		if !ok || apiErr.StatusCode < 400 || apiErr.StatusCode >= 500 {
			t.Fatalf("PlaceOrder again (id %s): %v, want a 4xx refusal or the same order", id, err)
		}
		return
	}
	if again.Pending {
		t.Fatalf("PlaceOrder again (id %s) is pending, want the same placed order", id)
	}
	if again.DecodeError != nil {
		t.Fatalf("PlaceOrder again (id %s) DecodeError: %v", id, again.DecodeError)
	}
	if again.Order == nil {
		t.Fatalf("PlaceOrder again (id %s) returned no order", id)
	}
	if again.Order.ID != id {
		t.Fatalf("PlaceOrder again order ID = %s, want %s", again.Order.ID, id)
	}
}

func TestRedeemOrder(t *testing.T) {
	env := requireEnv(t, envClientID, envClientSecret, envChain, envPrivateKey, envRedeemIBAN)
	client := newSandboxClient(t, env)
	w := linkedWallet(t, client, env)

	request := signedRedeemOrder(t, w, env[envRedeemIBAN], "1")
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
	if order.Profile == "" {
		t.Fatalf("GetOrder(%s) returned no profile to list the order by", result.ID)
	}

	request.ID = result.ID
	again, err := client.PlaceOrder(t.Context(), request)
	assertPlacedAgain(t, result.ID, again, err)

	if count := ordersWithID(t, client, order.Profile, result.ID); count != 1 {
		t.Fatalf("ListOrders(profile %s) holds %d orders with id %s, want exactly 1", order.Profile, count, result.ID)
	}
}
