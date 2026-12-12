package monerium

import (
	"encoding/json"
	"time"
)

// parseDate returns the time in raw, a JSON string holding an RFC 3339
// timestamp or a date-only value, which gives midnight UTC. Anything else,
// including an empty raw or null, gives the zero time.
func parseDate(raw json.RawMessage) time.Time {
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, time.DateOnly} {
		if parsed, err := time.Parse(layout, text); err == nil {
			return parsed
		}
	}
	return time.Time{}
}
