package emailassign

import "encoding/json"

// ParseHeader reads the From, To, Cc and Bcc stored on a message. An outgoing
// message keeps the sender in send_from.
func ParseHeader(meta []byte) Header {
	if len(meta) == 0 {
		return Header{}
	}
	var raw map[string]any
	if err := json.Unmarshal(meta, &raw); err != nil {
		return Header{}
	}
	h := Header{
		To:  stringsOf(raw["to"]),
		Cc:  stringsOf(raw["cc"]),
		Bcc: stringsOf(raw["bcc"]),
	}
	if from := stringsOf(raw["from"]); len(from) > 0 {
		h.From = from[0]
	} else if sendFrom, _ := raw["send_from"].(string); sendFrom != "" {
		h.From = sendFrom
	}
	return h
}

func stringsOf(v any) []string {
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil
		}
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			s, _ := item.(string)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return t
	default:
		return nil
	}
}

// HasAddress reports whether the header names a sender or a recipient.
func HasAddress(h Header) bool {
	return h.From != "" || len(h.To) > 0 || len(h.Cc) > 0 || len(h.Bcc) > 0
}
