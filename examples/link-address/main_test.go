package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"golang.org/x/oauth2"

	"github.com/massigerardi/monerium-sdk"
)

// linkBody is the part of the POST /addresses body the test checks.
type linkBody struct {
	Address   string `json:"address"`
	Chain     string `json:"chain"`
	Message   string `json:"message"`
	Signature string `json:"signature"`
}

func TestLinkAddressLinked(t *testing.T) {
	var mu sync.Mutex
	var received []linkBody
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/addresses" {
			t.Errorf("request = %s %s, want POST /addresses", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		var body linkBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		mu.Lock()
		received = append(received, body)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	var out bytes.Buffer
	input := linkInput{Address: "0xabc", Chain: monerium.ChainSepolia}
	err := linkAddress(context.Background(), newTestClient(t, server.URL), input, strings.NewReader("0xsignature\n"), &out)
	if err != nil {
		t.Fatalf("linkAddress: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "\n"+monerium.LinkAddressMessage+"\n") {
		t.Errorf("output does not show LinkAddressMessage on its own line:\n%s", output)
	}
	if !strings.Contains(output, "is linked (201)") {
		t.Errorf("output does not report the address as linked:\n%s", output)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []linkBody{{Address: "0xabc", Chain: "sepolia", Message: monerium.LinkAddressMessage, Signature: "0xsignature"}}
	if len(received) != 1 || received[0] != want[0] {
		t.Errorf("POST /addresses bodies = %+v, want %+v", received, want)
	}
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
