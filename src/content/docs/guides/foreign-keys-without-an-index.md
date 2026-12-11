---
title: Find foreign keys that have no index, in Go
description: A short Go program that finds the foreign keys with no covering index, for any database that dbmeta supports. Full code and real output.
sidebar:
  order: 4
---

A foreign key with no index makes a delete on the parent table scan the child table. This program finds those keys. It uses two kinds of object, `ConstraintColumns` and `IndexColumns`, and compares them in memory.

In the sample schema, `book.author_id` has an index and `review.book_id` has none.

<!-- include examples/missing-fk-index/main.go#main -->
```go
// Read every row of each kind once. A second query inside the loop of a
// first one needs a second connection, and a pool of one deadlocks.
type key struct{ table, name string }
foreign := map[key][]string{}
for c, err := range dbmeta.ConstraintColumns.Each(ctx, m, db, dbmeta.Args{}) {
	if err != nil {
		log.Fatal(err)
	}
	if !c.ForeignTable.Valid {
		continue // not a foreign key
	}
	k := key{c.Table, c.Constraint}
	foreign[k] = append(foreign[k], c.Name)
}
indexed := map[key][]string{} // the columns of each index, in order
for c, err := range dbmeta.IndexColumns.Each(ctx, m, db, dbmeta.Args{}) {
	if err != nil {
		log.Fatal(err)
	}
	k := key{c.Table, c.Index}
	indexed[k] = append(indexed[k], c.Name.V)
}

// A foreign key is covered when an index starts with its columns.
var missing []string
for k, cols := range foreign {
	covered := false
	for ik, icols := range indexed {
		if ik.table == k.table && len(icols) >= len(cols) &&
			strings.Join(icols[:len(cols)], ",") == strings.Join(cols, ",") {
			covered = true
		}
	}
	if !covered {
		missing = append(missing, fmt.Sprintf("%s (%s) has no index", k.table, strings.Join(cols, ", ")))
	}
}
sort.Strings(missing)
for _, line := range missing {
	fmt.Println(line)
}
```
<!-- /include -->

<!-- output examples/missing-fk-index -->
```text
review (book_id) has no index
```
<!-- /output -->

## How it works

1. Read every column of every constraint. Keep the rows that name a foreign table, which are the foreign keys.
2. Read every column of every index, in order.
3. A key is covered when some index of the same table starts with the columns of the key.

The program reads each kind once and does not nest the loops. A second query inside the first loop needs a second connection. See [iterators](/concepts/iterators/).

## Use it on your database

Replace `dbmeta.SQLite3` with the dialect of your database, and set `Args.Schema` to narrow the check to one schema. The same code works for every database that answers both kinds. Ask `Support` first if you are not sure.
