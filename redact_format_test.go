package monerium

import (
	"fmt"
	"strings"
	"testing"
)

// formatVerbs are the verbs the redaction tests format each secret-holding
// value with, by value and through a pointer.
var formatVerbs = []string{
	"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d", "%o", "%O", "%b", "%c", "%U", "%e", "%f", "%g", "%t",
}

// formatEachVerb returns value and pointer formatted with each of
// formatVerbs, keyed by the verb for value and by "pointer " and the verb
// for pointer.
func formatEachVerb(value, pointer any) map[string]string {
	formatted := map[string]string{}
	for _, verb := range formatVerbs {
		formatted[verb] = fmt.Sprintf(verb, value)
		formatted["pointer "+verb] = fmt.Sprintf(verb, pointer)
	}
	return formatted
}

// assertVerbsRedacted checks each output of formatEachVerb with
// assertRedacted for every kept value, and that it does not contain secret
// formatted with the output's own verb.
func assertVerbsRedacted(t *testing.T, formatted map[string]string, secret string, kept ...string) {
	t.Helper()
	for name, text := range formatted {
		for _, value := range kept {
			assertRedacted(t, name, text, value, secret)
		}
		verb := strings.TrimPrefix(name, "pointer ")
		if formattedSecret := fmt.Sprintf(verb, secret); strings.Contains(text, formattedSecret) {
			t.Errorf("%s = %q contains the secret formatted as %q", name, text, formattedSecret)
		}
	}
}

func TestSecretCredentialsFormatting(t *testing.T) {
	creds := Credentials{ClientID: "id-123", ClientSecret: "s3cr3t-value", RedirectURL: testRedirectURL}
	formatted := formatEachVerb(creds, &creds)
	assertVerbsRedacted(t, formatted, "s3cr3t-value", "id-123", testRedirectURL)
	if want := "{ClientID:id-123 ClientSecret:[REDACTED] RedirectURL:" + testRedirectURL + "}"; formatted["%+v"] != want {
		t.Errorf("%%+v = %q, want %q", formatted["%+v"], want)
	}
}

func TestSecretAuthCodeRequestFormatting(t *testing.T) {
	req := AuthCodeRequest{URL: "https://api.example.com/auth?state=st-123", State: "st-123", Verifier: "pkce-v3rifier"}
	assertVerbsRedacted(t, formatEachVerb(req, &req), "pkce-v3rifier", req.URL, req.State)
}

func TestSecretShareProfileKYCRequestFormatting(t *testing.T) {
	req := ShareProfileKYCRequest{Kind: ProfileKindCorporate, Token: "sumsub-tok-secret"}
	assertVerbsRedacted(t, formatEachVerb(req, &req), "sumsub-tok-secret", "corporate")
}

func TestSecretCreateWebhookSubscriptionRequestFormatting(t *testing.T) {
	req := webhookCreateRequest()
	formatted := formatEachVerb(req, &req)
	assertVerbsRedacted(t, formatted, webhookSecret, webhookURL)
	if want := "{URL:" + webhookURL + " Secret:[REDACTED] Types:[iban.updated profile.error]}"; formatted["%+v"] != want {
		t.Errorf("%%+v = %q, want %q", formatted["%+v"], want)
	}
}
