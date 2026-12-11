---
title: Read indexes and constraints in Go
description: List the indexes, the index columns, the constraints and the foreign keys of a table in Go with dbmeta. Each answer is flat rows, in text for a person and in parts for a program.
sidebar:
  order: 3
---

dbmeta answers indexes and constraints in two forms. One form is a line for a person to read. The other form is parts, for a program.

## Indexes

`dbmeta.Indexes` gives one row for each index. `dbmeta.IndexColumns` gives one row for each column of an index, in order.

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

An index on an expression has no column name. Its `Expression` field holds the text, and `Name` is absent.

## Constraints

`dbmeta.Constraints` gives one row for each constraint, with its definition as text. `dbmeta.ConstraintColumns` gives the same facts in parts. A composite key is several rows with the same `Constraint`, told apart by `Ordinal`. For a foreign key, the `Foreign` fields name what the column points at.

<!-- include examples/constraints/main.go#main -->
```go
// A constraint has its definition as text, for a person to read.
for c, err := range dbmeta.Constraints.Each(ctx, m, db, dbmeta.Args{Parent: "review"}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-12s %-12s %s\n", c.Name, c.Type, c.Definition.V)
}

// The same facts in parts, for a program. A composite key is several rows.
fmt.Println()
for c, err := range dbmeta.ConstraintColumns.Each(ctx, m, db, dbmeta.Args{Parent: "review"}) {
	if err != nil {
		log.Fatal(err)
	}
	if c.ForeignTable.Valid {
		fmt.Printf("%s.%s -> %s.%s\n", c.Table, c.Name, c.ForeignTable.V, c.ForeignName.V)
	}
}
```
<!-- /include -->

<!-- output examples/constraints -->
```text
fk_review_0  foreign key  FOREIGN KEY (book_id) REFERENCES book(id)
pk_review    primary key  PRIMARY KEY (id)

review.book_id -> book.id
```
<!-- /output -->

Never parse the text of a definition. It is made for a person. Read the parts.

## What a database does not answer

The model for SQLite answers 15 kinds, and the model for PostgreSQL answers 69. A constraint kind that SQLite does not report is not in the rows, and the question about it is not an error. If you need to know whether a database answers a kind, ask `Support`. See [handle a kind that a database does not have](/guides/handle-unsupported-kinds/).
