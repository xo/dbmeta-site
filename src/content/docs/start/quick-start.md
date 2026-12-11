---
title: Quick start - list tables, columns and indexes in Go
description: A complete Go program that opens a database, reads its version, and lists its tables, columns and indexes with dbmeta. Every output on this page is real.
sidebar:
  order: 2
---

This page reads a small sample database. The programs run against SQLite in memory, so you can run them on your computer with no server. To read another database, you change the driver and the dialect.

## The sample schema

An author writes books, and a book has reviews.

<!-- include internal/demo/schema.sql -->
```sql
CREATE TABLE author (
    id   INTEGER NOT NULL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    born DATE
);

CREATE TABLE book (
    id        INTEGER NOT NULL PRIMARY KEY,
    author_id INTEGER NOT NULL REFERENCES author (id),
    title     TEXT NOT NULL,
    isbn      TEXT,
    price     NUMERIC(8, 2) DEFAULT 9.99
);

CREATE TABLE review (
    id      INTEGER NOT NULL PRIMARY KEY,
    book_id INTEGER NOT NULL REFERENCES book (id),
    stars   INTEGER NOT NULL CHECK (stars BETWEEN 1 AND 5),
    body    TEXT
);

CREATE INDEX book_author ON book (author_id);

CREATE VIEW recent_book AS
    SELECT id, title FROM book ORDER BY id DESC LIMIT 10;
```
<!-- /include -->

## List the tables

This is a complete program. The code that comes after it on this page is the part that goes inside `main`, after the connection `db` and the `m` value are ready.

<!-- include examples/quickstart/main.go -->
```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
	_ "modernc.org/sqlite"

	"github.com/xo/dbmeta-site/internal/demo"
)

func main() {
	ctx := context.Background()
	// region:main
	// The caller opens the connection with the driver of its choice. dbmeta
	// imports no driver. This program uses the pure Go SQLite driver.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // an in-memory database belongs to one connection

	// Create the sample schema from the page. demo.Schema holds its SQL.
	if _, err := db.ExecContext(ctx, demo.Schema); err != nil {
		log.Fatal(err)
	}

	// The caller names the dialect, and dbmeta reads the server version.
	m, err := dbmeta.Open(ctx, dbmeta.SQLite3, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(m)

	// One loop, whatever the database is.
	for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-12s %s\n", t.Name, t.Type)
	}
	// endregion
}
```
<!-- /include -->

<!-- output examples/quickstart -->
```text
SQLite 3.54.1
author       table
book         table
recent_book  view
review       table
```
<!-- /output -->

`dbmeta.Open` reads the version of the server and returns a `*dbmeta.Meta`. A `Meta` names the dialect and the version, and it decides which text of each query applies. `dbmeta.Tables` is one query value. Its method `Each` returns an iterator, which runs the query and gives you one `dbmeta.Table` at a time.

## Get the columns of a table

Name the table in `Args.Parent`.

<!-- include examples/columns/main.go#main -->
```go
args := dbmeta.Args{Parent: "book"}
for c, err := range dbmeta.Columns.Each(ctx, m, db, args) {
	if err != nil {
		log.Fatal(err)
	}
	null := "NOT NULL"
	if c.Nullable {
		null = "NULL"
	}
	// Default is a sql.Null[string]. A column with no default is absent,
	// which is not the same as a default of the empty string.
	def := "no default"
	if c.Default.Valid {
		def = "default " + c.Default.V
	}
	fmt.Printf("%d %-10s %-14s %-9s %s\n", c.Ordinal, c.Name, c.DataType, null, def)
}
```
<!-- /include -->

<!-- output examples/columns -->
```text
1 id         INTEGER        NOT NULL  no default
2 author_id  INTEGER        NOT NULL  no default
3 title      TEXT           NOT NULL  no default
4 isbn       TEXT           NULL      no default
5 price      NUMERIC(8, 2)  NULL      default 9.99
```
<!-- /output -->

The default of a column is a `sql.Null[string]`. The column `isbn` has no default, so its `Default` is absent. See [NULL is not empty](/concepts/nulls/).

## Get the indexes

<!-- include examples/indexes/main.go#main -->
```go
// Each index is one row. The columns of an index are rows of their own.
for i, err := range dbmeta.Indexes.Each(ctx, m, db, dbmeta.Args{}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s on %s: unique=%t primary=%t\n", i.Name, i.Table, i.Unique, i.Primary)
}
fmt.Println()
for c, err := range dbmeta.IndexColumns.Each(ctx, m, db, dbmeta.Args{}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s.%s: column %d is %s\n", c.Table, c.Index, c.Ordinal, c.Name.V)
}
```
<!-- /include -->

<!-- output examples/indexes -->
```text
sqlite_autoindex_author_1 on author: unique=true primary=false
book_author on book: unique=false primary=false

book.book_author: column 1 is author_id
author.sqlite_autoindex_author_1: column 1 is name
```
<!-- /output -->

The index `sqlite_autoindex_author_1` is the index that SQLite made for the `UNIQUE` column `name`. dbmeta shows it, because the database has it.

## Next

- [How dbmeta works](/concepts/how-it-works/)
- [Find foreign keys that have no index](/guides/foreign-keys-without-an-index/)
- [See the SQL that dbmeta runs](/guides/see-the-sql/)
