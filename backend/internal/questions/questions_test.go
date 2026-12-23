package questions

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseCSVAndPublicNoLeak(t *testing.T) {
	raw := strings.Join([]string{
		"question,option_a,option_b,option_c,option_d,correct_option,film,category,difficulty,source_link",
		"TEST Q1,Opt A,Opt B,Opt C,Opt D,c,TEST Film,DIRECTORS,2,https://example.invalid/1",
	}, "\n")

	items, err := ParseCSV(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].CorrectOption != "C" || !items[0].IsTest {
		t.Fatalf("unexpected parsed row: %+v", items)
	}

	pubJSON, _ := json.Marshal(items[0].Public())
	if strings.Contains(strings.ToLower(string(pubJSON)), "correct") {
		t.Fatalf("QuestionPublic leaked correctness: %s", string(pubJSON))
	}

	bad := strings.Join([]string{
		"question,option_a,option_b,option_c,option_d,correct_option,film,category,difficulty,source_link",
		"TEST Q1,Opt A,Opt B,Opt C,Opt D,Z,TEST Film,DIRECTORS,2,https://example.invalid/1",
	}, "\n")
	if _, err := ParseCSV(strings.NewReader(bad)); err == nil {
		t.Fatal("expected error for invalid correct_option Z")
	}
}