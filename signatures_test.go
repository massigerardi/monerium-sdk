package monerium

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

// orderCounterpart is the counterpart of the order item in
// pendingSignaturesBody, from the OpenAPI PendingSignature example.
const orderCounterpart = `{"identifier":{"standard":"iban","iban":"GB33BUKB20201555555555"},"details":{"name":"John Doe"}}`

// pendingSignaturesBody is a GET /signatures response with the OpenAPI order
// and linkAddress examples plus an item with an unknown kind, an unknown
// chain and an unknown field.
const pendingSignaturesBody = `{"pending": [
	{"id": "96a6c6a5-1ef3-11ef-b6c7-1a7fa5ad3e2c", "kind": "order", "chain": "ethereum",
	 "address": "0x59cFC408d310697f9D3598e1BE75B0157a072407", "amount": "100.50",
	 "counterpart": ` + orderCounterpart + `, "currency": "eur",
	 "message": "Send EUR 69 to EE12...2602 at 2026-06-19T09:27:42Z", "createdAt": "2026-06-19T09:28:00Z"},
	{"kind": "linkAddress", "chain": "polygon", "address": "0x59cFC408d310697f9D3598e1BE75B0157a072407",
	 "createdAt": "2026-06-19T09:30:00Z"},
	{"kind": "futureKind", "chain": "futurechain", "address": "0x1111111111111111111111111111111111111111",
	 "createdAt": "2026-06-19T09:31:00Z", "threshold": 2}
], "total": 3}`

// wantPendingSignatures is pendingSignaturesBody decoded, with every
// Counterpart left nil; the tests compare Counterpart as canonical JSON.
var wantPendingSignatures = &PendingSignatures{
	Pending: []PendingSignature{
		{
			ID: "96a6c6a5-1ef3-11ef-b6c7-1a7fa5ad3e2c", Kind: SignatureKindOrder, Chain: ChainEthereum,
			Address: walletAddress, Amount: Amount("100.50"), Currency: CurrencyEUR,
			Message:   "Send EUR 69 to EE12...2602 at 2026-06-19T09:27:42Z",
			CreatedAt: time.Date(2026, 6, 19, 9, 28, 0, 0, time.UTC),
		},
		{
			Kind: SignatureKindLinkAddress, Chain: ChainPolygon, Address: walletAddress,
			CreatedAt: time.Date(2026, 6, 19, 9, 30, 0, 0, time.UTC),
		},
		{
			Kind: "futureKind", Chain: "futurechain", Address: "0x1111111111111111111111111111111111111111",
			CreatedAt: time.Date(2026, 6, 19, 9, 31, 0, 0, time.UTC),
		},
	},
	Total: 3,
}

// wantCounterparts are the Counterpart values of wantPendingSignatures'
// items as JSON, empty when an item has none.
var wantCounterparts = []string{orderCounterpart, "", ""}

// listPendingSignatures calls ListPendingSignatures on client and fails the
// test on an error.
func listPendingSignatures(t *testing.T, client *Client, opts *ListPendingSignaturesOptions) *PendingSignatures {
	t.Helper()
	got, err := client.ListPendingSignatures(t.Context(), opts)
	if err != nil {
		t.Fatalf("ListPendingSignatures error = %v", err)
	}
	return got
}

func TestListPendingSignaturesRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, pendingSignaturesBody)
	listPendingSignatures(t, client, nil)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/signatures",
		authorization: "Bearer " + captureToken,
	})
}

func TestListPendingSignaturesFiltered(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, pendingSignaturesBody)
	listPendingSignatures(t, client, &ListPendingSignaturesOptions{
		Address: walletAddress,
		Chain:   ChainSepolia,
		Kind:    SignatureKindOrder,
		Profile: addressProfileID,
	})

	got := <-captured
	assertRequest(t, got, wantRequest{
		method: http.MethodGet,
		path:   "/signatures",
		query: url.Values{
			"address": {walletAddress}, "chain": {"sepolia"}, "kind": {"order"}, "profile": {addressProfileID},
		},
		authorization: "Bearer " + captureToken,
	})
	want := "address=" + walletAddress + "&chain=sepolia&kind=order&profile=" + addressProfileID
	if got.url.RawQuery != want {
		t.Errorf("query = %q, want %q", got.url.RawQuery, want)
	}
}

func TestListPendingSignaturesEmptyOptions(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, pendingSignaturesBody)
	listPendingSignatures(t, client, &ListPendingSignaturesOptions{})
	assertQuery(t, (<-captured).url, nil)
}

func TestListPendingSignaturesDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, pendingSignaturesBody)
	got := listPendingSignatures(t, client, nil)
	if len(got.Pending) != len(wantCounterparts) {
		t.Fatalf("Pending has %d items, want %d", len(got.Pending), len(wantCounterparts))
	}
	for i := range got.Pending {
		assertJSONBody(t, string(got.Pending[i].Counterpart), wantCounterparts[i])
		got.Pending[i].Counterpart = nil
	}
	if !reflect.DeepEqual(got, wantPendingSignatures) {
		t.Errorf("ListPendingSignatures = %+v, want %+v", got, wantPendingSignatures)
	}
}

func TestListPendingSignaturesEmptyResult(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, `{"pending":[],"total":0}`)
	got := listPendingSignatures(t, client, nil)
	if got == nil || got.Total != 0 || len(got.Pending) != 0 {
		t.Errorf("ListPendingSignatures = %+v, want Total 0 and no items", got)
	}
}

func TestListPendingSignaturesMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.ListPendingSignatures(t.Context(), nil)
	assertNilPendingSignatures(t, got)
	prefix := "monerium: GET /signatures: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

func TestListPendingSignaturesNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"Profile not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	got, err := client.ListPendingSignatures(t.Context(), nil)
	assertNilPendingSignatures(t, got)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.Method != http.MethodGet || apiErr.Path != "/signatures" {
		t.Errorf("APIError = %s %s, want GET /signatures", apiErr.Method, apiErr.Path)
	}
}

// assertNilPendingSignatures checks that a failed call returned no result.
func assertNilPendingSignatures(t *testing.T, got *PendingSignatures) {
	t.Helper()
	if got != nil {
		t.Errorf("PendingSignatures = %+v, want nil", got)
	}
}
