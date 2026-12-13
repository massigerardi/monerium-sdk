package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"golang.org/x/oauth2"

	"github.com/massigerardi/monerium-sdk"
)

// orderBody is the part of the POST /orders body the tests check.
type orderBody struct {
	ID        string `json:"id"`
	Message   string `json:"message"`
	Signature string `json:"signature"`
}

// fakeMonerium records the requests it receives and answers POST /orders
// with postStatus and GET /orders/{id} with 404.
type fakeMonerium struct {
	postStatus int

	mu       sync.Mutex
	requests []string
	posted   []orderBody
}

func (f *fakeMonerium) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	if r.Method != http.MethodPost || r.URL.Path != "/orders" {
		http.NotFound(w, r)
		return
	}
	var body orderBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	f.posted = append(f.posted, body)
	w.WriteHeader(f.postStatus)
	if f.postStatus == http.StatusOK {
		_, _ = fmt.Fprintf(w, `{"id":%q,"kind":"redeem","state":"pending"}`, body.ID)
	}
}

// snapshot returns the requests and POST /orders bodies received so far.
func (f *fakeMonerium) snapshot() ([]string, []orderBody) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.requests...), append([]orderBody(nil), f.posted...)
}

func validInput() redeemInput {
	return redeemInput{
		Address:   "0xabc",
		Chain:     monerium.ChainSepolia,
		Amount:    "1.23",
		IBAN:      "GB82 WEST 1234 5698 7654 32",
		FirstName: "Jane",
		LastName:  "Doe",
		Country:   "IS",
	}
}

func TestRedeemPlaced(t *testing.T) {
	fake := &fakeMonerium{postStatus: http.StatusOK}
	server := httptest.NewServer(fake)
	defer server.Close()

	var out bytes.Buffer
	err := redeem(context.Background(), newTestClient(t, server.URL), validInput(), strings.NewReader("0xsignature\n"), &out)
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}

	_, posted := fake.snapshot()
	if len(posted) != 1 {
		t.Fatalf("POST /orders count = %d, want 1", len(posted))
	}
	output := out.String()
	if printed := printedMessage(output); posted[0].Message != printed {
		t.Errorf("posted message = %q, printed message = %q", posted[0].Message, printed)
	}
	if posted[0].Signature != "0xsignature" {
		t.Errorf("posted signature = %q, want %q", posted[0].Signature, "0xsignature")
	}
	if posted[0].ID == "" || !strings.Contains(output, posted[0].ID) {
		t.Errorf("output does not contain order ID %q:\n%s", posted[0].ID, output)
	}
}

func TestRedeemFailureLooksUpOnce(t *testing.T) {
	fake := &fakeMonerium{postStatus: http.StatusInternalServerError}
	server := httptest.NewServer(fake)
	defer server.Close()

	var out bytes.Buffer
	err := redeem(context.Background(), newTestClient(t, server.URL), validInput(), strings.NewReader("0xsignature\n"), &out)
	if err == nil {
		t.Fatal("redeem returned nil error, want the PlaceOrder error")
	}

	requests, posted := fake.snapshot()
	if len(posted) != 1 {
		t.Fatalf("POST /orders count = %d, want 1", len(posted))
	}
	want := []string{"POST /orders", "GET /orders/" + posted[0].ID}
	if len(requests) != len(want) || requests[0] != want[0] || requests[1] != want[1] {
		t.Errorf("requests = %q, want %q", requests, want)
	}
	if !strings.Contains(out.String(), "inconclusive") {
		t.Errorf("output does not call the 404 inconclusive:\n%s", out.String())
	}
}

func TestRedeemRejectionSkipsLookup(t *testing.T) {
	fake := &fakeMonerium{postStatus: http.StatusUnprocessableEntity}
	server := httptest.NewServer(fake)
	defer server.Close()

	var out bytes.Buffer
	err := redeem(context.Background(), newTestClient(t, server.URL), validInput(), strings.NewReader("0xsignature\n"), &out)
	if err == nil {
		t.Fatal("redeem returned nil error, want the PlaceOrder error")
	}

	requests, posted := fake.snapshot()
	if len(requests) != 1 || requests[0] != "POST /orders" {
		t.Fatalf("requests = %q, want [\"POST /orders\"]", requests)
	}
	output := out.String()
	if strings.Contains(output, "inconclusive") {
		t.Errorf("output calls a definite rejection inconclusive:\n%s", output)
	}
	if !strings.Contains(output, posted[0].ID) || !strings.Contains(output, "not placed") {
		t.Errorf("output does not say order %q was not placed:\n%s", posted[0].ID, output)
	}
}

func TestRedeemSendsGivenID(t *testing.T) {
	fake := &fakeMonerium{postStatus: http.StatusOK}
	server := httptest.NewServer(fake)
	defer server.Close()
	const id = "9b2f8e4c-1d3a-4c5b-8e7f-0a1b2c3d4e5f"
	input := validInput()
	input.ID = id

	var out bytes.Buffer
	err := redeem(context.Background(), newTestClient(t, server.URL), input, strings.NewReader("0xsignature\n"), &out)
	if err != nil {
		t.Fatalf("redeem: %v", err)
	}

	_, posted := fake.snapshot()
	if len(posted) != 1 || posted[0].ID != id {
		t.Fatalf("posted bodies = %+v, want one with id %q", posted, id)
	}
}

func TestRedeemRejectsInvalidInput(t *testing.T) {
	tests := map[string]func(*redeemInput){
		"invalid IBAN":   func(input *redeemInput) { input.IBAN = "GB00 WEST 1234 5698 7654 32" },
		"invalid amount": func(input *redeemInput) { input.Amount = "1,23" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			fake := &fakeMonerium{postStatus: http.StatusOK}
			server := httptest.NewServer(fake)
			defer server.Close()
			input := validInput()
			change(&input)

			var out bytes.Buffer
			err := redeem(context.Background(), newTestClient(t, server.URL), input, strings.NewReader("0xsignature\n"), &out)
			if err == nil {
				t.Error("redeem returned nil error, want a validation error")
			}
			if requests, _ := fake.snapshot(); len(requests) != 0 {
				t.Errorf("server received %q, want no requests", requests)
			}
			if out.Len() != 0 {
				t.Errorf("output = %q, want nothing printed before validation", out.String())
			}
		})
	}
}

// printedMessage returns the line of output that holds the redeem message.
func printedMessage(output string) string {
	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "Send EUR ") {
			return line
		}
	}
	return ""
}

// newTestClient returns a client for the httptest server at url that sends a
// fixed bearer token.
func newTestClient(t *testing.T, url string) *monerium.Client {
	t.Helper()
	client, err := monerium.NewClient(monerium.Environment(url),
		monerium.WithTokenSource(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"})))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}
