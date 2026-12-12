package monerium_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleClient_CreateProfile() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	profile, err := client.CreateProfile(context.Background(), monerium.CreateProfileRequest{
		Kind: monerium.ProfileKindPersonal,
		ID:   "7b1e2c3d-4a5b-11ef-9c8d-0242ac120003",
	})
	var apiErr *monerium.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
		fmt.Println("profile already exists; fetch it with GetProfile")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(profile.ID, profile.State)
}
