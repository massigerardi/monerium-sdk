package monerium_test

import (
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
