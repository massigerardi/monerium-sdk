package monerium_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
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

func ExampleClient_AuthCodeURL() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
			RedirectURL:  "https://app.example.com/callback",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	request, err := client.AuthCodeURL(monerium.AuthCodeOptions{
		Address:   "0x59cffEC9a4E2b1e1C3A5F0dDa4bE5d1A56A1A1A1",
		Signature: "0xsignature-of-the-link-address-message",
		Chain:     monerium.ChainSepolia,
	})
	if err != nil {
		log.Fatal(err)
	}
	// Store request.State and request.Verifier in the user's session, then
	// redirect the user to request.URL.
	authorizeURL, err := url.Parse(request.URL)
	if err != nil {
		log.Fatal(err)
	}
	query := authorizeURL.Query()
	fmt.Println(authorizeURL.Scheme + "://" + authorizeURL.Host + authorizeURL.Path)
	fmt.Println(query.Get("code_challenge_method"))
	fmt.Println(query.Get("address"))
	fmt.Println(query.Get("chain"))
	// Output:
	// https://api.monerium.dev/auth
	// S256
	// 0x59cffEC9a4E2b1e1C3A5F0dDa4bE5d1A56A1A1A1
	// sepolia
}

func ExampleClient_Exchange() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
			RedirectURL:  "https://app.example.com/callback",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// After checking the callback's state against the stored State:
	code := "code-from-the-callback"
	verifier := "verifier-from-the-session"
	token, err := client.Exchange(context.Background(), code, verifier)
	if err != nil {
		log.Fatal(err)
	}
	// Store token.AccessToken and token.RefreshToken securely; never log the
	// token, because it prints both with %v.
	fmt.Println(token.Expiry.After(time.Now()))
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
