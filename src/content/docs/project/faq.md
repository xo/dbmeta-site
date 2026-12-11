---
title: Questions about dbmeta
description: Answers about dbmeta. Does it need cgo, which drivers it uses, how it differs from an ORM or from information_schema, and whether it can change a database.
sidebar:
  order: 2
---

## What is dbmeta?

A Go library that reads database metadata: the schemas, tables, columns, indexes, constraints, functions, roles and privileges of a database. One API answers for 49 databases.

## Does dbmeta change my database?

No. It only reads. It never writes to a database and it never runs a statement that changes one. Two functions build the text of a statement, such as the statement that changes a password, and they return text and run nothing. You decide whether to run it.

## Does dbmeta need cgo?

No. The library is pure Go, with no cgo, and it depends on the standard library and nothing else. You can build it with `CGO_ENABLED=0` and cross compile it.

## Which database driver does it use?

None. You open the connection with any driver and pass it in. This means that dbmeta never limits the version of your driver.

## How is it different from information_schema?

`information_schema` is a standard that many databases have in part. It leaves out what makes each product what it is, such as the storage engine of a table. And SQLite has no `information_schema`. dbmeta reads the native catalog of each product, and it has a shared model for `information_schema` for a database with no native model.

## How is it different from an ORM?

An ORM maps rows to your own types. dbmeta reads the description of the database, not its rows. It does not run migrations and it does not generate code. A code generator can use it.

## Does it work with my database version?

It depends on the release. Each release is in a tier, and only some tiers run in CI. Read [the databases reference](/reference/databases/).

## Who uses it?

[usql](https://github.com/xo/usql), a command line client for many databases, and [dbtpl](https://github.com/xo/dbtpl), a code generator, are built to use it.

## Can I add a database?

Yes. The repository has a document that lists every step in order. A new model must ship its queries, a fixture that makes one of every object, and tests against a real server. Start at [the repository](https://github.com/xo/dbmeta).

## Where do I report a fault?

In the [issues of dbmeta](https://github.com/xo/dbmeta/issues). For a fault on this site, use the [issues of dbmeta-site](https://github.com/xo/dbmeta-site/issues).
