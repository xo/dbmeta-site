---
title: "List sequences in SQL: PostgreSQL, MySQL, SQL Server"
description: "The SQL that lists sequences in PostgreSQL and SQL Server, and the answer of MySQL, which has none. One Go call builds the statement or reports that it is not supported."
sidebar:
  order: 11
---

A sequence is an object that hands out numbers. PostgreSQL, MariaDB and SQL Server have them. MySQL does not. `dbmeta.Sequences` builds the right statement, and it says so when the database has none.

<!-- include examples/sql-sequences/main.go#main -->
```go
// The same call gives the statement of each database.
args := dbmeta.Args{Schema: "shop", Name: "orders"}.Map()
for _, p := range []struct {
	name    string
	dialect dbmeta.Dialect
	release string
}{
	{"PostgreSQL 19", dbmeta.PostgreSQL, "19"},
	{"MySQL 9.5", dbmeta.MySQL, "9.5"},
	{"SQL Server 2025", dbmeta.SQLServer, "17"},
} {
	var versions dbmeta.VersionSet
	versions.Set("", dbmeta.ParseVersion(p.release))
	m, err := dbmeta.New(p.dialect, versions)
	if err != nil {
		log.Fatal(err)
	}
	query, params, err := dbmeta.Sequences.Build(m, args)
	if errors.Is(err, dbmeta.ErrNotSupported) {
		// MySQL has no sequences. dbmeta says so and never returns an empty answer.
		fmt.Printf("-- %s: not supported\n\n", p.name)
		continue
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("-- %s, parameters %v\n%s\n\n", p.name, params, query)
}
```
<!-- /include -->

The first value of the arguments is whether to include system schemas. The next values are the schema and the name patterns, each given twice because the statement tests for an empty pattern and then matches it.

<!-- output examples/sql-sequences -->
```text
-- PostgreSQL 19, parameters [false shop shop orders orders]
SELECT n.nspname AS "schema"
, c.relname AS "name"
, pg_catalog.format_type(s.seqtypid, NULL) AS "data_type"
, s.seqstart AS "start"
, s.seqmin AS "minimum"
, s.seqmax AS "maximum"
, s.seqincrement AS "increment"
, s.seqcycle AS "cycles"
, COALESCE((SELECT pg_catalog.quote_ident(dn.nspname) || '.' || pg_catalog.quote_ident(dc.relname) || '.' || da.attname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_class dc ON dc.oid = d.refobjid JOIN pg_catalog.pg_namespace dn ON dn.oid = dc.relnamespace JOIN pg_catalog.pg_attribute da ON da.attrelid = d.refobjid AND da.attnum = d.refobjsubid WHERE d.objid = c.oid AND d.deptype IN ('a', 'i') LIMIT 1), '') AS "owned_by"
, pg_catalog.obj_description(c.oid, 'pg_class') AS "comment"
, s.seqcache AS "cache_size"
, (SELECT d.deptype = 'i' FROM pg_catalog.pg_depend d WHERE d.objid = c.oid AND d.classid = 'pg_catalog.pg_class'::pg_catalog.regclass AND d.refclassid = 'pg_catalog.pg_class'::pg_catalog.regclass AND d.refobjsubid > 0 AND d.deptype IN ('a', 'i') LIMIT 1) AS "identity"
, pg_catalog.pg_table_is_visible(c.oid) AS "visible"
, CASE WHEN pg_catalog.has_sequence_privilege(c.oid, 'SELECT, USAGE') THEN pg_catalog.pg_sequence_last_value(c.oid)::text END AS "last_value"
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
LEFT JOIN pg_catalog.pg_sequence s ON s.seqrelid = c.oid
WHERE c.relkind = 'S'
AND ($1 OR (n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'))
AND ($2 = '' OR n.nspname LIKE $3)
AND ($4 = '' OR c.relname LIKE $5)
ORDER BY 1, 2

-- MySQL 9.5: not supported

-- SQL Server 2025, parameters [false shop shop orders orders]
SELECT s.name AS "schema"
, q.name AS "name"
, ty.name AS "data_type"
, CAST(q.start_value AS bigint) AS "start"
, CAST(q.minimum_value AS bigint) AS "minimum"
, CAST(q.maximum_value AS bigint) AS "maximum"
, CAST(q.increment AS bigint) AS "increment"
, q.is_cycling AS "cycles"
, '' AS "owned_by"
, (SELECT CAST(p.value AS nvarchar(max)) FROM sys.extended_properties p WHERE p.class = 1 AND p.major_id = q.object_id AND p.minor_id = 0 AND p.name = 'MS_Description') AS "comment"
, CAST(q.cache_size AS bigint) AS "cache_size"
, CAST(q.last_used_value AS nvarchar(40)) AS "last_value"
FROM sys.sequences q
JOIN sys.schemas s ON s.schema_id = q.schema_id
JOIN sys.types ty ON ty.user_type_id = q.user_type_id
WHERE (@p1 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p2 = '' OR s.name LIKE @p3)
AND (@p4 = '' OR q.name LIKE @p5)
ORDER BY 1, 2
```
<!-- /output -->

## What differs

PostgreSQL reads `pg_sequence` and reports the owner column and the last value, when the user can see it. SQL Server reads `sys.sequences`. MySQL has no sequence object, so `Build` returns `ErrNotSupported`. That is different from an empty result, which says that a database has no sequence. See [handle unsupported kinds](/guides/handle-unsupported-kinds/).

## Run it

Pass the statement and the arguments to `QueryContext` of your own connection. Or give dbmeta a connection and read each row as a Go value, as in [the quick start](/start/quick-start/).
