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

func ExampleClient_ShareProfileKYC() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = client.ShareProfileKYC(context.Background(), "7b1e2c3d-4a5b-11ef-9c8d-0242ac120003",
		monerium.ShareProfileKYCRequest{Kind: monerium.ProfileKindPersonal, Token: "sumsub-applicant-token"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("shared; wait for the profile.updated webhook")
}

func ExampleClient_UpdateProfileForm() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	form := &monerium.PersonalForm{
		Occupation:              monerium.OccupationEmployed,
		Profession:              monerium.ProfessionInformationTechnology,
		FundOrigin:              monerium.FundOriginSalary,
		AnnualIncome:            monerium.AnnualIncomeFrom50KTo150K,
		MonthlyTurnover:         monerium.MonthlyTurnoverUnder10K,
		MonthlyTransactionCount: monerium.MonthlyTransactionCount5To50,
		Activities:              []monerium.Activity{monerium.ActivityInvestingCrypto},
		TIN:                     "AB123456C",
		TaxResidenceCountry:     "GB",
	}
	err = client.UpdateProfileForm(context.Background(), "7b1e2c3d-4a5b-11ef-9c8d-0242ac120003",
		monerium.UpdateProfileFormRequest{Personal: form})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("form submitted")
}

func ExampleClient_ListCountries() {
	client, err := monerium.NewClient(monerium.Sandbox)
	if err != nil {
		log.Fatal(err)
	}
	countries, err := client.ListCountries(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, country := range countries {
		fmt.Println(country.Code, country.Residency)
	}
}
