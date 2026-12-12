package monerium

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// updateProfileFormPath is the path UpdateProfileForm sends for profileID.
const updateProfileFormPath = "/profiles/" + profileID + "/form"

func TestUpdateProfileFormRequestShape(t *testing.T) {
	personal := &PersonalForm{
		Occupation:              OccupationEmployed,
		Profession:              ProfessionInformationTechnology,
		FundOrigin:              FundOriginSalary,
		AnnualIncome:            AnnualIncomeFrom50KTo150K,
		MonthlyTurnover:         MonthlyTurnoverUnder10K,
		MonthlyTransactionCount: MonthlyTransactionCount5To50,
		Activities:              []Activity{ActivityCommerceBuying, ActivityInvestingCrypto},
		TIN:                     "AB123456C",
		TaxResidenceCountry:     "GB",
	}
	corporate := &CorporateForm{
		Service:                 "Online marketplace for handmade goods",
		Purpose:                 CorporatePurposeCollectingPayments,
		Activity:                ActivityMarketplace,
		FundOrigin:              FundOriginRevenue,
		MonthlyTurnover:         MonthlyTurnover100KTo250K,
		MonthlyTransactionCount: MonthlyTransactionCount100To250,
	}
	tests := []struct {
		name string
		req  UpdateProfileFormRequest
		body string
	}{
		{
			"personal",
			UpdateProfileFormRequest{Personal: personal},
			`{"personal":{"occupation":"OCCUPATION_EMPLOYED","profession":"PROFESSION_INFORMATION_TECHNOLOGY",` +
				`"fundOrigin":"FUND_ORIGIN_SALARY","annualIncome":"ANNUAL_INCOME_FROM_50K_TO_150K",` +
				`"monthlyTurnover":"TURNOVER_UNDER_10K","monthlyTransactionCount":"TRANSACTION_COUNT_5_TO_50",` +
				`"activities":["ACTIVITY_COMMERCE_BUYING","ACTIVITY_INVESTING_CRYPTO"],` +
				`"publicFunction":false,"fundOwner":false,"usCitizen":false,"usTaxPerson":false,` +
				`"tin":"AB123456C","taxResidenceCountry":"GB"}}`,
		},
		{
			"corporate",
			UpdateProfileFormRequest{Corporate: corporate},
			`{"corporate":{"service":"Online marketplace for handmade goods","purpose":"PURPOSE_COLLECTING_PAYMENTS",` +
				`"activity":"ACTIVITY_MARKETPLACE","fundOrigin":"FUND_ORIGIN_REVENUE",` +
				`"monthlyTurnover":"TURNOVER_100K_TO_250K","monthlyTransactionCount":"TRANSACTION_COUNT_100_TO_250"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusAccepted, "{}")
			if err := client.UpdateProfileForm(t.Context(), profileID, tt.req); err != nil {
				t.Fatalf("UpdateProfileForm error = %v", err)
			}

			assertOnboardingRequest(t, <-captured, http.MethodPatch, "form", tt.body)
		})
	}
}

func TestUpdateProfileFormConflict(t *testing.T) {
	const message = "The profile details have already been approved and need not be submitted again"
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":409,"status":"Conflict","message":"` + message + `"}`))
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithTokenSource(staticSource(captureToken)))

	err := client.UpdateProfileForm(t.Context(), profileID, UpdateProfileFormRequest{Corporate: &CorporateForm{}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusConflict || apiErr.Message != message {
		t.Errorf("APIError = %d %q, want %d %q", apiErr.StatusCode, apiErr.Message, http.StatusConflict, message)
	}
	if apiErr.Method != http.MethodPatch || apiErr.Path != updateProfileFormPath {
		t.Errorf("APIError = %s %s, want PATCH %s", apiErr.Method, apiErr.Path, updateProfileFormPath)
	}
	if calls := requests.Load(); calls != 1 {
		t.Errorf("server received %d requests, want 1", calls)
	}
}
