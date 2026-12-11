package monerium_test

import (
	"fmt"
	"log"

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
