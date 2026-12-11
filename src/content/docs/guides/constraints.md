---
title: "List constraints in SQL: PostgreSQL, MySQL, SQL Server"
description: "The SQL that lists primary key, foreign key, unique and check constraints in PostgreSQL, MySQL and SQL Server, and the one Go call that gives each statement."
sidebar:
  order: 9
---

The catalog tables that hold constraints differ in every database. dbmeta has one query kind, `dbmeta.Constraints`, and builds the statement for the database that you name. This page shows the statement for three of them.

<!-- include examples/sql-constraints/main.go#main -->
```go
// The same call gives the statement of each database.
args := dbmeta.Args{Schema: "shop", Parent: "orders"}.Map()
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
	query, params, err := dbmeta.Constraints.Build(m, args)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("-- %s, parameters %v\n%s\n\n", p.name, params, query)
}
```
<!-- /include -->

The first value of the arguments is whether to include system schemas. The next values are the schema and the name patterns, each given twice because the statement tests for an empty pattern and then matches it.

<!-- output examples/sql-constraints -->
```text
-- PostgreSQL 19, parameters [false shop shop orders orders  ]
SELECT n.nspname AS "schema"
, t.relname AS "table"
, r.conname AS "name"
, CASE r.contype WHEN 'c' THEN 'check' WHEN 'f' THEN 'foreign key' WHEN 'p' THEN 'primary key' WHEN 'u' THEN 'unique' WHEN 't' THEN 'trigger' WHEN 'x' THEN 'exclusion' ELSE r.contype::text END AS "type"
, pg_catalog.pg_get_constraintdef(r.oid, true) AS "definition"
, r.condeferrable AS "deferrable"
, r.condeferred AS "deferred"
, pg_catalog.obj_description(r.oid, 'pg_constraint') AS "comment"
FROM pg_catalog.pg_constraint r
JOIN pg_catalog.pg_class t ON t.oid = r.conrelid
JOIN pg_catalog.pg_namespace n ON n.oid = t.relnamespace
WHERE r.conrelid <> 0
AND r.contype <> 'n'
AND ($1 OR (n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'))
AND ($2 = '' OR n.nspname LIKE $3)
AND ($4 = '' OR t.relname LIKE $5)
AND ($6 = '' OR r.conname LIKE $7)
ORDER BY 1, 2, 3

-- MySQL 9.5, parameters [false shop shop orders orders  ]
SELECT t.table_schema AS "schema"
, t.table_name AS "table"
, t.constraint_name AS "name"
, LOWER(t.constraint_type) AS "type"
, NULL AS "definition"
, FALSE AS "deferrable"
, FALSE AS "deferred"
, NULL AS "comment"
, NULL AS "enforced"
, NULL AS "on_update"
, NULL AS "on_delete"
FROM information_schema.TABLE_CONSTRAINTS t
WHERE (? OR t.table_schema NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys'))
AND (? = '' OR t.table_schema LIKE ?)
AND (? = '' OR t.table_name LIKE ?)
AND (? = '' OR t.constraint_name LIKE ?)
ORDER BY 1, 2, 3

-- SQL Server 2025, parameters [false shop shop orders orders   false shop shop orders orders   false shop shop orders orders   false shop shop orders orders  ]
SELECT s.name AS "schema"
, COALESCE(tt.name, o.name) AS "table"
, k.name AS "name"
, CASE k.type WHEN 'PK' THEN 'primary key' ELSE 'unique' END AS "type"
, NULL AS "definition"
, CAST(0 AS bit) AS "deferrable"
, CAST(0 AS bit) AS "deferred"
, (SELECT CAST(p.value AS nvarchar(max)) FROM sys.extended_properties p WHERE p.class = 1 AND p.major_id = k.object_id AND p.minor_id = 0 AND p.name = 'MS_Description') AS "comment"
, CAST(1 AS bit) AS "enforced"
, NULL AS "on_update"
, NULL AS "on_delete"
FROM sys.key_constraints k
JOIN sys.objects o ON o.object_id = k.parent_object_id
LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
WHERE (@p1 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p2 = '' OR s.name LIKE @p3)
AND (@p4 = '' OR COALESCE(tt.name, o.name) LIKE @p5)
AND (@p6 = '' OR k.name LIKE @p7)
UNION ALL
SELECT s.name, COALESCE(tt.name, o.name), f.name, 'foreign key', NULL, CAST(0 AS bit), CAST(0 AS bit), (SELECT CAST(p.value AS nvarchar(max)) FROM sys.extended_properties p WHERE p.class = 1 AND p.major_id = f.object_id AND p.minor_id = 0 AND p.name = 'MS_Description'), CAST(CASE WHEN f.is_disabled = 1 THEN 0 ELSE 1 END AS bit), REPLACE(f.update_referential_action_desc, '_', ' '), REPLACE(f.delete_referential_action_desc, '_', ' ')
FROM sys.foreign_keys f
JOIN sys.objects o ON o.object_id = f.parent_object_id
LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
WHERE (@p8 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p9 = '' OR s.name LIKE @p10)
AND (@p11 = '' OR COALESCE(tt.name, o.name) LIKE @p12)
AND (@p13 = '' OR f.name LIKE @p14)
UNION ALL
SELECT s.name, COALESCE(tt.name, o.name), c.name, 'check', c.definition, CAST(0 AS bit), CAST(0 AS bit), (SELECT CAST(p.value AS nvarchar(max)) FROM sys.extended_properties p WHERE p.class = 1 AND p.major_id = c.object_id AND p.minor_id = 0 AND p.name = 'MS_Description'), CAST(CASE WHEN c.is_disabled = 1 THEN 0 ELSE 1 END AS bit), NULL, NULL
FROM sys.check_constraints c
JOIN sys.objects o ON o.object_id = c.parent_object_id
LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
WHERE (@p15 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p16 = '' OR s.name LIKE @p17)
AND (@p18 = '' OR COALESCE(tt.name, o.name) LIKE @p19)
AND (@p20 = '' OR c.name LIKE @p21)
UNION ALL
SELECT s.name, COALESCE(tt.name, o.name), d.name, 'default', d.definition, CAST(0 AS bit), CAST(0 AS bit), (SELECT CAST(p.value AS nvarchar(max)) FROM sys.extended_properties p WHERE p.class = 1 AND p.major_id = d.object_id AND p.minor_id = 0 AND p.name = 'MS_Description'), CAST(1 AS bit), NULL, NULL
FROM sys.default_constraints d
JOIN sys.objects o ON o.object_id = d.parent_object_id
LEFT JOIN sys.table_types tt ON tt.type_table_object_id = o.object_id
JOIN sys.schemas s ON s.schema_id = COALESCE(tt.schema_id, o.schema_id)
WHERE (@p22 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p23 = '' OR s.name LIKE @p24)
AND (@p25 = '' OR COALESCE(tt.name, o.name) LIKE @p26)
AND (@p27 = '' OR d.name LIKE @p28)
ORDER BY 1, 2, 4, 3
```
<!-- /output -->

## What differs

PostgreSQL reads `pg_constraint` and prints the definition of each constraint with `pg_get_constraintdef`. MySQL reads `information_schema.TABLE_CONSTRAINTS`, which names the constraint and its type but gives no definition, so the `definition` field is NULL. SQL Server joins four catalog views with `UNION ALL`: keys, foreign keys, check constraints and defaults. Only a check constraint has a definition there. Foreign key actions arrive in the `on_update` and `on_delete` fields where the database has them.

## Run it

Pass the statement and the arguments to `QueryContext` of your own connection. Or give dbmeta a connection and read each row as a Go value, as in [the quick start](/start/quick-start/).
