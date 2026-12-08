package emailassign

import "encoding/json"

// MetaBool reads a boolean conversations.meta key.
func MetaBool(raw json.RawMessage, key string) bool {
	if len(raw) == 0 || key == "" {
		return false
	}
	var meta map[string]any
	if err := json.Unmarshal(raw, &meta); err != nil {
		return false
	}
	b, _ := meta[key].(bool)
	return b
}
