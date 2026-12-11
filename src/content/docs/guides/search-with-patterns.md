---
title: Search metadata with psql patterns in Go
description: Turn a psql style pattern such as public.film* into the schema and name patterns of a dbmeta query, folded the way each database folds a name.
sidebar:
  order: 7
---

`psql` lets you type `\dt public.film*`. `Dialect.Pattern` does the same split for your own tool. It turns the text into a schema pattern and a name pattern, and it folds each part the way the database folds a name.

<!-- include examples/pattern/main.go#main -->
```go
// A psql pattern such as public.film* becomes a schema pattern and a name
// pattern. The dialect folds each part the way the product folds a name.
for _, d := range []dbmeta.Dialect{dbmeta.PostgreSQL, dbmeta.Oracle, dbmeta.SQLServer} {
	schema, name := d.Pattern("Sales.Order*")
	fmt.Printf("%-10s schema=%q name=%q\n", d, schema, name)
}
```
<!-- /include -->

<!-- output examples/pattern -->
```text
postgres   schema="sales" name="order%"
oracle     schema="SALES" name="ORDER%"
sqlserver  schema="Sales" name="Order%"
```
<!-- /output -->

PostgreSQL folds an unquoted name to lower case. Oracle folds it to upper case. SQL Server keeps the case that you wrote. The result goes straight into `Args`:

```go
schema, name := dbmeta.PostgreSQL.Pattern("public.film*")
args := dbmeta.Args{Schema: schema, Name: name}
for t, err := range dbmeta.Tables.Each(ctx, m, db, args) {
	// ...
}
```

A tool that wants to behave like `psql` for every database can use this and nothing else.
