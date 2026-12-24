package replica

import (
	"reflect"
	"testing"
)

func compactFixture(t *testing.T, signed string) (*BlockMetrics, error) {
	t.Helper()
	p, block := parseReplicaFixture(t, `{"height":42,"abci_block":{"time":"2026-12-20T22:00:00Z","round":101,"proposer":"p","signed_action_bundles":[["id",{"signed_actions":[{"action":{"type":"noop"}},`+signed+`]}]]}}`)
	defer p.ReturnBlock(block)
	return p.ExtractMetrics(block)
}

func TestMixedCompactSignedActions(t *testing.T) {
	got, err := compactFixture(t, `
        {"a":{"type":"setAuthState","slh":null},"k":"k","u":"u","n":1,"e":null,"l":null,"A":{"1":{}}},
        {"A":{"type":"cancel"},"a":{"type":"order","orders":[{},{}]}},
        {"a":{"type":"multiSig","payload":{"action":{"type":"govVote"}}},"A":{}},
        {"a":{"type":"future-action"},"A":{}},
        {"action":{"type":"noop"}}`)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"noop": 2, "order": 1, "setAuthState": 1, "multiSig": 1, "other": 1}
	if got.TotalActions != 6 || got.TotalOperations != 7 || got.OperationCounts["order"] != 2 ||
		!reflect.DeepEqual(got.ActionCounts, want) || got.MultiSigInner["governance"] != 1 ||
		!reflect.DeepEqual(got.ParserEvents, map[string]int{"unknown_action": 1}) {
		t.Fatalf("incorrect mixed bundle metrics: %+v", got)
	}
}

func TestInvalidCompactActionRejectsWholeBlock(t *testing.T) {
	for _, signed := range []string{
		`{"A":{"type":"noop"}}`, `{"a":{"type":"noop"}}`,
		`{"a":null,"A":{}}`, `{"a":{},"A":{"type":"noop"}}`,
		`{"a":{"type":"noop"},"A":null}`, `{"a":{"type":"noop"},"A":42}`,
		`{"a":{"type":"order"},"A":{}}`, `{"a":{"type":"batchModify","modifies":false},"A":{}}`,
		`{"action":{"type":"noop"},"a":{"type":"noop"},"A":{}}`,
		`{"action":null,"a":{"type":"noop"},"A":{}}`,
		`{"action":{"type":"noop"},"a":null,"A":{}}`,
	} {
		if got, err := compactFixture(t, signed); err == nil || got != nil {
			t.Errorf("accepted invalid signed action %s", signed)
		}
	}
}
