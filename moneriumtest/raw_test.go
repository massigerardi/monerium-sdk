package moneriumtest_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// get sends GET path to the server at baseURL and returns the response and
// its body.
func get(t *testing.T, baseURL, path string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, baseURL+path, nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s error = %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body error = %v", err)
	}
	return resp, string(body)
}

func TestRespondRawJSONServedAsGiven(t *testing.T) {
	srv := startServer(t)
	raw := "{\n  \"id\": \"o1\",  \"memo\": \"a<b & c\"\n}"
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, json.RawMessage(raw))
	resp, body := get(t, srv.URL, "/orders/o1?state=processed")
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if body != raw {
		t.Errorf("body = %q, want %q", body, raw)
	}
}

func TestRespondNilBodySendsNoBody(t *testing.T) {
	srv := startServer(t)
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusAccepted, nil)
	resp, body := get(t, srv.URL, "/orders/o1")
	if resp.StatusCode != http.StatusAccepted {
		t.Errorf("status = %d, want 202", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "" {
		t.Errorf("Content-Type = %q, want none", got)
	}
	if body != "" {
		t.Errorf("body = %q, want empty", body)
	}
}
