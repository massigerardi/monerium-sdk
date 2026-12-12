package webhook

import (
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// assertNoAccessor checks that Order, Profile and IBAN each return nil and
// a "monerium: " error for event.
func assertNoAccessor(t *testing.T, event *Event) {
	t.Helper()
	order, err := event.Order()
	if order != nil {
		t.Errorf("Order() = %+v, want nil", order)
	}
	assertMoneriumError(t, "Order()", err)
	profile, err := event.Profile()
	if profile != nil {
		t.Errorf("Profile() = %+v, want nil", profile)
	}
	assertMoneriumError(t, "Profile()", err)
	iban, err := event.IBAN()
	if iban != nil {
		t.Errorf("IBAN() = %+v, want nil", iban)
	}
	assertMoneriumError(t, "IBAN()", err)
}

func TestEventOrder(t *testing.T) {
	for _, eventType := range []monerium.WebhookEventType{
		monerium.WebhookEventOrderCreated, monerium.WebhookEventOrderUpdated,
	} {
		t.Run(string(eventType), func(t *testing.T) {
			event := mustParse(t, idHeader(eventID), string(eventBody(eventType, orderData)))
			order, err := event.Order()
			if err != nil {
				t.Fatalf("Order() error = %v", err)
			}
			if order.ID != "96cb9a1c-4058-11ef-b0e6-4a2b9a5e8f10" {
				t.Errorf("Order().ID = %q, want the fixture ID", order.ID)
			}
			if order.State != monerium.OrderStateProcessed {
				t.Errorf("Order().State = %q, want %q", order.State, monerium.OrderStateProcessed)
			}
			if order.Amount != "1.23" {
				t.Errorf("Order().Amount = %q, want %q", order.Amount, "1.23")
			}
			wantPlacedAt := time.Date(2024, time.July, 12, 12, 2, 49, 123_000_000, time.UTC)
			if !order.Meta.PlacedAt.Equal(wantPlacedAt) {
				t.Errorf("Order().Meta.PlacedAt = %v, want %v", order.Meta.PlacedAt, wantPlacedAt)
			}
		})
	}
}

func TestEventProfile(t *testing.T) {
	event := mustParse(t, idHeader(eventID), string(eventBody(monerium.WebhookEventProfileUpdated, profileData)))
	profile, err := event.Profile()
	if err != nil {
		t.Fatalf("Profile() error = %v", err)
	}
	if profile.ID != "4f079ef8-6d26-11eb-9bc8-acde48001122" {
		t.Errorf("Profile().ID = %q, want the fixture ID", profile.ID)
	}
	if profile.Kind != monerium.ProfileKindPersonal {
		t.Errorf("Profile().Kind = %q, want %q", profile.Kind, monerium.ProfileKindPersonal)
	}
	if profile.State != monerium.ProfileStateApproved {
		t.Errorf("Profile().State = %q, want %q", profile.State, monerium.ProfileStateApproved)
	}
}

func TestEventIBAN(t *testing.T) {
	event := mustParse(t, idHeader(eventID), string(eventBody(monerium.WebhookEventIBANUpdated, ibanData)))
	iban, err := event.IBAN()
	if err != nil {
		t.Fatalf("IBAN() error = %v", err)
	}
	if iban.IBAN != "EE127310138155512606682602" {
		t.Errorf("IBAN().IBAN = %q, want %q", iban.IBAN, "EE127310138155512606682602")
	}
	if iban.Profile != "4f079ef8-6d26-11eb-9bc8-acde48001122" {
		t.Errorf("IBAN().Profile = %q, want the fixture profile ID", iban.Profile)
	}
	if iban.State != monerium.IBANStateApproved {
		t.Errorf("IBAN().State = %q, want %q", iban.State, monerium.IBANStateApproved)
	}
}

func TestEventAccessorTypeMismatch(t *testing.T) {
	tests := []struct {
		eventType monerium.WebhookEventType
		data      string
		accessors []string
	}{
		{monerium.WebhookEventOrderCreated, orderData, []string{"Profile", "IBAN"}},
		{monerium.WebhookEventOrderUpdated, orderData, []string{"Profile", "IBAN"}},
		{monerium.WebhookEventProfileUpdated, profileData, []string{"Order", "IBAN"}},
		{monerium.WebhookEventIBANUpdated, ibanData, []string{"Order", "Profile"}},
		{
			monerium.WebhookEventProfileError,
			`{"id":"4f079ef8-6d26-11eb-9bc8-acde48001122","kind":"personal","errors":[{"field":"x","reason":"y"}]}`,
			[]string{"Order", "Profile", "IBAN"},
		},
	}
	for _, test := range tests {
		t.Run(string(test.eventType), func(t *testing.T) {
			event := mustParse(t, idHeader(eventID), string(eventBody(test.eventType, test.data)))
			for _, accessor := range test.accessors {
				assertAccessorFails(t, event, accessor)
			}
		})
	}
}

func TestEventAccessorBadData(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"null", `{"type":"order.updated","data":null}`},
		{"absent", `{"type":"order.updated"}`},
		{"string", `{"type":"order.updated","data":"x"}`},
		{"array", `{"type":"order.updated","data":[1]}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := mustParse(t, idHeader(eventID), test.body)
			assertAccessorFails(t, event, "Order")
		})
	}
}

func TestEventAccessorErrorNamesType(t *testing.T) {
	event := mustParse(t, idHeader(eventID), string(eventBody(monerium.WebhookEventIBANUpdated, ibanData)))
	_, err := event.Order()
	want := `monerium: webhook event type "iban.updated" has no Order data`
	if err == nil || err.Error() != want {
		t.Errorf("Order() error = %v, want %q", err, want)
	}
}

// assertAccessorFails checks that the accessor named accessor returns nil
// and a "monerium: " error for event.
func assertAccessorFails(t *testing.T, event *Event, accessor string) {
	t.Helper()
	var (
		isNil bool
		err   error
	)
	switch accessor {
	case "Order":
		var order *monerium.Order
		order, err = event.Order()
		isNil = order == nil
	case "Profile":
		var profile *monerium.Profile
		profile, err = event.Profile()
		isNil = profile == nil
	case "IBAN":
		var iban *monerium.IBANDetails
		iban, err = event.IBAN()
		isNil = iban == nil
	default:
		t.Fatalf("unknown accessor %q", accessor)
	}
	if !isNil {
		t.Errorf("%s() on %q returned a value, want nil", accessor, event.Type)
	}
	assertMoneriumError(t, accessor+"()", err)
}
