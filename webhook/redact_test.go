package webhook

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// assertSecretRedacted checks that text shows [REDACTED] and contains
// neither the secret nor its decoded key.
func assertSecretRedacted(t *testing.T, name, text string, verifier *Verifier) {
	t.Helper()
	encoded := strings.TrimPrefix(vectorSecret, "whsec_")
	if !strings.Contains(text, redacted) || strings.Contains(text, encoded) ||
		strings.Contains(text, string(verifier.key)) || strings.Contains(text, fmt.Sprintf("%d", verifier.key)) {
		t.Errorf("%s = %q, want %s without the secret", name, text, redacted)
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
			for verb, text := range formatted {
				assertSecretRedacted(t, verb, text, test.verifier)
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

// formatVerifier returns verifier formatted with each verb, by value and by
// pointer.
func formatVerifier(verifier *Verifier) map[string]string {
	return map[string]string{
		"%v":         fmt.Sprintf("%v", *verifier),
		"%+v":        fmt.Sprintf("%+v", *verifier),
		"%#v":        fmt.Sprintf("%#v", *verifier),
		"%s":         fmt.Sprintf("%s", *verifier), //nolint:staticcheck // the %s verb itself is under test
		"%q":         fmt.Sprintf("%q", *verifier),
		"pointer %v": fmt.Sprintf("%v", verifier),
		"pointer +v": fmt.Sprintf("%+v", verifier),
		"pointer #v": fmt.Sprintf("%#v", verifier),
		"pointer %s": fmt.Sprintf("%s", verifier), //nolint:staticcheck // the %s verb itself is under test
		"Sprint":     fmt.Sprint(verifier),
	}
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
