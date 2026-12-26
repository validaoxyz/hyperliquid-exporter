package actiontypes

import "testing"

func TestNormalizeAndCategoryAreBounded(t *testing.T) {
	tests := []struct {
		raw      string
		label    string
		known    bool
		category string
	}{
		{raw: "order", label: "order", known: true, category: "trading"},
		{raw: "trailingStop", label: "trailingStop", known: true, category: "trading"},
		{raw: "outcomeDeploy", label: "outcomeDeploy", known: true, category: "deployment"},
		{raw: "validatorL1UpdateReferenceOracle", label: "validatorL1UpdateReferenceOracle", known: true, category: "governance"},
		{raw: "validatorL1Status", label: "validatorL1Status", known: true, category: "governance"},
		{raw: "voteAbciDigest", label: "voteAbciDigest", known: true, category: "governance"},
		{raw: "govPropose", label: "govPropose", known: true, category: "governance"},
		{raw: "govVote", label: "govVote", known: true, category: "governance"},
		{raw: "govpropose", label: Other, known: false, category: Other},
		{raw: "govVote-payload", label: Other, known: false, category: Other},
		{raw: "cDeposit", label: "cDeposit", known: true, category: "transfer"},
		{raw: "cDeposit2", label: "cDeposit2", known: true, category: "transfer"},
		{raw: "cDeposit3", label: Other, known: false, category: Other},
		{raw: "cUserModify", label: "cUserModify", known: true, category: "settings"},
		{raw: "approveAgentAndIp", label: "approveAgentAndIp", known: true, category: "settings"},
		{raw: "setAgentApprovedIp", label: "setAgentApprovedIp", known: true, category: "settings"},
		{raw: "setBroadcasterValidator", label: "setBroadcasterValidator", known: true, category: "settings"},
		{raw: "setAgentApprovedIP", label: Other, known: false, category: Other},
		{raw: "setAuthState", label: "setAuthState", known: true, category: "settings"},
		{raw: "setAuthState2", label: Other, known: false, category: Other},
		{raw: "cUserModify2", label: Other, known: false, category: Other},
		{raw: "noop", label: "noop", known: true, category: "system"},
		{raw: "random-address-or-payload", label: Other, known: false, category: Other},
		{raw: "", label: Other, known: false, category: Other},
	}
	for _, tt := range tests {
		label, known := Normalize(tt.raw)
		if label != tt.label || known != tt.known {
			t.Fatalf("Normalize(%q) = %q/%v", tt.raw, label, known)
		}
		if got := Category(label); got != tt.category {
			t.Fatalf("Category(%q) = %q, want %q", label, got, tt.category)
		}
	}
}

func TestEveryAllowlistedActionHasAnOperationalCategory(t *testing.T) {
	for action := range known {
		if got := Category(action); got == Other {
			t.Errorf("allowlisted action %q has no category", action)
		}
	}
}
