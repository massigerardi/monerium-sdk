package monerium

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// decodeErrorPrefix starts the DecodeError of a PlaceOrder whose 2xx body
// did not decode.
const decodeErrorPrefix = "monerium: POST /orders: decode response: "

// assertAcceptedUndecoded checks that got reports a placed order whose body
// did not decode: a nil error, the sent ID, DecodeError set, and no Order.
func assertAcceptedUndecoded(t *testing.T, got PlaceOrderResult, err error, sentID string) {
	t.Helper()
	if err != nil {
		t.Fatalf("PlaceOrder error = %v, want nil for an accepted order", err)
	}
	if got.ID != sentID || got.ID == "" {
		t.Errorf("result ID = %q, want the sent id %q", got.ID, sentID)
	}
	if got.DecodeError == nil || !strings.HasPrefix(got.DecodeError.Error(), decodeErrorPrefix) {
		t.Errorf("DecodeError = %v, want one starting with %q", got.DecodeError, decodeErrorPrefix)
	}
	if got.Order != nil || got.Pending {
		t.Errorf("result = %+v, want no Order and not Pending", got)
	}
}

func TestPlaceOrderUndecodableBody(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"200 not JSON", http.StatusOK, "<html>not JSON</html>"},
		{"200 meta not an object", http.StatusOK, `{"id":"` + placeOrderID + `","meta":"2024-07-12"}`},
		{"200 amount as a number", http.StatusOK, `{"id":"` + placeOrderID + `","amount":1.23}`},
		{"201 truncated", http.StatusCreated, `{"id":"` + placeOrderID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, sent := startOrderServer(t, tt.status, tt.body)
			got, err := client.PlaceOrder(t.Context(), testRedeemOrder().Request("0xsig"))
			ids := sent()
			if len(ids) != 1 {
				t.Fatalf("requests = %d, want 1", len(ids))
			}
			assertAcceptedUndecoded(t, got, err, ids[0])
		})
	}
}

func TestPlaceOrderDeadlineWhileReadingBody(t *testing.T) {
	client, reached := startBlockingServer(t, func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"id":`)
		w.(http.Flusher).Flush()
	})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	req := testRedeemOrder().Request("0xsig")
	req.ID = placeOrderID
	got, err := client.PlaceOrder(ctx, req)
	if len(reached) != 1 {
		t.Fatalf("requests = %d, want 1", len(reached))
	}
	assertAcceptedUndecoded(t, got, err, placeOrderID)
	if !errors.Is(got.DecodeError, context.DeadlineExceeded) {
		t.Errorf("DecodeError = %v, want one matching context.DeadlineExceeded", got.DecodeError)
	}
}

func TestPlaceOrderLenientMetaTimestamps(t *testing.T) {
	body := `{"id":"` + placeOrderID + `","state":"placed",` +
		`"meta":{"placedAt":"2024-07-12","processedAt":"not-a-date"}}`
	client, _ := startCaptureClient(t, http.StatusOK, body)
	got, err := client.PlaceOrder(t.Context(), testRedeemOrder().Request("0xsig"))
	if err != nil || got.DecodeError != nil {
		t.Fatalf("PlaceOrder error, DecodeError = %v, %v, want nil, nil", err, got.DecodeError)
	}
	if got.Order == nil || got.Order.ID != placeOrderID {
		t.Fatalf("Order = %+v, want the placed order %s", got.Order, placeOrderID)
	}
	if want := time.Date(2024, 7, 12, 0, 0, 0, 0, time.UTC); !got.Order.Meta.PlacedAt.Equal(want) {
		t.Errorf("Meta.PlacedAt = %v, want %v", got.Order.Meta.PlacedAt, want)
	}
	if !got.Order.Meta.ProcessedAt.IsZero() {
		t.Errorf("Meta.ProcessedAt = %v, want zero", got.Order.Meta.ProcessedAt)
	}
}
