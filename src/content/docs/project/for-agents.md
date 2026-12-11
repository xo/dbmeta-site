---
title: dbmeta for coding agents
description: How a coding agent can read this site and use dbmeta. llms.txt, a Markdown twin of every page, a JSON catalog, and tested programs that never drift.
sidebar:
  order: 1
---

This site is made to be read by programs as well as by people.

| Address | What it holds |
| --- | --- |
| [/llms.txt](/llms.txt) | every page, with a link to its Markdown |
| [/llms-full.txt](/llms-full.txt) | every page as Markdown, in one file |
| the address of a page with `.md`, such as [/start/quick-start.md](/start/quick-start.md) | the Markdown of that page |
| [/api/catalog.json](/api/catalog.json) | every kind of object, its Go value, fields and parameters, and the databases that answer it |
| [/sitemap-index.xml](/sitemap-index.xml) | the sitemap for search engines |

Each page links to its Markdown in its head with `<link rel="alternate" type="text/markdown">`.

## The programs are tested

The code on every page of this site is a program in the [examples](https://github.com/xo/dbmeta-site/tree/main/examples) folder of the repository. A test runs each program and compares its output with the output on the page. The programs use the release of dbmeta that [go.mod](https://github.com/xo/dbmeta-site/blob/main/go.mod) pins. If you copy a program, it compiles.

## Rules that help

- Import `github.com/xo/dbmeta` and a model, or `github.com/xo/dbmeta/all`. dbmeta imports no database driver. Open the connection yourself.
- Choose the dialect yourself. dbmeta never detects it. If you have a URL, read `dburl.URL.Dialect`.
- Call `dbmeta.Open` for the version, or `dbmeta.New` when you know it.
- Use `Each` and read the error of every row. Never start a second query inside the loop of a first.
- A field of type `sql.Null[T]` can be absent. Test `.Valid`. Do not treat an absent value as an empty string.
- Call `Support(m)` before a query that not every database answers. `dbmeta.ErrNotSupported` means that the database has no such object.
- dbmeta only reads. It never changes a database.

## The source of the library

The code is at [github.com/xo/dbmeta](https://github.com/xo/dbmeta). Its `AGENTS.md` holds the rules for an agent that changes the library, and `docs/decisions/` holds the reason for every choice. The Go reference is at [pkg.go.dev](https://pkg.go.dev/github.com/xo/dbmeta).
