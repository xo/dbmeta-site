---
title: List the tables of a database in Go
description: List tables and views in Go for PostgreSQL, MySQL, SQLite, SQL Server and more with dbmeta. Filter by schema, by name pattern and by type. Real output.
sidebar:
  order: 1
---

To list the tables of a database in Go, you can read `information_schema` yourself, but its shape differs between products, and SQLite has none. `dbmeta.Tables` gives the same `dbmeta.Table` value for every database.

## List every table and view

```go
m, err := dbmeta.Open(ctx, dbmeta.PostgreSQL, db)
if err != nil {
	return err
}
for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{Schema: "public"}) {
	if err != nil {
		return err
	}
	fmt.Println(t.Schema, t.Name, t.Type)
}
```

Replace `dbmeta.PostgreSQL` with the dialect of your database and the loop stays the same. `db` is any `*sql.DB`, `*sql.Tx` or `*sql.Conn`.

## Keep only tables, or only names that match

`Args.Types` keeps the kinds that you name, such as `table` and `view`. `Args.Name` is a pattern, and `%` matches any run of characters.

<!-- include examples/tables-filter/main.go#main -->
```go
// Only base tables, so that views are left out.
fmt.Println("tables:")
for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{Types: []string{"table"}}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(" ", t.Name)
}

// A name pattern. % matches any run of characters, as in SQL LIKE.
fmt.Println("names that start with re:")
for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{Name: "re%"}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(" ", t.Name, t.Type)
}
```
<!-- /include -->

<!-- output examples/tables-filter -->
```text
tables:
  author
  book
  review
names that start with re:
  recent_book view
  review table
```
<!-- /output -->

## What a Table holds

A `dbmeta.Table` has `Schema`, `Name` and `Type`. It also has facts that a database can give, such as `Comment`, `Owner`, `Size` and `Rows`. A fact that the database does not have is absent and is not zero. SQLite has no table comment, so `Comment.Valid` is false. See [NULL is not empty](/concepts/nulls/).

## System tables

By default dbmeta leaves out the objects that the database keeps for itself, such as `pg_catalog` in PostgreSQL. Set `Args.WithSystem` to true to include them.

## Other kinds of object

The same pattern lists everything else: `dbmeta.Schemas`, `dbmeta.Sequences`, `dbmeta.Functions`, `dbmeta.Roles` and many more. See [the kinds of object](/reference/object-kinds/).
