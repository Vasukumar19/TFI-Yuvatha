package moderation

import "testing"

func TestFilter(t *testing.T) {
	f := DefaultFilter()

	blocked := []struct {
		text string
		cat  string
	}{
		{"Caste war", "caste"},
		{"my_c4st3_team", "caste"},
		{"Family drama talk", "family"},
		{"personal life gossip", "personal"},
		{"region fights", "region"},
		{"f u c k", "abuse"},
		{"sh1t", "abuse"},
		{"@buse", "abuse"},
	}

	for _, tc := range blocked {
		res := f.Check(tc.text)
		if res.Allowed {
			t.Errorf("expected %q to be blocked (%s), but was allowed", tc.text, tc.cat)
		}
	}

	allowed := []string{
		"KukatpallyKing",
		"VizagTiger",
		"AmeerpetAce",
		"Simhasanam Reborn",
		"Last hero standing",
		"Personality check",
		"Mass Jathara 2026",
	}
	for _, text := range allowed {
		res := f.Check(text)
		if !res.Allowed {
			t.Errorf("expected %q to be allowed, got blocked (%s)", text, res.Category)
		}
	}

	if !IsReservedHandle("Admin") || !IsReservedHandle("tfi_yuvatha") {
		t.Fatal("expected reserved handles to be rejected")
	}
	if IsReservedHandle("KukatpallyKing") {
		t.Fatal("normal handle should not be reserved")
	}
}