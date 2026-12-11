---
title: Detect the server version of a database in Go
description: Read the version of PostgreSQL, MySQL, SQLite, SQL Server and more with one call, compare it, or set it yourself. dbmeta Dialect.Version returns a VersionSet.
sidebar:
  order: 8
---

`Dialect.Version` runs the version statement of the database and parses the answer. The statement and the parser are different for each product, and dbmeta knows both.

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

The result is a `dbmeta.VersionSet`. It holds a main version and, for a database that has two products, a version for each product key. `Main()` returns the main version. `AtLeast` compares it with `dbmeta.V(3, 35)`.

If you want the statement without running it, `Dialect.VersionQuery()` returns it, and `Dialect.ParseVersion` parses the row that you ran yourself. See [versions](/concepts/versions/).
