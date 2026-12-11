---
title: The dbmeta catalog as JSON
description: A machine readable list of every kind of object that dbmeta reads, its Go value, fields and parameters, and every database that answers it. Made from dbmeta itself.
sidebar:
  order: 3
---

[/api/catalog.json](/api/catalog.json) lists what dbmeta can answer. A program or an agent can read it to learn the API without reading the source. The build of this site makes the file from the release of dbmeta that `go.mod` pins, so it cannot differ from the library.

## The shape

```json
{
  "module": "github.com/xo/dbmeta",
  "version": "v0.54.1",
  "kinds": [
    {
      "name": "tables",
      "value": "dbmeta.Tables",
      "fields": ["catalog", "schema", "name", "type", "..."],
      "params": ["schema", "name", "with_system", "types"],
      "answered_by": ["postgres", "mariadb", "mysql", "sqlite3", "..."]
    }
  ],
  "databases": [
    {
      "id": "postgres",
      "name": "PostgreSQL",
      "dialect": "dbmeta.PostgreSQL",
      "dialect_name": "postgres",
      "embedded": false,
      "answers": 69,
      "kinds": ["tables", "schemas", "..."]
    }
  ]
}
```

- `kinds[].value` is the Go value that reads the kind.
- `kinds[].fields` are the result columns, in order. `params` are the arguments that the query takes.
- `databases[].dialect` is the Go constant to pass to `dbmeta.Open` or `dbmeta.New`.
- `databases[].id` is a product. MariaDB and MySQL share one dialect and have two ids.
- `answers` is the count for the newest release of the product. An older release can answer fewer.

To ask about one release, build a `dbmeta.Meta` for it and call `Query.Support(m)`. See [handle a kind that a database does not have](/guides/handle-unsupported-kinds/).
