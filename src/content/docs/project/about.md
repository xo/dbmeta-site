---
title: About dbmeta
description: What dbmeta is for, the rules it follows, how it is tested against real servers, and where to read its decisions. A Go library by the authors of usql and xo.
sidebar:
  order: 3
---

dbmeta is a Go module at [github.com/xo/dbmeta](https://github.com/xo/dbmeta), under the MIT license. It holds database metadata queries and models in one place. [usql](https://github.com/xo/usql) and [dbtpl](https://github.com/xo/dbtpl) are built to use it.

## The rules it keeps

- It reads. It does not write to a database and it does not show results.
- It has no dependencies. The root module needs the standard library only.
- It follows PostgreSQL. `psql` defines the shape of an answer.
- It supplies the data, and the consumer decides what to show. A tool that prints and a tool that generates code read the same rows.
- A query is never finished until it has run against a real server.

## How it is tested

Every model ships its queries and a fixture. The fixture creates one of every object that the queries read. CI starts real servers for the Tested tier on every push, and for the Nightly tier once a night. Each query is also asked as an administrator and as lesser users, because a catalog can refuse a user who has no right to read it. The [databases reference](/reference/databases/) explains the tiers.

## Read more

- The [README](https://github.com/xo/dbmeta#readme) of the library.
- The [decisions](https://github.com/xo/dbmeta/tree/main/docs/decisions), one file for each, with the reasons and the options that were rejected.
- [COVERAGE.md](https://github.com/xo/dbmeta/blob/main/docs/COVERAGE.md), which says what each database can answer.
- The [Go reference](https://pkg.go.dev/github.com/xo/dbmeta).

## This site

The site is a static site that Astro and Starlight build. Its [repository](https://github.com/xo/dbmeta-site) holds the pages and the tested programs. The project has no logo yet, and the mark on this site stands in for one.
