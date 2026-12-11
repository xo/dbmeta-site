// Package demo holds the sample database that the examples of the site read.
// It is an in-memory SQLite database, so that every example runs with no
// server and prints the same output on every computer.
package demo

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	_ "modernc.org/sqlite"
)

// Schema is the SQL that creates the sample database.
//
//go:embed schema.sql
var Schema string

// Open returns a new in-memory SQLite database that holds Schema.
func Open(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, fmt.Errorf("opening the sample database: %w", err)
	}
	// An in-memory database belongs to one connection.
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, Schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("creating the sample schema: %w", err)
	}
	return db, nil
}
