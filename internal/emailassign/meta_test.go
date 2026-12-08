package emailassign

import (
	"encoding/json"
	"testing"
)

func TestMetaBool(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{MetaAgentInitiatedOutbound: true})
	if !MetaBool(raw, MetaAgentInitiatedOutbound) {
		t.Fatal("expected true")
	}
	if MetaBool(raw, MetaLock) {
		t.Fatal("expected false for missing key")
	}
}
