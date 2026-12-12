package monerium_test

import (
	"context"
	"fmt"
	"log"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleClient_ListPendingSignatures() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	signatures, err := client.ListPendingSignatures(context.Background(), &monerium.ListPendingSignaturesOptions{
		Profile: "your-profile-id",
		Kind:    monerium.SignatureKindOrder,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pending signatures:", signatures.Total)
	for _, signature := range signatures.Pending {
		fmt.Println(signature.Kind, signature.Address, signature.Chain, signature.Message)
	}
}
