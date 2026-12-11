---
title: Version-aware catalog queries for 49 databases
description: dbmeta picks the text of each query from the server version, so PostgreSQL 9.6 and 19, or MariaDB and MySQL, each get the right SQL. See the two statements.
sidebar:
  order: 3
---

A catalog changes between releases. A column arrives, a view is renamed, or a table moves. A query that works on PostgreSQL 19 can fail on 9.6. dbmeta holds one query for each kind of object, and the query has fragments that apply from a given version.

## The same question on two releases

`Build` returns the statement for a `Meta` and runs nothing. It needs no connection. This program asks for the columns of a table on PostgreSQL 9.6 and on PostgreSQL 19.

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

Here is the output. Read the lines for `identity`, `generated` and `compression`.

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

On 9.6 those three columns are `NULL`, because the release has no source for them. On 19 they come from the catalog. Both statements return the same columns in the same order. This is a rule of dbmeta: a fragment never changes the set of columns that a query returns. Where a release has no source, the query pads with `NULL`, and the field is absent. See [NULL is not empty](/concepts/nulls/).

## Detect the version, or say it

`Dialect.Version` reads the version from a connection. `dbmeta.New` takes a version that you give it. A proxy can hide the real server, and a compatible product can report a version that it does not behave like. So the caller always decides.

<!-- include examples/version/main.go#main -->
```go
// Read the version from the server.
versions, err := dbmeta.SQLite3.Version(ctx, db)
if err != nil {
	log.Fatal(err)
}
fmt.Println("server:", versions)
fmt.Println("at least 3.35:", versions.Main().AtLeast(dbmeta.V(3, 35)))

// Or say what the version is. A proxy can hide the server, and a test has
// no server at all. dbmeta never detects a version behind your back.
var forced dbmeta.VersionSet
forced.Set("", dbmeta.ParseVersion("9.6"))
m, err := dbmeta.New(dbmeta.PostgreSQL, forced)
if err != nil {
	log.Fatal(err)
}
fmt.Println("forced:", m.Dialect(), m.Version().Main())
```
<!-- /include -->

<!-- output examples/version -->
```text
server: SQLite 3.54.1
at least 3.35: true
forced: postgres 9.6
```
<!-- /output -->

## Two products, one dialect

MariaDB and MySQL share the dialect `dbmeta.MySQL`. Their version numbers have no relation: MariaDB is at 13 and MySQL is at 26. A fragment for one of them is gated on the product, and never on the number alone. The same holds for Cassandra and ScyllaDB.

## Which releases are tested

Every release of every database sits in one of five tiers: Tested, Nightly, Verified, Staged and Archived. Read [the databases reference](/reference/databases/) before you rely on a release.
