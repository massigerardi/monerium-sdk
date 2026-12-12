package monerium_test

import (
	"context"
	"fmt"
	"log"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleClient_LinkAddress() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Sign monerium.LinkAddressMessage with your own wallet, for example
	// with personal_sign. The SDK never signs.
	signature := "0x-your-signature-of-the-link-address-message"
	result, err := client.LinkAddress(context.Background(), monerium.LinkAddressRequest{
		Profile:   "your-profile-id",
		Address:   "0x-your-wallet-address",
		Chain:     monerium.ChainSepolia,
		Signature: signature,
	})
	if err != nil {
		log.Fatal(err)
	}
	if result.Pending {
		fmt.Println("Monerium is verifying the signature on-chain")
		return
	}
	fmt.Println("address linked")
}

func ExampleClient_ListAddresses() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	addresses, err := client.ListAddresses(context.Background(), &monerium.ListAddressesOptions{
		Profile: "your-profile-id",
		Chain:   monerium.ChainSepolia,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, address := range addresses {
		fmt.Println(address.Address, address.Chains)
	}
}
