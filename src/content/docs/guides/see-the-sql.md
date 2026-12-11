---
title: See the SQL that dbmeta runs
description: Get the exact SQL statement for a metadata query without running it, for any database and release, with dbmeta Query.Build. Use it to log, review or run the statement yourself.
sidebar:
  order: 5
---

`Query.Build` returns the statement and its arguments, and runs nothing. You need no connection, only a `Meta`.

<!-- include examples/sql/main.go#main -->
```go
// Build returns a statement and runs nothing. No connection is needed.
args := dbmeta.Args{Schema: "public", Parent: "book"}.Map()
for _, release := range []string{"9.6", "19"} {
	var versions dbmeta.VersionSet
	versions.Set("", dbmeta.ParseVersion(release))
	m, err := dbmeta.New(dbmeta.PostgreSQL, versions)
	if err != nil {
		log.Fatal(err)
	}
	query, params, err := dbmeta.Columns.Build(m, args)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("-- PostgreSQL %s, parameters %v\n%s\n\n", release, params, query)
}
```
<!-- /include -->

<!-- output examples/sql -->
```text
-- PostgreSQL 9.6, parameters [public public book book  ]
SELECT current_database() AS "catalog"
, n.nspname AS "schema"
, c.relname AS "table"
, a.attname AS "name"
, a.attnum AS "ordinal"
, pg_catalog.format_type(a.atttypid, a.atttypmod) AS "data_type"
, NOT a.attnotnull AS "nullable"
, pg_catalog.pg_get_expr(d.adbin, d.adrelid, true) AS "default"
, COALESCE(a.attnum = ANY(pk.indkey), FALSE) AS "primary_key"
, NULL AS "identity"
, NULL AS "generated"
, pg_catalog.col_description(c.oid, a.attnum) AS "comment"
, co.collname AS "collation"
, CASE a.attstorage WHEN 'p' THEN 'plain' WHEN 'm' THEN 'main' WHEN 'e' THEN 'external' WHEN 'x' THEN 'extended' ELSE a.attstorage::text END AS "storage"
, NULL AS "compression"
, NULLIF(a.attstattarget, -1)::integer AS "stats_target"
FROM pg_catalog.pg_attribute a
JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
LEFT JOIN pg_catalog.pg_index pk ON pk.indrelid = a.attrelid AND pk.indisprimary
LEFT JOIN pg_catalog.pg_collation co ON co.oid = a.attcollation
WHERE a.attnum > 0 AND NOT a.attisdropped
AND ($1 = '' OR n.nspname LIKE $2)
AND ($3 = '' OR c.relname LIKE $4)
AND ($5 = '' OR a.attname LIKE $6)
ORDER BY 2, 3, 5

-- PostgreSQL 19, parameters [public public book book  ]
SELECT current_database() AS "catalog"
, n.nspname AS "schema"
, c.relname AS "table"
, a.attname AS "name"
, a.attnum AS "ordinal"
, pg_catalog.format_type(a.atttypid, a.atttypmod) AS "data_type"
, NOT a.attnotnull AS "nullable"
, pg_catalog.pg_get_expr(d.adbin, d.adrelid, true) AS "default"
, COALESCE(a.attnum = ANY(pk.indkey), FALSE) AS "primary_key"
, a.attidentity AS "identity"
, a.attgenerated AS "generated"
, pg_catalog.col_description(c.oid, a.attnum) AS "comment"
, co.collname AS "collation"
, CASE a.attstorage WHEN 'p' THEN 'plain' WHEN 'm' THEN 'main' WHEN 'e' THEN 'external' WHEN 'x' THEN 'extended' ELSE a.attstorage::text END AS "storage"
, CASE a.attcompression WHEN 'p' THEN 'pglz' WHEN 'l' THEN 'lz4' END AS "compression"
, NULLIF(a.attstattarget, -1)::integer AS "stats_target"
FROM pg_catalog.pg_attribute a
JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
LEFT JOIN pg_catalog.pg_index pk ON pk.indrelid = a.attrelid AND pk.indisprimary
LEFT JOIN pg_catalog.pg_collation co ON co.oid = a.attcollation
WHERE a.attnum > 0 AND NOT a.attisdropped
AND ($1 = '' OR n.nspname LIKE $2)
AND ($3 = '' OR c.relname LIKE $4)
AND ($5 = '' OR a.attname LIKE $6)
ORDER BY 2, 3, 5
```
<!-- /output -->

## Why use it

- To log or to review the statement that a tool runs.
- To run it yourself, with your own tracing, timeouts or connection.
- To learn the catalog. The statements are hand written and tested against real servers, so they are a good reference for "how do I list the indexes of a table in SQL Server".

The second value that `Build` returns is the arguments, in order. Pass both to `QueryContext`. The placeholders are the ones of the database: `$1` for PostgreSQL, `?` for MySQL, `:1` for Oracle and `@p1` for SQL Server.

## Describe a query

`Query.Fields(m)` lists the columns that the statement returns, and `Query.Params(m)` lists the arguments that it takes. `dbmeta.Queries()` lists every query. This is how [the catalog](/reference/api-catalog/) is made.
