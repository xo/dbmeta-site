# Rules for agents working on dbmeta-site

This repository is the site of dbmeta, at `https://dbmeta.xoxo.sh`. It is a
static site built with Astro and Starlight. Its pages are Markdown files in
this repository. The Go code on its pages is in `examples/`, and a test runs
each program and compares its output with the output on the page. This file
holds the rules that an agent can break without noticing. The reasons are in
the documents listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                    | Document                                             |
| ------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page, or adding an example        | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Making the site easy to find, for people and for agents | [docs/DISCOVERY.md](docs/DISCOVERY.md)               |
| Building and publishing the site                        | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| Planned work, and how to cite it                        | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                          | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills     | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                    | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit what a program writes. The code and the output between a
   `<!-- include -->`, `<!-- output -->` or `<!-- generate -->` comment and its
   closing comment, in a page, come from `cmd/sync`. `examples/*/expected.txt`
   comes from `go test ./examples -update`. `public/api/catalog.json` comes
   from `cmd/catalog` and is not committed. Change the source, then run the
   program again.

2. A page never holds a copy of code that you typed. A Go program on a page is
   a program of `examples/`, shown with `<!-- include -->`, and its output is
   its `expected.txt`, shown with `<!-- output -->` (D3).

3. Every program that the site shows must run with the dbmeta of `go.mod`.
   Check a name of the API with `go doc` before you write it in a page, and
   run a snippet before you show it. Never show output that a program did not
   print.

4. An example uses the sample database of `internal/demo`, which is SQLite in
   memory, so that its output is the same on every computer. It never uses a
   live server or a clock.

5. The pages load nothing from another host: no font, no script, no style, no
   image and no analytics. `scripts/check-dist.mjs` checks the built pages
   (D4).

6. A page is a `.md` file. It has a `title` of 60 characters or fewer and a
   `description` of 50 to 200 characters, and the two are different on every
   page. `scripts/check-seo.mjs` checks them (D5).

7. A count in the prose, such as 49 databases or 80 kinds, must equal the
   catalog. A test checks it. When dbmeta changes, update the count.

8. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under `docs/`.

9. Backlog identifiers are append only. Never reuse a `W` number.

10. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact (`saveExact` in
    `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. Use the words of dbmeta: a "kind" is a kind of object that dbmeta
reads, such as tables, a "dialect" names a database family, and a "model"
holds the queries of one database.

Do not claim that a version is supported without its tier. Do not claim more
than the README of dbmeta claims.

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet`, `go test`, a check that the pages are in sync with
the examples, prettier, `astro check`, the build, and a check of the built
pages, and prints one verdict on its last line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...`, `./internal/...` and `./examples/...`, and never
`./...`.

## Sibling repositories

| Repository   | What it holds                                                  |
| ------------ | -------------------------------------------------------------- |
| `xo/dbmeta`  | the library that the site documents. `go.mod` pins its release |
| `xo/dburl`   | opens a database from a URL and names its dialect              |
| `xo/usql`    | a client built to use dbmeta                                   |
| `xo/dbtpl`   | a code generator built to use dbmeta                           |
| `xoxo/infra` | the hosting. Another session sets it up                        |

Do not change a sibling repository from here. If dbmeta must change for a
page, add an item to `docs/BACKLOG.md` here and tell a maintainer.
