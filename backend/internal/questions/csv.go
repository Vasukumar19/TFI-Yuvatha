package questions

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var expectedHeader = []string{
	"question", "option_a", "option_b", "option_c", "option_d",
	"correct_option", "film", "category", "difficulty", "source_link",
}

// ParseCSV validates and parses the canonical question import CSV.
func ParseCSV(r io.Reader) ([]Question, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("%w: missing header: %v", ErrInvalidCSV, err)
	}
	if len(header) != len(expectedHeader) {
		return nil, fmt.Errorf("%w: expected %d columns, got %d", ErrInvalidCSV, len(expectedHeader), len(header))
	}
	for i, col := range expectedHeader {
		got := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(header[i], "\ufeff")))
		if got != col {
			return nil, fmt.Errorf("%w: column %d expected %q, got %q", ErrInvalidCSV, i+1, col, got)
		}
	}

	var out []Question
	rowNum := 1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: row %d: %v", ErrInvalidCSV, rowNum+1, err)
		}
		rowNum++
		q, err := parseRow(rec, rowNum)
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: csv contains no question rows", ErrInvalidCSV)
	}
	return out, nil
}

func parseRow(rec []string, rowNum int) (Question, error) {
	trim := func(i int) string { return strings.TrimSpace(rec[i]) }
	prompt, optA, optB, optC, optD := trim(0), trim(1), trim(2), trim(3), trim(4)
	correct := strings.ToUpper(trim(5))
	film := trim(6)
	category := strings.ToUpper(trim(7))
	diffStr := trim(8)
	source := trim(9)

	for name, val := range map[string]string{
		"question": prompt, "option_a": optA, "option_b": optB,
		"option_c": optC, "option_d": optD, "film": film, "source_link": source,
	} {
		if val == "" {
			return Question{}, fmt.Errorf("%w: row %d: %s is required", ErrInvalidCSV, rowNum, name)
		}
	}
	if !IsValidOption(correct) {
		return Question{}, fmt.Errorf("%w: row %d: correct_option %q must be A, B, C, or D", ErrInvalidCSV, rowNum, correct)
	}
	if !IsValidCategory(category) {
		return Question{}, fmt.Errorf("%w: row %d: category %q invalid", ErrInvalidCSV, rowNum, category)
	}
	diff, err := strconv.Atoi(diffStr)
	if err != nil || diff < 1 || diff > 3 {
		return Question{}, fmt.Errorf("%w: row %d: difficulty %q must be 1, 2, or 3", ErrInvalidCSV, rowNum, diffStr)
	}

	isTest := strings.HasPrefix(strings.ToUpper(prompt), "TEST") || strings.HasPrefix(strings.ToUpper(film), "TEST")
	return Question{
		Prompt:        prompt,
		OptionA:       optA,
		OptionB:       optB,
		OptionC:       optC,
		OptionD:       optD,
		CorrectOption: correct,
		Film:          film,
		Category:      category,
		Difficulty:    diff,
		SourceLink:    source,
		IsTest:        isTest,
	}, nil
}