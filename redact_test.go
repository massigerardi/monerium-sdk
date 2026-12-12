package monerium

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

// echoedSecret is a client secret whose query-escaped form differs from it.
const echoedSecret = "s3cr3t+/="

// testRedirectURL is the redirect URL of the credentials whose formatting is
// tested.
const testRedirectURL = "https://app.example.com/cb"

// assertRedacted checks that text shows the redacted credentials of id and
// does not contain secret.
func assertRedacted(t *testing.T, name, text, id, secret string) {
	t.Helper()
	if !strings.Contains(text, redacted) || !strings.Contains(text, id) || strings.Contains(text, secret) {
		t.Errorf("%s = %q, want %s and %q without the secret", name, text, redacted, id)
	}
}

// assertNoSecret checks that none of texts contains echoedSecret, raw or
// query-escaped.
func assertNoSecret(t *testing.T, texts map[string]string) {
	t.Helper()
	for name, text := range texts {
		if strings.Contains(text, echoedSecret) || strings.Contains(text, "s3cr3t%2B%2F%3D") {
			t.Errorf("%s = %q contains the secret", name, text)
		}
	}
}

func TestSecretCredentialsFormatting(t *testing.T) {
	creds := Credentials{ClientID: "id-123", ClientSecret: "s3cr3t-value", RedirectURL: testRedirectURL}
	formatted := map[string]string{
		"%v":         fmt.Sprintf("%v", creds),
		"%+v":        fmt.Sprintf("%+v", creds),
		"%#v":        fmt.Sprintf("%#v", creds),
		"%s":         fmt.Sprintf("%s", creds), //nolint:staticcheck // the %s verb itself is under test
		"%q":         fmt.Sprintf("%q", creds),
		"pointer %v": fmt.Sprintf("%v", &creds),
		"pointer +v": fmt.Sprintf("%+v", &creds),
		"pointer #v": fmt.Sprintf("%#v", &creds),
		"Sprint":     fmt.Sprint(creds),
	}
	for name, text := range formatted {
		assertRedacted(t, name, text, "id-123", "s3cr3t-value")
		assertRedacted(t, name, text, testRedirectURL, "s3cr3t-value")
	}
	if want := "{ClientID:id-123 ClientSecret:[REDACTED] RedirectURL:" + testRedirectURL + "}"; formatted["%+v"] != want {
		t.Errorf("%%+v = %q, want %q", formatted["%+v"], want)
	}
}

func TestSecretCredentialsLogging(t *testing.T) {
	creds := Credentials{ClientID: "id-123", ClientSecret: "s3cr3t-value", RedirectURL: testRedirectURL}
	handlers := map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	}
	for name, newHandler := range handlers {
		var buf bytes.Buffer
		slog.New(newHandler(&buf)).Info("auth", slog.Any("credentials", creds))
		assertRedacted(t, name+" log", buf.String(), "id-123", "s3cr3t-value")
		assertRedacted(t, name+" log", buf.String(), testRedirectURL, "s3cr3t-value")
	}
}

func TestSecretShareProfileKYCRequestFormatting(t *testing.T) {
	req := ShareProfileKYCRequest{Kind: ProfileKindCorporate, Token: "sumsub-tok-secret"}
	formatted := map[string]string{
		"%v":         fmt.Sprintf("%v", req),
		"%+v":        fmt.Sprintf("%+v", req),
		"%#v":        fmt.Sprintf("%#v", req),
		"%s":         fmt.Sprintf("%s", req), //nolint:staticcheck // the %s verb itself is under test
		"%q":         fmt.Sprintf("%q", req),
		"pointer %v": fmt.Sprintf("%v", &req),
		"pointer +v": fmt.Sprintf("%+v", &req),
		"pointer #v": fmt.Sprintf("%#v", &req),
		"Sprint":     fmt.Sprint(req),
	}
	for name, text := range formatted {
		assertRedacted(t, name, text, "corporate", "sumsub-tok-secret")
	}
}

func TestSecretShareProfileKYCRequestLogging(t *testing.T) {
	req := ShareProfileKYCRequest{Kind: ProfileKindCorporate, Token: "sumsub-tok-secret"}
	handlers := map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	}
	for name, newHandler := range handlers {
		var buf bytes.Buffer
		slog.New(newHandler(&buf)).Info("share", slog.Any("request", req))
		assertRedacted(t, name+" log", buf.String(), "corporate", "sumsub-tok-secret")
	}
}

