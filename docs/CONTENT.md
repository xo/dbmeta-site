# Content

Every page of the site is a Markdown file in `src/content/docs/`. The folder
of a page is its group in the sidebar, and its file name is its address:
`src/content/docs/guides/see-the-sql.md` is
`https://dbmeta.xoxo.sh/guides/see-the-sql/`.

## The groups

| Folder                      | Group of the sidebar | What goes there                                   |
| --------------------------- | -------------------- | ------------------------------------------------- |
| `src/content/docs/index.md` | the home page        | what dbmeta is, and a first example               |
| `start/`                    | Get started          | install and the first program                     |
| `concepts/`                 | Concepts             | the ideas of the API, one page for each idea      |
| `guides/`                   | Guides               | one task for each page, named as a reader asks it |
| `reference/`                | Reference            | lists that a program makes                        |
| `project/`                  | Project              | agents, questions and the project                 |

To add a group, add three things in one change: the folder, a group in the
`sidebar` of `astro.config.mjs`, and the group in `groups` of
`src/lib/twins.ts`, which orders `llms.txt`.

## The frontmatter

```md
---
title: Get the columns of a table in Go
description: Read the column names, types and defaults of a table in Go with dbmeta.
sidebar:
  order: 2
---
```

`title` is required, and it is 60 characters or fewer, because the site name
follows it in the title of the browser. `description` is 50 to 200 characters.
Search engines, link previews and `llms.txt` show it. Each page has its own
title and its own description.

## Name a guide as a reader asks it

A guide answers one question in the words that a developer types in a search
box: "list tables in Go", "find foreign keys with no index". Open the guide
with the answer. Put the code next, then the output, then the explanation.
Show the SQL where it helps, because a reader often searches for the SQL.

## Show code and output

Never type a Go program in a page. Write it in `examples/<name>/main.go`, and
mark the part that a page shows between `// region:main` and `// endregion`.
Then mark the place in the page:

```md
<!-- include examples/columns/main.go#main -->
<!-- /include -->

<!-- output examples/columns -->
<!-- /output -->
```

`go test ./examples -update` writes `expected.txt` from what the program
prints. `go run ./cmd/sync` fills the two places. Without `#main`, `include`
shows the whole file. A file that ends in `.sql` is shown as SQL.

`<!-- generate databases -->` and `<!-- generate kinds -->` write a table from
the catalog. They need no argument file.

## Facts

Check each fact against dbmeta. The README of dbmeta is the source for tiers
and for the status of a database. Quote a count only when a test can check it.
Never write that a version is supported without its tier.
