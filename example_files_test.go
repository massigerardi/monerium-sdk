package monerium_test

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleClient_UploadFile() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	document, err := os.Open("passport.pdf")
	if err != nil {
		log.Fatal(err)
	}
	file, err := client.UploadFile(context.Background(), "passport.pdf", document)
	if closeErr := document.Close(); closeErr != nil {
		log.Print(closeErr)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(file.ID)
}
