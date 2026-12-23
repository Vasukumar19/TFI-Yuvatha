package main

import (
	"context"
	"fmt"
	"os"

	"tfi-yuvatha/backend/internal/admin"
	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/moderation"
	"tfi-yuvatha/backend/internal/platform/db"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/import-talent <path/to/talent.csv>")
		os.Exit(1)
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL required")
		os.Exit(1)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer pool.Close()

	var adm auth.User
	if err := pool.QueryRow(ctx, `SELECT id::text, handle, role FROM users WHERE role = 'admin' ORDER BY created_at ASC LIMIT 1`).Scan(&adm.ID, &adm.Handle, &adm.Role); err != nil {
		fmt.Fprintln(os.Stderr, "no admin user found to attribute audit log:", err)
		os.Exit(1)
	}
	svc := admin.NewService(pool, moderation.DefaultFilter())
	rep, err := svc.ImportTalentCSV(ctx, &adm, string(raw), false, false, "CLI initial import of data/talent.csv")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("added=%d updated=%d skipped=%d errors=%d\n", rep.Added, rep.Updated, rep.Skipped, len(rep.Errors))
	for _, e := range rep.Errors {
		fmt.Printf("  line %d: %s\n", e.Line, e.Message)
	}
}