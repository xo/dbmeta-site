---
title: Iterators and connections in dbmeta
description: dbmeta returns Go iterators, iter.Seq2, and never a slice. Stopping early releases the connection. Do not nest one iterator in another on a pool of one.
sidebar:
  order: 4
---

A query returns an `iter.Seq2[T, error]`. You read the result one row at a time with `for ... range`. A result is never loaded into a slice, so a catalog with many thousands of tables does not fill your memory.

## The error is part of the loop

An error can come in the middle of a result. The second value of the loop is that error. Check it on every row.

```go
for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{}) {
	if err != nil {
		return err
	}
	// use t
}
```

## Stop early

An iterator holds a database connection until it ends. A `break`, a `return`, or a canceled context closes the rows and releases the connection. `dbmeta.First` reads one row for you.

<!-- include examples/early-stop/main.go#main -->
```go
// First returns the first row and closes the rows at once.
t, ok, err := dbmeta.First(dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{Name: "book"}))
if err != nil {
	log.Fatal(err)
}
fmt.Println(ok, t.Name, t.Type)

// A break releases the connection too.
for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{}) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(t.Name)
	break
}
```
<!-- /include -->

<!-- output examples/early-stop -->
```text
true book table
author
```
<!-- /output -->

## Do not nest iterators

If you start a second iterator inside the body of the first, you need a second connection. On a pool of one connection, the program waits forever. Read what you need from the first kind, then use it.

The [foreign keys guide](/guides/foreign-keys-without-an-index/) does this. It reads every constraint column into a map, then reads every index column into a second map, and compares the two in memory.
