---
title: NULL is not empty - how dbmeta returns absent values
description: dbmeta returns a value that a database does not have as sql.Null, never as an empty string or zero. See why, with a real example in Go.
sidebar:
  order: 2
---

A database can say "no value", and that is different from "the empty string" and from "zero". dbmeta keeps the two apart.

## The rule

A field that can be absent has the type `sql.Null[T]`. The standard library defines it. It has `V`, the value, and `Valid`, which is true when the value is present.

```go
type Column struct {
	// ...
	Default sql.Null[string]
	Comment sql.Null[string]
	// ...
}
```

You read a field in one of two ways. If you need to tell absent from empty, test `Valid`. If you only print it, read `.V`, which is the empty string when the value is absent.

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

The column `price` has a default of `9.99`. The other columns have none, and the program says so.

## Why dbmeta does not use COALESCE

A query that turns a NULL into an empty string loses a fact. A comment of `''` and no comment are different. A table size of `0` and an unknown size are different too. A program that reads the result cannot get the fact back.

dbmeta never wraps a nullable catalog column in `COALESCE`, and it never pads a missing column with a literal. A release that has no source for a column selects `NULL AS "name"`. The field is then absent, and a program can tell that the server is too old to say.

## Absent because the server is too old

The same rule covers a version difference. In the PostgreSQL columns query, the column `identity` is `a.attidentity` on a release that has it. On release 9.6 it is `NULL AS "identity"`. See [versions](/concepts/versions/) for the two statements side by side.

## Why this matters for a consumer

A tool that shows the metadata can print an absent comment as nothing. A code generator can choose a pointer type for a nullable column and a plain type for the rest. Both read the same rows. dbmeta never decides how to show a fact, so one set of queries serves them both.
