package monerium_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/oauth2"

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

func ExampleWithTokenSource() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithTokenSource(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "token-obtained-elsewhere"})),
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

func ExampleClient_ForUser() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// The user's token, as stored after Exchange or the last refresh.
	stored := &oauth2.Token{
		AccessToken:  "stored-access-token",
		RefreshToken: "stored-refresh-token",
		Expiry:       time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	saveToken := func(ctx context.Context, tok *oauth2.Token) error {
		// Store tok for this user, replacing the stored token; never log it.
		// Returning an error fails the call that triggered the refresh.
		return nil
	}
	// Create one user client per user and reuse it for every call.
	userClient := client.ForUser(stored, saveToken)
	fmt.Println(userClient != nil)
	// Output: true
}

func ExampleClient_AuthContext() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	authContext, err := client.AuthContext(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("subject:", authContext.Auth.Subject)
	fmt.Println("default profile:", authContext.DefaultProfile)
	for _, profile := range authContext.Profiles {
		fmt.Println(profile.ID, profile.Kind, profile.State)
	}
}

func ExampleClient_ListProfiles() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	profiles, err := client.ListProfiles(context.Background(), &monerium.ListProfilesOptions{
		State: monerium.ProfileStateApproved,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, profile := range profiles {
		fmt.Println(profile.ID, profile.Kind, profile.Name)
	}
}

func ExampleClient_GetProfile() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	profile, err := client.GetProfile(context.Background(), "4f079ef8-6d26-11eb-9bc8-acde48001122")
	if err != nil {
		log.Fatal(err)
	}
	switch profile.Kind {
	case monerium.ProfileKindPersonal:
		fmt.Println("person:", profile.Name)
	case monerium.ProfileKindCorporate:
		fmt.Println("company:", profile.Name)
	default:
		fmt.Println("other profile kind:", profile.Kind)
	}
	for _, verification := range profile.Verifications {
		fmt.Println(verification.Kind, verification.State)
	}
}

func ExampleClient_CloseProfile() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{ClientID: "your-client-id", ClientSecret: "your-client-secret"}),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = client.CloseProfile(context.Background(), "4f079ef8-6d26-11eb-9bc8-acde48001122",
		monerium.CloseProfileRequest{ReasonCode: monerium.ProfileReasonCodeUserRequested})
	var apiErr *monerium.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
		fmt.Println("already closed or has pending orders:", apiErr.Message)
	} else if err != nil {
		log.Fatal(err)
	}
}

func ExampleChainFromID() {
	chain, ok := monerium.ChainFromID(100)
	fmt.Println(chain, ok)
	// Output: gnosis true
}

func ExampleChain_SandboxEquivalent() {
	chain, ok := monerium.ChainEthereum.SandboxEquivalent()
	fmt.Println(chain, ok)
	// Output: sepolia true
}

func ExampleNormalizeIBAN() {
	iban := monerium.NormalizeIBAN("ee12 7310 1381 5551 2606 6826 02")
	fmt.Println(iban)
	// Output: EE127310138155512606682602
}

func ExampleIBAN_Short() {
	iban := monerium.NormalizeIBAN("ee12 7310 1381 5551 2606 6826 02")
	fmt.Println(iban.Short())
	// Output: EE12...2602
}

func ExampleIBAN_Valid() {
	fmt.Println(monerium.NormalizeIBAN("gb82 west 1234 5698 7654 32").Valid())
	fmt.Println(monerium.IBAN("GB83WEST12345698765432").Valid())
	// Output:
	// true
	// false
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
