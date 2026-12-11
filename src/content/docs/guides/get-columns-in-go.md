---
title: Get the columns of a table in Go
description: Read the column names, types, nullability, defaults and primary key of a table in Go with dbmeta. Works for PostgreSQL, MySQL, SQLite and many more databases.
sidebar:
  order: 2
---

Name the table in `Args.Parent`, and read `dbmeta.Columns`.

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

## The fields of a Column

| Field | Meaning |
| --- | --- |
| `Name`, `Ordinal` | the name of the column and its place, from 1 |
| `DataType` | the type as the database writes it, such as `NUMERIC(8, 2)` |
| `Nullable` | true when the column accepts NULL |
| `Default` | the default expression, absent when there is none |
| `PrimaryKey` | true when the column is part of the primary key |
| `Identity`, `Generated` | how the database fills the column, absent when it does not |
| `Comment`, `Collation` | the comment and the collation, absent when there is none |

A `Column` has more fields for the databases that have more to say, such as `Storage` and `Compression` in PostgreSQL. A field that a database cannot answer is absent.

## The columns of every table at once

Leave `Parent` empty and set `Schema`. Each column holds the name of its table in `Table`. This is one statement, and it is the cheap way to read a whole schema.

## The type, as a program wants it

`DataType` is the text that the database prints. A code generator can map it to a Go type. [dbtpl](https://github.com/xo/dbtpl), a code generator, reads its metadata with dbmeta.
