---
title: How dbmeta works - dialects, queries and arguments
description: The five ideas of the dbmeta API in Go. A Dialect names the database, a Meta holds the version, a Query reads one kind of object, and Args narrows it.
sidebar:
  order: 1
---

dbmeta has five ideas. Learn them once and every kind of object works the same way.

## Dialect

A `dbmeta.Dialect` names a family of databases, such as `dbmeta.PostgreSQL`, `dbmeta.MySQL` or `dbmeta.SQLite3`. You choose it. dbmeta never detects it, because it never opens a connection of its own.

If you have a URL, the package `dburl` parses it and gives you the dialect in `URL.Dialect`. Read that field and not `URL.Driver`. Two drivers can serve one dialect. For example `pgx` and `postgres` are both PostgreSQL.

## Meta

A `*dbmeta.Meta` holds the dialect and the version of the server. It decides which text of each query applies. Two functions make one:

- `dbmeta.Open(ctx, dialect, db)` reads the version from the server.
- `dbmeta.New(dialect, versions)` takes a version that you give it, with no server.

See [versions](/concepts/versions/).

## Query

There is one query value for each kind of object, such as `dbmeta.Tables`, `dbmeta.Columns` and `dbmeta.Indexes`. The type of the value says what you get back, so `dbmeta.Tables` gives `dbmeta.Table` values. The [reference of kinds](/reference/object-kinds/) lists all 80.

A query has these methods:

| Method | What it does |
| --- | --- |
| `Each(ctx, m, db, args)` | Runs the query and returns an iterator of rows. |
| `All(ctx, m, db, map)` | The same, with the arguments as a map. It refuses an argument that the query does not take. |
| `Build(m, map)` | Returns the SQL and its arguments and runs nothing. |
| `Support(m)` | Says whether this database answers the question. |
| `Fields(m)` and `Params(m)` | Describe the columns that come back and the arguments that go in. |

## Args

`dbmeta.Args` narrows a query. One `Args` value works for every query. A query uses the fields that it takes and leaves out the others.

| Field | Meaning |
| --- | --- |
| `Schema` | the name pattern of the schema |
| `Parent` | the name pattern of the object that holds this one, such as the table of a column |
| `Name` | the name pattern of the object itself |
| `Types` | the kinds of table to return, such as `table` and `view` |
| `WithSystem` | include the objects that the database keeps for itself |

A pattern uses `%` for any run of characters. [Search with psql patterns](/guides/search-with-patterns/) shows how to turn a pattern such as `public.film*` into these fields.

## Queryer

The database is a `dbmeta.Queryer`. It has one method, `QueryContext`. `*sql.DB`, `*sql.Tx` and `*sql.Conn` all fit.

## A child is its own kind

dbmeta never puts a list inside a row. The columns of a table are not a slice on `Table`. They are the rows of `dbmeta.Columns`, and the columns of an index are the rows of `dbmeta.IndexColumns`. Each kind needs one statement, and the rows are flat. This is why every kind can stream.
