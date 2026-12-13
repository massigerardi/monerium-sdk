package moneriumtest_test

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/moneriumtest"
)

func ExampleNewServer() {
	srv := moneriumtest.NewServer()
	defer srv.Close()
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, monerium.Order{
		ID:     "o1",
		State:  monerium.OrderStateProcessed,
		Amount: "10.50",
	})

	// Any client ID and secret work: the server issues a token for them.
	client, err := monerium.NewClient(srv.Environment(),
		monerium.WithCredentials(monerium.Credentials{ClientID: "id", ClientSecret: "secret"}))
	if err != nil {
		log.Fatal(err)
	}
	order, err := client.GetOrder(context.Background(), "o1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(order.State, order.Amount)
	// Output: processed 10.50
}
