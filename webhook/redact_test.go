package webhook

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// formatVerbs are the verbs the redaction tests format a Verifier with, by
// value and through a pointer.
var formatVerbs = []string{
	"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d", "%o", "%O", "%b", "%c", "%U", "%e", "%f", "%g", "%t",
}

// assertSecretRedacted checks that text shows [REDACTED] and contains
// neither the base64 part of the secret nor its decoded key.
func assertSecretRedacted(t *testing.T, name, text string, verifier *Verifier) {
	t.Helper()
	encoded := strings.TrimPrefix(vectorSecret, "whsec_")
	if !strings.Contains(text, redacted) || strings.Contains(text, encoded) || strings.Contains(text, string(verifier.key)) {
		t.Errorf("%s = %q, want %s without the secret", name, text, redacted)
	}
}

// assertVerbRedacted checks text, the verifier formatted with verb, with
// assertSecretRedacted, and that it contains none of the decoded key as a
// string, the key bytes and the base64 part of the secret formatted with
// verb.
func assertVerbRedacted(t *testing.T, name, verb, text string, verifier *Verifier) {
	t.Helper()
	assertSecretRedacted(t, name, text, verifier)
	encoded := strings.TrimPrefix(vectorSecret, "whsec_")
	for _, secret := range []any{string(verifier.key), verifier.key, encoded} {
		if formattedSecret := fmt.Sprintf(verb, secret); strings.Contains(text, formattedSecret) {
			t.Errorf("%s = %q contains the secret formatted as %q", name, text, formattedSecret)
		}
	}
}

// toleranceVerifier returns a Verifier for vectorSecret with tolerance or
// fails the test.
func toleranceVerifier(t *testing.T, tolerance time.Duration) *Verifier {
	t.Helper()
	verifier, err := NewVerifier(vectorSecret, WithTolerance(tolerance))
	if err != nil {
		t.Fatalf("NewVerifier() error = %v", err)
	}
	return verifier
}

func TestSecretVerifierFormatting(t *testing.T) {
	tests := map[string]struct {
		verifier         *Verifier
		wantPlus, wantGo string
	}{
		"default": {
			verifier: mustVerifier(t, vectorSecret),
			wantPlus: "{Secret:[REDACTED] Tolerance:0s}",
			wantGo:   `webhook.Verifier{Secret:"[REDACTED]", Tolerance:0}`,
		},
		"with tolerance": {
			verifier: toleranceVerifier(t, 5*time.Minute),
			wantPlus: "{Secret:[REDACTED] Tolerance:5m0s}",
			wantGo:   `webhook.Verifier{Secret:"[REDACTED]", Tolerance:300000000000}`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			formatted := formatVerifier(test.verifier)
			for form, text := range formatted {
				assertVerbRedacted(t, form, strings.TrimPrefix(form, "pointer "), text, test.verifier)
			}
			if formatted["%+v"] != test.wantPlus {
				t.Errorf("%%+v = %q, want %q", formatted["%+v"], test.wantPlus)
			}
			if formatted["%#v"] != test.wantGo {
				t.Errorf("%%#v = %q, want %q", formatted["%#v"], test.wantGo)
			}
		})
	}
}

// formatVerifier returns verifier formatted with each of formatVerbs, keyed
// by the verb by value and by "pointer " and the verb through a pointer.
func formatVerifier(verifier *Verifier) map[string]string {
	formatted := map[string]string{}
	for _, verb := range formatVerbs {
		formatted[verb] = fmt.Sprintf(verb, *verifier)
		formatted["pointer "+verb] = fmt.Sprintf(verb, verifier)
	}
	return formatted
}

func TestSecretVerifierLogging(t *testing.T) {
	verifier := toleranceVerifier(t, 5*time.Minute)
	handlers := map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	}
	for name, newHandler := range handlers {
		for form, value := range map[string]any{"value": *verifier, "pointer": verifier} {
			var buf bytes.Buffer
			slog.New(newHandler(&buf)).Info("webhooks", slog.Any("verifier", value))
			assertSecretRedacted(t, name+" "+form+" log", buf.String(), verifier)
			if !strings.Contains(buf.String(), "Tolerance") {
				t.Errorf("%s %s log = %q, want a Tolerance attribute", name, form, buf.String())
			}
		}
	}
}
