package monerium

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestOrderMetaDecodesTimestamps(t *testing.T) {
	tests := []struct {
		name          string
		placedAt      string
		wantPlacedAt  time.Time
		processedAt   string
		wantProcessed time.Time
	}{
		{
			"RFC 3339", `"2024-07-12T12:02:49.123Z"`, time.Date(2024, 7, 12, 12, 2, 49, 123_000_000, time.UTC),
			`"2024-07-12T14:05:00+02:00"`, time.Date(2024, 7, 12, 12, 5, 0, 0, time.UTC),
		},
		{"date-only", `"2024-07-12"`, time.Date(2024, 7, 12, 0, 0, 0, 0, time.UTC), `"2024-07-13"`, time.Date(2024, 7, 13, 0, 0, 0, 0, time.UTC)},
		{"null", `null`, time.Time{}, `null`, time.Time{}},
		{"empty", `""`, time.Time{}, `""`, time.Time{}},
		{"unparseable", `"12/07/2024"`, time.Time{}, `"not-a-date"`, time.Time{}},
		{"not a string", `1720785769`, time.Time{}, `{"at":1}`, time.Time{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"id":"o1","meta":{"placedAt":` + tt.placedAt + `,"processedAt":` + tt.processedAt + `,` +
				`"rejectedReason":"r","supportingDocumentId":"f1","txHashes":["0xa"]}}`
			var order Order
			if err := json.Unmarshal([]byte(body), &order); err != nil {
				t.Fatalf("Unmarshal error = %v", err)
			}
			if order.ID != "o1" {
				t.Errorf("ID = %q, want o1", order.ID)
			}
			if !order.Meta.PlacedAt.Equal(tt.wantPlacedAt) || !order.Meta.ProcessedAt.Equal(tt.wantProcessed) {
				t.Errorf("PlacedAt, ProcessedAt = %v, %v, want %v, %v",
					order.Meta.PlacedAt, order.Meta.ProcessedAt, tt.wantPlacedAt, tt.wantProcessed)
			}
			want := OrderMeta{RejectedReason: "r", SupportingDocumentID: "f1", TxHashes: []string{"0xa"}}
			got := order.Meta
			got.PlacedAt, got.ProcessedAt = time.Time{}, time.Time{}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Meta = %+v, want %+v", got, want)
			}
		})
	}
}

func TestOrderMetaMissingTimestamps(t *testing.T) {
	var order Order
	if err := json.Unmarshal([]byte(`{"id":"o1","meta":{}}`), &order); err != nil {
		t.Fatalf("Unmarshal error = %v", err)
	}
	if !reflect.DeepEqual(order, Order{ID: "o1"}) {
		t.Errorf("Order = %+v, want only ID o1", order)
	}
}

func TestOrderMetaNotObject(t *testing.T) {
	var order Order
	if err := json.Unmarshal([]byte(`{"id":"o1","meta":"2024-07-12"}`), &order); err == nil {
		t.Error("Unmarshal error = nil, want an error")
	}
}
