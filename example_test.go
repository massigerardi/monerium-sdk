package monerium_test

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleNewClient() {
	client, err := monerium.NewClient(monerium.Sandbox)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client != nil)
	// Output: true
}

func ExampleWithHTTPClient() {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithHTTPClient(httpClient),
		monerium.WithUserAgent("myapp/1.0"),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client != nil)
	// Output: true
}

func ExampleWithCredentials() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(client != nil)
	// Output: true
}

func ExampleAPIError() {
	err := fmt.Errorf("create order: %w", &monerium.APIError{
		StatusCode: http.StatusBadRequest,
		Code:       400,
		Status:     "Bad Request",
		Message:    "Validation failed",
		Errors:     map[string]string{"amount": "must be positive"},
		Method:     http.MethodPost,
		Path:       "/orders",
	})
	var apiErr *monerium.APIError
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.StatusCode)
		fmt.Println("amount:", apiErr.Errors["amount"])
	}
	fmt.Println(errors.Is(err, monerium.ErrValidation))
	fmt.Println(err)
	// Output:
	// 400
	// amount: must be positive
	// true
	// create order: monerium: POST /orders: 400 Bad Request: Validation failed
}
