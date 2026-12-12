package monerium

import "testing"

func TestPathSegmentRejectsBlankAndDotSegments(t *testing.T) {
	for _, value := range []string{"", "  ", ".", "..", " .. "} {
		if got, ok := pathSegment(value); ok || got != "" {
			t.Errorf("pathSegment(%q) = %q, %v, want \"\", false", value, got, ok)
		}
	}
}

func TestPathSegmentEscapesOtherValues(t *testing.T) {
	tests := []struct {
		value string
		want  string
	}{
		{"...", "..."},
		{".a", ".a"},
		{"abc", "abc"},
		{"../auth/context", "..%2Fauth%2Fcontext"},
	}
	for _, tt := range tests {
		if got, ok := pathSegment(tt.value); !ok || got != tt.want {
			t.Errorf("pathSegment(%q) = %q, %v, want %q, true", tt.value, got, ok, tt.want)
		}
	}
}
