package questions

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestParseCSVAndPublicNoLeak(t *testing.T) {
	raw := strings.Join([]string{
		"question,option_a,option_b,option_c,option_d,correct_option,film,category,difficulty,source_link",
		"TEST Q1,Opt A,Opt B,Opt C,Opt D,c,TEST Film,DIRECTORS,2,https://example.invalid/1",
		"TEST Q2,Opt A,Opt B,Opt C,Opt D,a,TEST Film,PAN_INDIA,3,https://example.invalid/2",
	}, "\n")

	items, err := ParseCSV(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 || items[0].CorrectOption != "C" || !items[0].IsTest || items[1].Category != "PAN_INDIA" {
		t.Fatalf("unexpected parsed rows: %+v", items)
	}

	pubJSON, _ := json.Marshal(items[0].Public())
	if strings.Contains(strings.ToLower(string(pubJSON)), "correct") {
		t.Fatalf("QuestionPublic leaked correctness: %s", string(pubJSON))
	}

	if IsValidCategory("has spaces") || IsValidCategory("") || IsValidCategory("1BAD") {
		t.Fatal("expected invalid category codes to be rejected")
	}
	if !IsValidCategory("TV_OTT") || !IsValidCategory("FUTURE_CUSTOM_CAT") {
		t.Fatal("expected valid uppercase category codes to be accepted")
	}

	bad := strings.Join([]string{
		"question,option_a,option_b,option_c,option_d,correct_option,film,category,difficulty,source_link",
		"TEST Q1,Opt A,Opt B,Opt C,Opt D,Z,TEST Film,DIRECTORS,2,https://example.invalid/1",
	}, "\n")
	if _, err := ParseCSV(strings.NewReader(bad)); err == nil {
		t.Fatal("expected error for invalid correct_option Z")
	}
}

func TestSelectForBattleCapsExtremeAtOne(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	repo := NewPgRepository(pool)
	batch := []Question{
		{ExternalID: "TEST_EXT_1", Prompt: "TEST EXTREME 1", OptionA: "A", OptionB: "B", OptionC: "C", OptionD: "D", CorrectOption: "A", Film: "TEST_EX", Category: "TEST_DYN_CAT", Difficulty: 3, DifficultyLabel: "EXTREME", SourceLink: "https://example.invalid", IsTest: true, Status: "active"},
		{ExternalID: "TEST_EXT_2", Prompt: "TEST EXTREME 2", OptionA: "A", OptionB: "B", OptionC: "C", OptionD: "D", CorrectOption: "A", Film: "TEST_EX", Category: "TEST_DYN_CAT", Difficulty: 3, DifficultyLabel: "EXTREME", SourceLink: "https://example.invalid", IsTest: true, Status: "active"},
		{ExternalID: "TEST_EXT_3", Prompt: "TEST EXTREME 3", OptionA: "A", OptionB: "B", OptionC: "C", OptionD: "D", CorrectOption: "A", Film: "TEST_EX", Category: "TEST_DYN_CAT", Difficulty: 3, DifficultyLabel: "EXTREME", SourceLink: "https://example.invalid", IsTest: true, Status: "active"},
		{ExternalID: "TEST_EXT_4", Prompt: "TEST EXTREME 4", OptionA: "A", OptionB: "B", OptionC: "C", OptionD: "D", CorrectOption: "A", Film: "TEST_EX", Category: "TEST_DYN_CAT", Difficulty: 3, DifficultyLabel: "EXTREME", SourceLink: "https://example.invalid", IsTest: true, Status: "active"},
	}
	if _, err := repo.UpsertQuestions(ctx, batch); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM questions WHERE film = 'TEST_EX'`)
		_, _ = pool.Exec(ctx, `DELETE FROM question_categories WHERE code = 'TEST_DYN_CAT'`)
	}()

	for i := 0; i < 15; i++ {
		picked, err := repo.SelectForBattle(ctx, "", "", 5, time.Now().UTC())
		if err != nil {
			t.Fatal(err)
		}
		extCount := 0
		for _, q := range picked {
			if q.DifficultyLabel == "EXTREME" {
				extCount++
			}
		}
		if extCount > 1 {
			t.Fatalf("picked %d EXTREME questions in one battle (max 1)", extCount)
		}
	}
}