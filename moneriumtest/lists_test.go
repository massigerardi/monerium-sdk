package moneriumtest_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/moneriumtest"
)

// assertItems checks that a list call returned want without error.
func assertItems[T any](t *testing.T, got []T, err error, want []T) {
	t.Helper()
	if err != nil {
		t.Fatalf("list error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("list = %+v, want %+v", got, want)
	}
}

func TestProfileList(t *testing.T) {
	srv := startServer(t)
	want := []monerium.ProfileSummary{{ID: "p1", Kind: monerium.ProfileKindPersonal, Name: "Jane Doe", State: monerium.ProfileStateApproved}}
	srv.Respond(http.MethodGet, "/profiles", http.StatusOK, moneriumtest.ProfileList{Profiles: want})
	got, err := newPartnerClient(t, srv).ListProfiles(context.Background(), nil)
	assertItems(t, got, err, want)
}

func TestAddressList(t *testing.T) {
	srv := startServer(t)
	want := []monerium.Address{{Profile: "p1", Address: "0x59cFC0Bd2a2E3d4A2C3cA4E3A4C2A3D2E3F4A5B6", Chains: []monerium.Chain{monerium.ChainGnosis}}}
	srv.Respond(http.MethodGet, "/addresses", http.StatusOK, moneriumtest.AddressList{Addresses: want})
	got, err := newPartnerClient(t, srv).ListAddresses(context.Background(), &monerium.ListAddressesOptions{Profile: "p1"})
	assertItems(t, got, err, want)
}

func TestIBANList(t *testing.T) {
	srv := startServer(t)
	want := []monerium.IBANDetails{{
		IBAN: "GR1601101250000000012300695", Name: "Jane Doe", BIC: "EAPFESM2XXX", Profile: "p1",
		Address: "0x59cFC0Bd2a2E3d4A2C3cA4E3A4C2A3D2E3F4A5B6", Chain: monerium.ChainGnosis, State: monerium.IBANStateApproved,
	}}
	srv.Respond(http.MethodGet, "/ibans", http.StatusOK, moneriumtest.IBANList{IBANs: want})
	got, err := newPartnerClient(t, srv).ListIBANs(context.Background(), nil)
	assertItems(t, got, err, want)
}

func TestOrderList(t *testing.T) {
	srv := startServer(t)
	want := []monerium.Order{sampleOrder("o1")}
	srv.Respond(http.MethodGet, "/orders", http.StatusOK, moneriumtest.OrderList{Orders: want})
	got, err := newPartnerClient(t, srv).ListOrders(context.Background(), &monerium.ListOrdersOptions{State: monerium.OrderStateProcessed})
	assertItems(t, got, err, want)
}

func TestCountryList(t *testing.T) {
	srv := startServer(t)
	want := []monerium.Country{{Name: "Iceland", Code: "IS", Nationality: monerium.CountryRiskLow, Residency: monerium.CountryRiskLow}}
	srv.Respond(http.MethodGet, "/countries", http.StatusOK, moneriumtest.CountryList{Countries: want})
	got, err := newPartnerClient(t, srv).ListCountries(context.Background())
	assertItems(t, got, err, want)
}

func TestWebhookSubscriptionList(t *testing.T) {
	srv := startServer(t)
	want := []monerium.WebhookSubscription{{
		ID: "w1", URL: "https://example.com/hooks", Types: []monerium.WebhookEventType{monerium.WebhookEventOrderCreated},
		State: monerium.WebhookSubscriptionStateActive,
	}}
	srv.Respond(http.MethodGet, "/webhooks", http.StatusOK, moneriumtest.WebhookSubscriptionList{Subscriptions: want})
	got, err := newPartnerClient(t, srv).ListWebhookSubscriptions(context.Background())
	assertItems(t, got, err, want)
}
