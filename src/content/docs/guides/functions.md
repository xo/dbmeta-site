---
title: "List functions in SQL: PostgreSQL, MySQL, SQL Server"
description: "The SQL that lists stored functions and procedures in PostgreSQL, MySQL and SQL Server, with their argument types, and the Go call that builds each statement."
sidebar:
  order: 13
---

Each database stores its functions and procedures in a different catalog. `dbmeta.Functions` is one query kind. The name pattern in this example is `order_%`, which matches every function that starts with `order_`.

<!-- include examples/sql-functions/main.go#main -->
```go
// The same call gives the statement of each database.
args := dbmeta.Args{Schema: "shop", Name: "order_%"}.Map()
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
	query, params, err := dbmeta.Functions.Build(m, args)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("-- %s, parameters %v\n%s\n\n", p.name, params, query)
}
```
<!-- /include -->

The first value of the arguments is whether to include system schemas. The next values are the schema and the name patterns, each given twice because the statement tests for an empty pattern and then matches it.

<!-- output examples/sql-functions -->
```text
-- PostgreSQL 19, parameters [false shop shop order_% order_%  ]
SELECT current_database() AS "catalog"
, n.nspname AS "schema"
, p.proname AS "name"
, p.oid::text AS "id"
, CASE p.prokind WHEN 'a' THEN 'agg' WHEN 'w' THEN 'window' WHEN 'p' THEN 'proc' WHEN 'f' THEN CASE WHEN p.prorettype = 'pg_catalog.trigger'::pg_catalog.regtype THEN 'trigger' ELSE 'func' END ELSE p.prokind::text END AS "kind"
, pg_catalog.pg_get_function_result(p.oid) AS "result_type"
, pg_catalog.pg_get_function_arguments(p.oid) AS "arg_types"
, CASE p.provolatile WHEN 'i' THEN 'immutable' WHEN 's' THEN 'stable' WHEN 'v' THEN 'volatile' ELSE '' END AS "volatility"
, CASE p.proparallel WHEN 'r' THEN 'restricted' WHEN 's' THEN 'safe' WHEN 'u' THEN 'unsafe' ELSE '' END AS "parallel"
, pg_catalog.pg_get_userbyid(p.proowner) AS "owner"
, CASE WHEN p.prosecdef THEN 'definer' ELSE 'invoker' END AS "security"
, pg_catalog.array_to_string(p.proacl, E'\n') AS "access"
, l.lanname AS "language"
, CASE WHEN l.lanname IN ('internal', 'c') THEN p.prosrc END AS "source"
, pg_catalog.obj_description(p.oid, 'pg_proc') AS "comment"
, CASE WHEN p.prokind <> 'a' THEN pg_catalog.pg_get_functiondef(p.oid) WHEN ag.aggkind IS NOT NULL THEN 'CREATE AGGREGATE ' || pg_catalog.quote_ident(n.nspname) || '.' || pg_catalog.quote_ident(p.proname) || '(' || pg_catalog.pg_get_function_arguments(p.oid) || ') (SFUNC = ' || ag.aggtransfn::pg_catalog.regproc::pg_catalog.text || ', STYPE = ' || pg_catalog.format_type(ag.aggtranstype, NULL) || CASE WHEN ag.aggtransspace <> 0 THEN ', SSPACE = ' || ag.aggtransspace ELSE '' END || CASE WHEN ag.aggfinalfn <> 0 THEN ', FINALFUNC = ' || ag.aggfinalfn::pg_catalog.regproc::pg_catalog.text ELSE '' END || CASE WHEN ag.aggfinalextra THEN ', FINALFUNC_EXTRA' ELSE '' END || CASE WHEN ag.aggfinalfn <> 0 AND ag.aggfinalmodify <> 'r' THEN ', FINALFUNC_MODIFY = ' || CASE ag.aggfinalmodify WHEN 's' THEN 'SHAREABLE' ELSE 'READ_WRITE' END ELSE '' END || CASE WHEN ag.aggcombinefn <> 0 THEN ', COMBINEFUNC = ' || ag.aggcombinefn::pg_catalog.regproc::pg_catalog.text ELSE '' END || CASE WHEN ag.aggserialfn <> 0 THEN ', SERIALFUNC = ' || ag.aggserialfn::pg_catalog.regproc::pg_catalog.text ELSE '' END || CASE WHEN ag.aggdeserialfn <> 0 THEN ', DESERIALFUNC = ' || ag.aggdeserialfn::pg_catalog.regproc::pg_catalog.text ELSE '' END || CASE WHEN ag.agginitval IS NOT NULL THEN ', INITCOND = ' || pg_catalog.quote_literal(ag.agginitval) ELSE '' END || CASE WHEN ag.aggmtransfn <> 0 THEN ', MSFUNC = ' || ag.aggmtransfn::pg_catalog.regproc::pg_catalog.text || ', MINVFUNC = ' || ag.aggminvtransfn::pg_catalog.regproc::pg_catalog.text || ', MSTYPE = ' || pg_catalog.format_type(ag.aggmtranstype, NULL) ELSE '' END || CASE WHEN ag.aggmtransfn <> 0 AND ag.aggmtransspace <> 0 THEN ', MSSPACE = ' || ag.aggmtransspace ELSE '' END || CASE WHEN ag.aggmfinalfn <> 0 THEN ', MFINALFUNC = ' || ag.aggmfinalfn::pg_catalog.regproc::pg_catalog.text ELSE '' END || CASE WHEN ag.aggmfinalextra THEN ', MFINALFUNC_EXTRA' ELSE '' END || CASE WHEN ag.aggmfinalfn <> 0 AND ag.aggmfinalmodify <> 'r' THEN ', MFINALFUNC_MODIFY = ' || CASE ag.aggmfinalmodify WHEN 's' THEN 'SHAREABLE' ELSE 'READ_WRITE' END ELSE '' END || CASE WHEN ag.aggminitval IS NOT NULL THEN ', MINITCOND = ' || pg_catalog.quote_literal(ag.aggminitval) ELSE '' END || CASE WHEN ag.aggsortop <> 0 THEN ', SORTOP = OPERATOR(' || ag.aggsortop::pg_catalog.regoperator::pg_catalog.text || ')' ELSE '' END || CASE WHEN ag.aggkind = 'h' THEN ', HYPOTHETICAL' ELSE '' END || CASE p.proparallel WHEN 's' THEN ', PARALLEL = SAFE' WHEN 'r' THEN ', PARALLEL = RESTRICTED' ELSE '' END || ')' END AS "definition"
, p.proleakproof AS "leakproof"
, p.prosrc AS "prosrc"
, pg_catalog.pg_function_is_visible(p.oid) AS "visible"
, (SELECT e.extname FROM pg_catalog.pg_depend d JOIN pg_catalog.pg_extension e ON e.oid = d.refobjid WHERE d.classid = 'pg_catalog.pg_proc'::pg_catalog.regclass AND d.objid = p.oid AND d.deptype = 'e' LIMIT 1) AS "extension"
FROM pg_catalog.pg_proc p
LEFT JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
LEFT JOIN pg_catalog.pg_language l ON l.oid = p.prolang
LEFT JOIN pg_catalog.pg_aggregate ag ON ag.aggfnoid = p.oid
WHERE ($1 OR (n.nspname <> 'pg_catalog' AND n.nspname <> 'information_schema'))
AND ($2 = '' OR n.nspname LIKE $3)
AND ($4 = '' OR p.proname LIKE $5)
AND ($6 = '' OR NOT EXISTS (SELECT 1 FROM pg_catalog.unnest(pg_catalog.string_to_array($7, pg_catalog.chr(30))) WITH ORDINALITY AS a(item, i) LEFT JOIN pg_catalog.pg_type ty ON ty.oid = p.proargtypes[(a.i - 1)::int] LEFT JOIN pg_catalog.pg_namespace tn ON tn.oid = ty.typnamespace WHERE NOT CASE WHEN a.item = '-' THEN ty.oid IS NULL ELSE ty.oid IS NOT NULL AND (ty.typname LIKE pg_catalog.split_part(a.item, pg_catalog.chr(31), 2) OR pg_catalog.format_type(ty.oid, NULL) LIKE pg_catalog.split_part(a.item, pg_catalog.chr(31), 3)) AND CASE WHEN pg_catalog.split_part(a.item, pg_catalog.chr(31), 1) = '' THEN pg_catalog.pg_type_is_visible(ty.oid) ELSE tn.nspname LIKE pg_catalog.split_part(a.item, pg_catalog.chr(31), 1) END END))
ORDER BY 2, 3, 7

-- MySQL 9.5, parameters [false shop shop order_% order_%]
SELECT r.routine_catalog AS "catalog"
, r.routine_schema AS "schema"
, r.routine_name AS "name"
, r.specific_name AS "id"
, CASE r.routine_type WHEN 'PROCEDURE' THEN 'proc' ELSE 'func' END AS "kind"
, r.dtd_identifier AS "result_type"
, NULL AS "arg_types"
, LOWER(r.is_deterministic) AS "volatility"
, '' AS "parallel"
, r.definer AS "owner"
, LOWER(r.security_type) AS "security"
, NULL AS "access"
, LOWER(r.routine_body) AS "language"
, r.routine_definition AS "source"
, NULLIF(r.routine_comment, '') AS "comment"
, NULL AS "definition"
, r.routine_definition AS "prosrc"
, r.sql_data_access AS "data_access"
, r.sql_mode AS "sql_mode"
FROM information_schema.ROUTINES r
WHERE (? OR r.routine_schema NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys'))
AND (? = '' OR r.routine_schema LIKE ?)
AND (? = '' OR r.routine_name LIKE ?)
ORDER BY 2, 3

-- SQL Server 2025, parameters [false shop shop order_% order_%]
SELECT DB_NAME() AS "catalog"
, s.name AS "schema"
, o.name AS "name"
, CAST(o.object_id AS varchar(20)) AS "id"
, CASE o.type WHEN 'AF' THEN 'agg' WHEN 'P' THEN 'proc' WHEN 'PC' THEN 'proc' WHEN 'IF' THEN 'func' WHEN 'TF' THEN 'func' WHEN 'FT' THEN 'func' ELSE 'func' END AS "kind"
, COALESCE((SELECT ty.name FROM sys.parameters pr JOIN sys.types ty ON ty.user_type_id = pr.user_type_id WHERE pr.object_id = o.object_id AND pr.parameter_id = 0), '') AS "result_type"
, COALESCE(STUFF((SELECT ', ' + ty.name FROM sys.parameters pr JOIN sys.types ty ON ty.user_type_id = pr.user_type_id WHERE pr.object_id = o.object_id AND pr.parameter_id > 0 ORDER BY pr.parameter_id FOR XML PATH('')), 1, 2, ''), '') AS "arg_types"
, '' AS "volatility"
, '' AS "parallel"
, p.name AS "owner"
, CASE WHEN m.execute_as_principal_id IS NULL THEN 'invoker' ELSE 'definer' END AS "security"
, NULL AS "access"
, CASE WHEN o.type IN ('FS', 'FT', 'PC') THEN 'clr' ELSE 'sql' END AS "language"
, NULL AS "source"
, (SELECT CAST(p.value AS nvarchar(max)) FROM sys.extended_properties p WHERE p.class = 1 AND p.major_id = o.object_id AND p.minor_id = 0 AND p.name = 'MS_Description') AS "comment"
, m.definition AS "definition"
FROM sys.objects o
JOIN sys.schemas s ON s.schema_id = o.schema_id
LEFT JOIN sys.sql_modules m ON m.object_id = o.object_id
LEFT JOIN sys.database_principals p ON p.principal_id = s.principal_id
WHERE o.type IN ('FN', 'IF', 'TF', 'FS', 'FT', 'AF', 'P', 'PC')
AND (@p1 = 1 OR s.name NOT IN ('sys', 'INFORMATION_SCHEMA', 'guest', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter'))
AND (@p2 = '' OR s.name LIKE @p3)
AND (@p4 = '' OR o.name LIKE @p5)
ORDER BY 2, 3
```
<!-- /output -->

## What differs

PostgreSQL reads `pg_proc`, and it can filter by argument types because PostgreSQL allows two functions of one name. MySQL reads `information_schema.ROUTINES`, which holds functions and procedures. SQL Server reads `sys.objects` for the routines, with `sys.parameters` for the arguments and `sys.sql_modules` for the source.

## Run it

Pass the statement and the arguments to `QueryContext` of your own connection. Or give dbmeta a connection and read each row as a Go value, as in [the quick start](/start/quick-start/).
