package webhook

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// eventID is the webhook-id header of the test deliveries.
const eventID = "msg_2b4Yy9sT0bLzX8kZr1PqRwNm"

// eventTimestamp is the envelope timestamp of the test deliveries.
const eventTimestamp = "2024-07-12T12:05:01Z"

// orderData is an order.created/order.updated payload shaped like the root
// orderDetailsBody fixture.
const orderData = `{"id":"96cb9a1c-4058-11ef-b0e6-4a2b9a5e8f10","kind":"redeem",` +
	`"profile":"4f079ef8-6d26-11eb-9bc8-acde48001122",` +
	`"address":"0x59cFC408d310697f9D3598e1BE75B0157a072407","chain":"sepolia","currency":"eur","amount":"1.23",` +
	`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
	`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
	`"memo":"Invoice 42","referenceNumber":"RF18539007547034","state":"processed",` +
	`"meta":{"placedAt":"2024-07-12T12:02:49.123Z","processedAt":"2024-07-12T12:05:00Z"}}`

// profileData is a profile.updated payload shaped like the root
// personalProfileBody fixture.
const profileData = `{"id":"4f079ef8-6d26-11eb-9bc8-acde48001122","kind":"personal","name":"Jane Doe",` +
	`"state":"approved","details":{"state":"approved"},"form":{"state":"approved"},` +
	`"verifications":[{"kind":"idDocument","state":"approved"}],` +
	`"meta":{"reason":"Profile approved after review","reasonCode":"other"}}`

// ibanData is an iban.updated payload shaped like the root ibanDetailsBody
// fixture.
const ibanData = `{"iban":"EE127310138155512606682602","name":"Jane Doe","bic":"EAPFESM2XXX",` +
	`"profile":"4f079ef8-6d26-11eb-9bc8-acde48001122",` +
	`"address":"0x59cFC408d310697f9D3598e1BE75B0157a072407","chain":"ethereum","state":"approved"}`

// eventBody returns a delivery body with eventType, eventTimestamp and data.
func eventBody(eventType monerium.WebhookEventType, data string) []byte {
	return []byte(`{"type":"` + string(eventType) + `","timestamp":"` + eventTimestamp + `","data":` + data + `}`)
}

// idHeader returns a header carrying only webhook-id.
func idHeader(id string) http.Header {
	header := http.Header{}
	header.Set("webhook-id", id)
	return header
}

// mustParse parses header and body or fails the test.
func mustParse(t *testing.T, header http.Header, body string) *Event {
	t.Helper()
	event, err := Parse(header, []byte(body))
	if err != nil {
		t.Fatalf("Parse(%s) error = %v", body, err)
	}
	return event
}

// assertMoneriumError checks that err is set and its message starts with
// "monerium: ".
func assertMoneriumError(t *testing.T, call string, err error) {
	t.Helper()
	if err == nil || !strings.HasPrefix(err.Error(), "monerium: ") {
		t.Errorf("%s error = %v, want one starting with %q", call, err, "monerium: ")
	}
}

func TestParseEnvelopeFields(t *testing.T) {
	event := mustParse(t, idHeader(eventID), string(eventBody(monerium.WebhookEventOrderUpdated, orderData)))

	if event.ID != eventID {
		t.Errorf("ID = %q, want the webhook-id header %q", event.ID, eventID)
	}
	if event.Type != monerium.WebhookEventOrderUpdated {
		t.Errorf("Type = %q, want %q", event.Type, monerium.WebhookEventOrderUpdated)
	}
	if string(event.Data) != orderData {
		t.Errorf("Data = %s, want %s", event.Data, orderData)
	}
}

func TestParseTimestamp(t *testing.T) {
	tests := []struct {
		name      string
		timestamp string
		want      time.Time
	}{
		{"whole seconds", `"2024-07-12T12:05:01Z"`, time.Date(2024, time.July, 12, 12, 5, 1, 0, time.UTC)},
		{"fractional seconds", `"2024-07-12T12:05:01.123456Z"`, time.Date(2024, time.July, 12, 12, 5, 1, 123_456_000, time.UTC)},
		{"offset", `"2024-07-12T14:05:01+02:00"`, time.Date(2024, time.July, 12, 12, 5, 1, 0, time.UTC)},
		{"not RFC 3339", `"12/07/2024"`, time.Time{}},
		{"date only", `"2024-07-12"`, time.Time{}},
		{"null", `null`, time.Time{}},
		{"number", `1720785901`, time.Time{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := `{"type":"order.updated","timestamp":` + test.timestamp + `,"data":` + orderData + `}`
			event := mustParse(t, idHeader(eventID), body)
			if !event.Timestamp.Equal(test.want) {
				t.Errorf("Timestamp = %v, want %v", event.Timestamp, test.want)
			}
		})
	}
}

func TestParseLenientFields(t *testing.T) {
	tests := []struct {
		name          string
		header        http.Header
		body          string
		wantID        string
		wantTimestamp bool
	}{
		{"missing timestamp", idHeader(eventID), `{"type":"order.updated","data":` + orderData + `}`, eventID, false},
		{"timestamp not RFC 3339", idHeader(eventID), `{"type":"order.updated","timestamp":"yesterday"}`, eventID, false},
		{"missing webhook-id", http.Header{}, string(eventBody(monerium.WebhookEventOrderUpdated, orderData)), "", true},
		{"nil header", nil, string(eventBody(monerium.WebhookEventOrderUpdated, orderData)), "", true},
		{
			"unknown top-level fields", idHeader(eventID),
			`{"type":"order.updated","timestamp":"` + eventTimestamp + `","version":2,"extra":{"a":[1]},"data":{}}`,
			eventID, true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := mustParse(t, test.header, test.body)
			if event.ID != test.wantID {
				t.Errorf("ID = %q, want %q", event.ID, test.wantID)
			}
			if event.Timestamp.IsZero() == test.wantTimestamp {
				t.Errorf("Timestamp = %v, want zero: %t", event.Timestamp, !test.wantTimestamp)
			}
			if event.Type != monerium.WebhookEventOrderUpdated {
				t.Errorf("Type = %q, want %q", event.Type, monerium.WebhookEventOrderUpdated)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	bodies := []string{
		`{"type":`,
		`not json`,
		``,
		`[]`,
		`"x"`,
		`null`,
		`{}`,
		`{"type":""}`,
		`{"type":null}`,
		`{"type":5}`,
	}
	for _, body := range bodies {
		event, err := Parse(idHeader(eventID), []byte(body))
		if event != nil {
			t.Errorf("Parse(%s) = %+v, want nil", body, event)
		}
		assertMoneriumError(t, "Parse("+body+")", err)
	}
}

func TestParseUnknownType(t *testing.T) {
	event := mustParse(t, idHeader(eventID), `{"type":"payment.settled","timestamp":"`+eventTimestamp+`","data":{"x":1}}`)

	if event.Type != "payment.settled" {
		t.Errorf("Type = %q, want %q", event.Type, "payment.settled")
	}
	if string(event.Data) != `{"x":1}` {
		t.Errorf("Data = %s, want %s", event.Data, `{"x":1}`)
	}
	assertNoAccessor(t, event)
}

func TestParseNoData(t *testing.T) {
	event := mustParse(t, idHeader(eventID), `{"type":"subscription.created","timestamp":"`+eventTimestamp+`"}`)

	if event.Type != "subscription.created" {
		t.Errorf("Type = %q, want %q", event.Type, "subscription.created")
	}
	if event.Data != nil {
		t.Errorf("Data = %s, want nil", event.Data)
	}
	assertNoAccessor(t, event)
}