// doEchoedSecretError calls GET /orders on a partner client using
// echoedSecret whose token endpoint answers with tokenHandler. It returns
// the client and the error. The token handler gets the unread request body.
func doEchoedSecretError(t *testing.T, tokenHandler http.HandlerFunc) (*Client, error) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc(tokenPath, tokenHandler)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithCredentials(Credentials{ClientID: "id", ClientSecret: echoedSecret}))
	err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
	if err == nil {
		t.Fatal("error = nil, want an error")
	}
	return client, err
}

// echoForm answers 400 text/plain with the received form re-encoded.
func echoForm(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusInternalServerError)
		return
	}
	respond(http.StatusBadRequest, "text/plain", "rejected "+r.PostForm.Encode())(w, r)
}

func TestSecretScrubbedFromTokenErrors(t *testing.T) {
	jsonBody := `{"code":400,"status":"Bad Request","message":"bad client_secret ` + echoedSecret + `"}`
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"echoed form", echoForm},
		{"JSON message", respond(http.StatusBadRequest, "application/json", jsonBody)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := doEchoedSecretError(t, tt.handler)
			var apiErr *APIError
			var retrieveErr *oauth2.RetrieveError
			if !errors.As(err, &apiErr) || !errors.As(err, &retrieveErr) {
				t.Fatalf("error = %v, want an *APIError holding an *oauth2.RetrieveError", err)
			}
			if apiErr.StatusCode != http.StatusBadRequest || apiErr.Path != tokenPath {
				t.Errorf("APIError = %d %s, want 400 %s", apiErr.StatusCode, apiErr.Path, tokenPath)
			}
			assertNoSecret(t, map[string]string{
				"err.Error()": err.Error(), "%+v": fmt.Sprintf("%+v", err), "%#v": fmt.Sprintf("%#v", *apiErr),
				"Message": apiErr.Message, "Body": apiErr.Body, "RetrieveError.Error()": retrieveErr.Error(),
				"RetrieveError.Body": string(retrieveErr.Body), "ErrorDescription": retrieveErr.ErrorDescription,
				"client %+v": fmt.Sprintf("%+v", client), "client %#v": fmt.Sprintf("%#v", *client),
			})
			if !strings.Contains(string(retrieveErr.Body), redacted) {
				t.Errorf("RetrieveError.Body = %q, want it to contain %s", retrieveErr.Body, redacted)
			}
			assertStrippedRequest(t, retrieveErr.Response.Request)
		})
	}
}

// assertStrippedRequest checks that req keeps only the token request's
// method and URL.
func assertStrippedRequest(t *testing.T, req *http.Request) {
	t.Helper()
	if req == nil {
		t.Fatal("Response.Request = nil, want the method and URL")
	}
	if req.Method != http.MethodPost || req.URL.Path != tokenPath {
		t.Errorf("Response.Request = %s %s, want POST %s", req.Method, req.URL.Path, tokenPath)
	}
	if req.GetBody != nil || req.Body != nil || len(req.Header) != 0 {
		t.Errorf("Response.Request keeps GetBody, Body or Header: %+v", req)
	}
}

func TestSecretErrorStringsDropControlCharacters(t *testing.T) {
	body := `{"code":400,"status":"Bad\nRequest","message":"bad\r\nINFO forged line \u001b[31m"}`
	client := startHeaderServer(t, http.StatusBadRequest, http.Header{"Content-Type": {"application/json"}}, body)
	apiErr, err := doAPIError(t, client, http.MethodGet, "/orders", nil)
	for name, text := range map[string]string{"Error()": err.Error(), "%+v": fmt.Sprintf("%+v", err)} {
		if strings.ContainsAny(text, "\n\r\x1b") || !strings.Contains(text, "forged line") {
			t.Errorf("%s = %q, want no control characters and %q", name, text, "forged line")
		}
	}
	if want := "bad\r\nINFO forged line \x1b[31m"; apiErr.Message != want {
		t.Errorf("Message = %q, want %q", apiErr.Message, want)
	}
}
