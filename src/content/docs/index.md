---
title: Database schema introspection for Go
description: dbmeta reads database metadata in Go, such as tables, columns, indexes and constraints, for 49 databases with one API and no dependencies.
template: splash
tableOfContents: false
hero:
  tagline: Read the tables, columns, indexes and constraints of any database from Go, with one API. 49 databases. No dependencies. Read only.
  image:
    file: ../../assets/logo.svg
  actions:
    - text: Quick start
      link: /start/quick-start/
      icon: right-arrow
      variant: primary
    - text: Install
      link: /start/install/
      variant: secondary
    - text: dbmeta on GitHub
      link: https://github.com/xo/dbmeta
      icon: external
      variant: minimal
---

<ul class="facts">
  <li><strong>49</strong><span>databases</span></li>
  <li><strong>80</strong><span>kinds of object</span></li>
  <li><strong>0</strong><span>dependencies</span></li>
  <li><strong>0</strong><span>writes to your database</span></li>
</ul>

dbmeta is a Go library. Metadata is the description of what a database holds: its schemas, tables, columns, indexes, constraints, functions, roles and privileges. dbmeta asks the database for that description and returns it as Go values.

One API answers for every database. You ask for the tables, and you get the same Go type from PostgreSQL, MySQL, SQLite, SQL Server, Oracle, ClickHouse and the rest. You open the connection with the driver that you like. dbmeta imports no driver.

## A first look

This program opens a database, reads its version and lists its tables. Nothing in it depends on the database, except the name of the dialect.

<!-- include examples/quickstart/main.go#main -->
```go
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
```
<!-- /include -->

Its output:

<!-- output examples/quickstart -->
```text
SQLite 3.54.1
author       table
book         table
recent_book  view
review       table
```
<!-- /output -->

Every program on this site is in the [repository of the site](https://github.com/xo/dbmeta-site/tree/main/examples). A test runs each one and compares what it prints with the output on the page. So the output is real.

## What makes it different

- It follows PostgreSQL. The shape of every answer follows the `psql` metadata commands, so a table, a column and an index mean the same thing everywhere. Read [how it works](/concepts/how-it-works/).
- It knows the release. A query changes with the server version, and dbmeta picks the right text. The same question to PostgreSQL 9.6 and PostgreSQL 19 gets two different statements. Read [versions](/concepts/versions/).
- It does not hide a NULL. A column with no comment is absent, and it is not an empty string. Read [NULL is not empty](/concepts/nulls/).
- It is read only and it has no dependencies. The root module needs the standard library and nothing else.
- Real servers test it. CI starts real database servers and runs every query against them. Read [about the project](/project/about/).

## Find what you need

- [List the tables of a database in Go](/guides/list-tables-in-go/)
- [Get the columns of a table in Go](/guides/get-columns-in-go/)
- [Find the indexes and constraints of a table](/guides/indexes-and-constraints-in-go/)
- [Find foreign keys that have no index](/guides/foreign-keys-without-an-index/)
- [See the SQL that dbmeta runs](/guides/see-the-sql/)
- The SQL of [constraints](/guides/constraints/), [privileges](/guides/privileges/), [sequences](/guides/sequences/), [views](/guides/views/) and [functions](/guides/functions/) in three databases
- Real output from [PostgreSQL, MariaDB and SQL Server](/guides/output-from-real-servers/)
- One page for each database: [PostgreSQL](/databases/postgresql/), [MariaDB](/databases/mariadb/), [MySQL](/databases/mysql/), [SQLite](/databases/sqlite/), [DuckDB](/databases/duckdb/) and [SQL Server](/databases/sql-server/)
- [The 80 kinds of object](/reference/object-kinds/) and [the 49 databases](/reference/databases/)

## For coding agents

[/llms.txt](/llms.txt) lists every page as Markdown. [/llms-full.txt](/llms-full.txt) holds the whole site in one file. Add `.md` to the address of a page for its Markdown. [/api/catalog.json](/api/catalog.json) lists every kind of object, its fields and the databases that answer it. Read [For coding agents](/project/for-agents/).
