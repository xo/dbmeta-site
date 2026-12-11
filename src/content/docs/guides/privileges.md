---
title: "List table privileges in SQL: PostgreSQL, MySQL, SQL Server"
description: "The SQL that lists who can read or write a table in PostgreSQL, MySQL and SQL Server, with the Go call that builds each statement for the release you name."
sidebar:
  order: 10
---

A privilege is a right that a user holds on an object. Each database stores it in a different place. `dbmeta.Privileges` is one query kind that reads the right place for the database you name.

<!-- include examples/sql-privileges/main.go#main -->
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
	query, params, err := dbmeta.Privileges.Build(m, args)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("-- %s, parameters %v\n%s\n\n", p.name, params, query)
}
```
<!-- /include -->

The first value of the arguments is whether to include system schemas. The next values are the schema and the name patterns, each given twice because the statement tests for an empty pattern and then matches it.

<!-- output examples/sql-privileges -->
```text
-- PostgreSQL 19, parameters [false shop shop orders orders]
SELECT n.nspname AS "schema"
, c.relname AS "name"
, CASE c.relkind WHEN 'r' THEN 'table' WHEN 'p' THEN 'partitioned table' WHEN 'v' THEN 'view' WHEN 'm' THEN 'materialized view' WHEN 'S' THEN 'sequence' WHEN 'f' THEN 'foreign table' ELSE c.relkind::text END AS "type"
, pg_catalog.array_to_string(c.relacl, E'\n') AS "access"
, COALESCE((SELECT pg_catalog.string_agg(a.attname || ':' || pg_catalog.array_to_string(a.attacl, ','), E'\n' ORDER BY a.attnum) FROM pg_catalog.pg_attribute a WHERE a.attrelid = c.oid AND a.attnum > 0 AND a.attacl IS NOT NULL), '') AS "column_access"
, COALESCE((SELECT pg_catalog.string_agg(p.polname, ', ' ORDER BY p.polname) FROM pg_catalog.pg_policy p WHERE p.polrelid = c.oid), '') AS "policies"
, pg_catalog.pg_table_is_visible(c.oid) AS "visible"
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
AND ($1 OR (n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'))
AND ($2 = '' OR n.nspname LIKE $3)
AND ($4 = '' OR c.relname LIKE $5)
ORDER BY 1, 2

-- MySQL 9.5, parameters [false shop shop orders orders]
SELECT p.table_schema AS "schema"
, p.table_name AS "name"
, 'table' AS "type"
, CONCAT(p.grantee, '=', p.privilege_type) AS "access"
, NULL AS "column_access"
, NULL AS "policies"
FROM information_schema.TABLE_PRIVILEGES p
WHERE (? OR p.table_schema NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys'))
AND (? = '' OR p.table_schema LIKE ?)
AND (? = '' OR p.table_name LIKE ?)
ORDER BY 1, 2

-- SQL Server 2025, parameters [false shop shop orders orders]
SELECT s.name AS "schema"
, o.name AS "name"
, LOWER(o.type_desc) AS "type"
, CAST(g.name AS nvarchar(256)) COLLATE DATABASE_DEFAULT + '=' + CAST(dp.permission_name AS nvarchar(256)) COLLATE DATABASE_DEFAULT + ' (' + CAST(dp.state_desc AS nvarchar(64)) COLLATE DATABASE_DEFAULT + ')' AS "access"
, CASE WHEN dp.minor_id > 0 THEN c.name ELSE NULL END AS "column_access"
, NULL AS "policies"
FROM sys.database_permissions dp
JOIN sys.objects o ON o.object_id = dp.major_id
JOIN sys.schemas s ON s.schema_id = o.schema_id
JOIN sys.database_principals g ON g.principal_id = dp.grantee_principal_id
LEFT JOIN sys.columns c ON c.object_id = dp.major_id AND c.column_id = dp.minor_id
WHERE dp.class = 1
AND (@p1 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p2 = '' OR s.name LIKE @p3)
AND (@p4 = '' OR o.name LIKE @p5)
ORDER BY 1, 2
```
<!-- /output -->

## What differs

PostgreSQL stores access control lists in the `relacl` column of `pg_class`, and the query turns them into text and adds the row level security policies. MySQL reads `information_schema.TABLE_PRIVILEGES`, which lists the grants on tables only. SQL Server reads `sys.database_permissions` and joins it to the objects, the principals and the columns.

## Run it

Pass the statement and the arguments to `QueryContext` of your own connection. Or give dbmeta a connection and read each row as a Go value, as in [the quick start](/start/quick-start/).
