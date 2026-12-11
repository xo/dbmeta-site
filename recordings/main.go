// Command recordings creates a small shop schema on a real server and prints
// what dbmeta reads from it. The output is on the page "Output from real
// servers". CI never runs this program, because it needs a server. The page
// says which release made each output and how to make it again.
//
// Usage:
//
//	recordings <postgres|mysql|sqlserver> <dsn>
package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"os"
	"regexp"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
)

//go:embed schema/*.sql
var schemas embed.FS

// product is what differs between the servers.
type product struct {
	dialect dbmeta.Dialect
	driver  string
	file    string
	batches *regexp.Regexp // splits the script into batches, or nil for one statement per semicolon
	reset   []string       // removes the schema of an earlier run, so that the program can run twice
}

var products = map[string]product{
	"postgres": {dbmeta.PostgreSQL, "pgx", "schema/postgres.sql", nil,
		[]string{"DROP SCHEMA IF EXISTS shop CASCADE"}},
	"mysql": {dbmeta.MySQL, "mysql", "schema/mysql.sql", nil,
		[]string{"DROP DATABASE IF EXISTS shop"}},
	"sqlserver": {dbmeta.SQLServer, "sqlserver", "schema/sqlserver.sql", regexp.MustCompile(`(?m)^GO\s*$`),
		[]string{
			"DROP VIEW IF EXISTS shop.recent_book",
			"DROP TABLE IF EXISTS shop.book",
			"DROP TABLE IF EXISTS shop.author",
			"DROP SCHEMA IF EXISTS shop",
		}},
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: recordings <postgres|mysql|sqlserver> <dsn>")
	}
	p, ok := products[os.Args[1]]
	if !ok {
		log.Fatalf("unknown product %q", os.Args[1])
	}
	if err := run(context.Background(), p, os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, p product, dsn string) error {
	db, err := sql.Open(p.driver, dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	script, err := schemas.ReadFile(p.file)
	if err != nil {
		return fmt.Errorf("reading %s: %w", p.file, err)
	}
	for _, stmt := range append(p.reset, split(p, string(script))...) {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("creating the schema: %w\n%s", err, stmt)
		}
	}
	m, err := dbmeta.Open(ctx, p.dialect, db)
	if err != nil {
		return fmt.Errorf("opening dbmeta: %w", err)
	}
	fmt.Println(m)
	args := dbmeta.Args{Schema: "shop"}

	fmt.Println("\ntables")
	for t, err := range dbmeta.Tables.Each(ctx, m, db, args) {
		if err != nil {
			return fmt.Errorf("reading tables: %w", err)
		}
		fmt.Printf("  %-12s %-6s comment=%s\n", t.Name, t.Type, null(t.Comment))
	}
	fmt.Println("\ncolumns of book")
	for c, err := range dbmeta.Columns.Each(ctx, m, db, dbmeta.Args{Schema: "shop", Parent: "book"}) {
		if err != nil {
			return fmt.Errorf("reading columns: %w", err)
		}
		fmt.Printf("  %-10s %-14s nullable=%-5t pk=%-5t default=%s\n", c.Name, c.DataType, c.Nullable, c.PrimaryKey, null(c.Default))
	}
	fmt.Println("\nindexes of book")
	for i, err := range dbmeta.Indexes.Each(ctx, m, db, dbmeta.Args{Schema: "shop", Parent: "book"}) {
		if err != nil {
			return fmt.Errorf("reading indexes: %w", err)
		}
		fmt.Printf("  %-28s unique=%-5t type=%s\n", i.Name, i.Unique, i.Type)
	}
	fmt.Println("\nconstraints of book")
	for c, err := range dbmeta.Constraints.Each(ctx, m, db, dbmeta.Args{Schema: "shop", Parent: "book"}) {
		if err != nil {
			return fmt.Errorf("reading constraints: %w", err)
		}
		fmt.Printf("  %-28s %-12s definition=%s\n", c.Name, c.Type, null(c.Definition))
	}
	fmt.Println("\nviews")
	for v, err := range dbmeta.Views.Each(ctx, m, db, args) {
		if err != nil {
			return fmt.Errorf("reading views: %w", err)
		}
		fmt.Printf("  %-12s definition=%s\n", v.Name, oneLine(null(v.Definition)))
	}
	return nil
}

// split cuts a script into the statements to run.
func split(p product, script string) []string {
	var parts []string
	if p.batches != nil {
		parts = p.batches.Split(script, -1)
	} else {
		parts = regexp.MustCompile(`;\s*\n\s*\n`).Split(script, -1)
	}
	var out []string
	for _, s := range parts {
		if s = trim(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func trim(s string) string {
	return regexp.MustCompile(`^\s+|[\s;]+$`).ReplaceAllString(s, "")
}

func oneLine(s string) string {
	return regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
}

// null prints the value of a nullable field, or NULL.
func null[T any](v sql.Null[T]) string {
	if !v.Valid {
		return "NULL"
	}
	return fmt.Sprint(v.V)
}
