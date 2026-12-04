package telemetry

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"testing/slogtest"
)

// TestJSONHandlerMeetsSlogsHandlerContract runs the standard library's checks
// of the slog.Handler contract, which the plain-text handler shares through
// builtinHandler: a zero time, an empty group, a group without a key, a LogValuer.
func TestJSONHandlerMeetsSlogsHandlerContract(t *testing.T) {
	var buf bytes.Buffer
	err := slogtest.TestHandler(NewJSONHandler(&buf), func() []map[string]any {
		var records []map[string]any
		for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
			var flat map[string]any
			if err := json.Unmarshal([]byte(line), &flat); err != nil {
				t.Fatalf("line %q: %v", line, err)
			}
			records = append(records, nestDottedKeys(flat))
		}
		return records
	})
	if err != nil {
		t.Error(err)
	}
}

// nestDottedKeys turns {"a.b": 1} into {"a": {"b": 1}}, the shape slogtest reads groups in.
func nestDottedKeys(flat map[string]any) map[string]any {
	nested := map[string]any{}
	for key, value := range flat {
		at := nested
		parts := strings.Split(key, ".")
		for _, part := range parts[:len(parts)-1] {
			child, ok := at[part].(map[string]any)
			if !ok {
				child = map[string]any{}
				at[part] = child
			}
			at = child
		}
		at[parts[len(parts)-1]] = value
	}
	return nested
}
