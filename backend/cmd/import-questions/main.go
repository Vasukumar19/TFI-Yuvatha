package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"tfi-yuvatha/backend/internal/platform/db"
	"tfi-yuvatha/backend/internal/questions"
)

func main() {
	filePath := flag.String("file", "db/seed/test_questions.csv", "Path to questions CSV")
	flag.Parse()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required")
		os.Exit(1)
	}

	f, err := os.Open(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open csv: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = f.Close() }()

	items, err := questions.ParseCSV(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse csv: %v\n", err)
		os.Exit(1)
	}

	pool, err := db.Connect(context.Background(), dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	n, err := questions.NewPgRepository(pool).UpsertQuestions(context.Background(), items)
	if err != nil {
		fmt.Fprintf(os.Stderr, "import questions: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Imported %d questions from %s\n", n, *filePath)
}