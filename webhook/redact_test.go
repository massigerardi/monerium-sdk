package webhook

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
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

func TestSecretVerifierFormatting(t *testing.T) {
	verifier := mustVerifier(t, vectorSecret)
	formatted := map[string]string{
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
	for name, text := range formatted {
		assertSecretRedacted(t, name, text, verifier)
	}
	if want := "{Secret:[REDACTED]}"; formatted["%+v"] != want {
		t.Errorf("%%+v = %q, want %q", formatted["%+v"], want)
	}
	if want := `webhook.Verifier{Secret:"[REDACTED]"}`; formatted["%#v"] != want {
		t.Errorf("%%#v = %q, want %q", formatted["%#v"], want)
	}
}

func TestSecretVerifierLogging(t *testing.T) {
	verifier := mustVerifier(t, vectorSecret)
	handlers := map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	}
	for name, newHandler := range handlers {
		for form, value := range map[string]any{"value": *verifier, "pointer": verifier} {
			var buf bytes.Buffer
			slog.New(newHandler(&buf)).Info("webhooks", slog.Any("verifier", value))
			assertSecretRedacted(t, name+" "+form+" log", buf.String(), verifier)
		}
	}
}
