---
title: Handle a kind that a database does not have
description: Not every database has every object. dbmeta tells an empty result from a missing object with Support and ErrNotSupported, with Go examples.
sidebar:
  order: 6
---

SQLite has no sequences. MySQL has no row policies. A question about an object that a database does not have is not an empty result, and dbmeta does not answer it with one.

An empty result means that the database has this kind of object, and holds none. `dbmeta.ErrNotSupported` means that the database has no such kind of object. A program must tell the two apart, so dbmeta keeps them apart.

## Ask before you ask

`Support(m)` says what to expect. It needs no connection.

<!-- include examples/support/main.go#main -->
```go
// Ask whether a database answers a question before you ask it. No
// connection is needed, because the answer comes from the model.
for _, d := range []dbmeta.Dialect{dbmeta.PostgreSQL, dbmeta.MySQL, dbmeta.SQLite3} {
	var versions dbmeta.VersionSet
	versions.Set("", dbmeta.ParseVersion("99"))
	m, err := dbmeta.New(d, versions)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-10s sequences: %-14s policies: %s\n",
		d, dbmeta.Sequences.Support(m), dbmeta.Policies.Support(m))

	// Building the statement for a kind that the database has no object
	// for returns ErrNotSupported. An empty result would mean something
	// else: that the server holds none.
	_, _, err = dbmeta.Policies.Build(m, dbmeta.Args{}.Map())
	fmt.Println("           ErrNotSupported:", errors.Is(err, dbmeta.ErrNotSupported))
}
```
<!-- /include -->

<!-- output examples/support -->
```text
postgres   sequences: supported      policies: supported
           ErrNotSupported: false
mysql      sequences: not supported  policies: not supported
           ErrNotSupported: true
sqlite3    sequences: not supported  policies: not supported
           ErrNotSupported: true
```
<!-- /output -->

`Support` returns one of four values:

| Value | Meaning |
| --- | --- |
| `Supported` | the query can be asked |
| `NotSupported` | the model is present, and the database has no such object |
| `TooOld` | the database has the object, and this release does not |
| `NotBuilt` | no model for the dialect is in your binary |

Compare these with `==`. Never compare them as numbers.

## Handle the error

A query that you run, or build, for a kind that the database does not have returns an error that matches `dbmeta.ErrNotSupported` with `errors.Is`. A release that is too old returns `dbmeta.ErrVersionTooOld`.

```go
for p, err := range dbmeta.Policies.Each(ctx, m, db, dbmeta.Args{}) {
	if errors.Is(err, dbmeta.ErrNotSupported) {
		break // this database has no policies
	}
	if err != nil {
		return err
	}
	// use p
}
```

## What each database answers

[The databases reference](/reference/databases/) says how many kinds each database answers. [The kinds reference](/reference/object-kinds/) says how many databases answer each kind.
