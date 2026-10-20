// Command loadcourse validates the lesson files and loads approved lessons
// into PostgreSQL.
//
//	go run ./cmd/loadcourse -check        # validate only, no database (used in CI)
//	go run ./cmd/loadcourse               # validate, migrate, then load approved lessons
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Make-life-easy/learn-telugu-backend/internal/course"
	"github.com/Make-life-easy/learn-telugu-backend/internal/db"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "loadcourse:", err)
		os.Exit(1)
	}
}

func run() error {
	dir := flag.String("dir", "content", "directory with lesson YAML files")
	check := flag.Bool("check", false, "validate only; do not touch the database")
	flag.Parse()

	lessons, err := course.ReadDir(os.DirFS(*dir), ".")
	if err != nil {
		return fmt.Errorf("read %s: %w", *dir, err)
	}
	if problems := append(course.Validate(lessons), course.ValidateApproved(lessons)...); len(problems) > 0 {
		var b strings.Builder
		for _, p := range dedupe(problems) {
			b.WriteString("\n  " + p.String())
		}
		return fmt.Errorf("%d problem(s) in %s:%s", len(dedupe(problems)), *dir, b.String())
	}

	approved := course.Approved(lessons)
	fmt.Printf("%d lesson file(s) valid, %d approved\n", len(lessons), len(approved))
	if *check {
		return nil
	}

	url := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if url == "" {
		return errors.New("DATABASE_URL is required (or use -check)")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	if err := course.Store(ctx, pool, approved); err != nil {
		return err
	}
	fmt.Printf("loaded %d approved lesson(s)\n", len(approved))
	return nil
}

// dedupe drops problems reported twice (once for all files, once for the
// approved subset).
func dedupe(ps []course.Problem) []course.Problem {
	seen := map[course.Problem]bool{}
	var out []course.Problem
	for _, p := range ps {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
