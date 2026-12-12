package monerium_test

import (
	"context"
	"fmt"
	"log"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleClient_RequestIBAN() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.RequestIBAN(context.Background(), monerium.IBANRequest{
		Address: "0x-your-linked-wallet-address",
		Chain:   monerium.ChainSepolia,
	})
	if err != nil {
		log.Fatal(err)
	}
	switch result.Outcome {
	case monerium.IBANRequestCreated:
		fmt.Println("IBAN created")
	case monerium.IBANRequestPending:
		fmt.Println("IBAN requested; wait for the iban.updated webhook")
	case monerium.IBANRequestNotModified:
		fmt.Println("the profile already has an IBAN; move it instead")
	default:
		fmt.Println("unexpected outcome:", result.Outcome)
	}
}

func ExampleClient_ListIBANs() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	ibans, err := client.ListIBANs(context.Background(), &monerium.ListIBANsOptions{
		Profile: "your-profile-id",
		Chain:   monerium.ChainSepolia,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, iban := range ibans {
		fmt.Println(iban.IBAN, iban.Address, iban.Chain, iban.State)
	}
}

func ExampleClient_MoveIBAN() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = client.MoveIBAN(context.Background(), "EE12 7310 1381 5551 2606 6826 02", monerium.MoveIBANRequest{
		Address: "0x-your-other-linked-wallet-address",
		Chain:   monerium.ChainSepolia,
	})
	if err != nil {
		log.Fatal(err)
	}
}
