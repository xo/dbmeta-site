---
title: "List views and their SQL: PostgreSQL, MySQL, SQL Server"
description: "The SQL that lists views and the text of their definitions in PostgreSQL, MySQL and SQL Server, with the Go call that builds each statement."
sidebar:
  order: 12
---

A view is a saved query. `dbmeta.Views` lists the views of a database and the SQL text of each one, and it builds the statement for the database that you name.

<!-- include examples/sql-views/main.go#main -->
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
	query, params, err := dbmeta.Views.Build(m, args)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("-- %s, parameters %v\n%s\n\n", p.name, params, query)
}
```
<!-- /include -->

The first value of the arguments is whether to include system schemas. The next values are the schema and the name patterns, each given twice because the statement tests for an empty pattern and then matches it.

<!-- output examples/sql-views -->
```text
-- PostgreSQL 19, parameters [false shop shop orders orders]
SELECT current_database() AS "catalog"
, n.nspname AS "schema"
, c.relname AS "name"
, pg_catalog.pg_get_viewdef(c.oid, true) AS "definition"
, CASE WHEN 'check_option=cascaded' = ANY(c.reloptions) THEN 'cascaded' WHEN 'check_option=local' = ANY(c.reloptions) THEN 'local' ELSE 'none' END AS "check_option"
, pg_catalog.pg_relation_is_updatable(c.oid, false) & 8 = 8 AS "updatable"
, pg_catalog.pg_relation_is_updatable(c.oid, false) & 2 = 2 AS "insertable"
, pg_catalog.obj_description(c.oid, 'pg_class') AS "comment"
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind IN ('v', 'm')
AND ($1 OR (n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'))
AND ($2 = '' OR n.nspname LIKE $3)
AND ($4 = '' OR c.relname LIKE $5)
ORDER BY 2, 3

-- MySQL 9.5, parameters [false shop shop orders orders]
SELECT v.table_catalog AS "catalog"
, v.table_schema AS "schema"
, v.table_name AS "name"
, v.view_definition AS "definition"
, LOWER(v.check_option) AS "check_option"
, v.is_updatable = 'YES' AS "updatable"
, NULL AS "insertable"
, NULL AS "comment"
FROM information_schema.VIEWS v
LEFT JOIN information_schema.TABLES t ON t.table_schema = v.table_schema AND t.table_name = v.table_name
WHERE (? OR v.table_schema NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys'))
AND (? = '' OR v.table_schema LIKE ?)
AND (? = '' OR v.table_name LIKE ?)
ORDER BY 2, 3

-- SQL Server 2025, parameters [false shop shop orders orders]
SELECT DB_NAME() AS "catalog"
, s.name AS "schema"
, v.name AS "name"
, COALESCE(m.definition, '') AS "definition"
, CASE WHEN v.with_check_option = 1 THEN 'cascaded' ELSE 'none' END AS "check_option"
, NULL AS "updatable"
, NULL AS "insertable"
, (SELECT CAST(p.value AS nvarchar(max)) FROM sys.extended_properties p WHERE p.class = 1 AND p.major_id = v.object_id AND p.minor_id = 0 AND p.name = 'MS_Description') AS "comment"
FROM sys.views v
JOIN sys.schemas s ON s.schema_id = v.schema_id
LEFT JOIN sys.sql_modules m ON m.object_id = v.object_id
WHERE (@p1 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p2 = '' OR s.name LIKE @p3)
AND (@p4 = '' OR v.name LIKE @p5)
ORDER BY 2, 3
```
<!-- /output -->

## What differs

PostgreSQL reads `pg_class` and calls `pg_get_viewdef` for the text. MySQL reads `information_schema.VIEWS` and joins `TABLES` for the comment. SQL Server reads `sys.views` and joins `sys.sql_modules` for the text of the definition.

## Run it

Pass the statement and the arguments to `QueryContext` of your own connection. Or give dbmeta a connection and read each row as a Go value, as in [the quick start](/start/quick-start/).
