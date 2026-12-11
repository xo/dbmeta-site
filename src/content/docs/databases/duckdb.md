---
title: "Read DuckDB metadata in Go with dbmeta"
description: "What dbmeta reads from a DuckDB database, why no permission or server is involved, and what the duckdb_ table functions give that SQLite does not."
sidebar:
  order: 5
---

DuckDB runs inside your program. dbmeta answers 23 of the 80 [kinds of object](/reference/object-kinds/) on it, which is more than SQLite, because its catalog is rich: comments on most objects, enumerated types, sequences with bounds, and constraints that name both the columns of a key and the columns that it references. The dialect is `dbmeta.DuckDB`.

## Which permission a user needs

None. DuckDB has no users, so the answer does not depend on who asks.

## How the catalog is read

DuckDB publishes its catalog as table functions named `duckdb_columns()`, `duckdb_tables()` and so on, and they behave like tables in a `FROM` clause. Each one has an `internal` flag, so hiding the system objects is one clause, with no list of schema names to keep up to date. Where PostgreSQL has an array, DuckDB has a list, and `unnest` turns it into rows.

## Which release

The release is the one that the Go driver was built with, so the model has no version gate and there is nothing to start in a container. The driver, `duckdb/duckdb-go`, needs cgo. dbmeta allows that in its test module only, and the dbmeta package stays pure Go.

## Tiers

DuckDB is Tested, which means CI runs it on every change.

## Next

- Run [the quick start](/start/quick-start/) against your own connection.
- Read [the object kinds](/reference/object-kinds/) to see what each kind returns.
- See [the databases reference](/reference/databases/) for the tiers of every product.

