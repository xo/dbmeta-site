# Contributing

## Setup

You need Node.js 22.23.4 or later, pnpm 12.26.0 and Go 1.27.1 or later.

```bash
pnpm install
pnpm run dev
```

The site uses pnpm only. `package.json` names pnpm in `devEngines`, so npm
refuses to install the packages or to run a script. `pnpm-lock.yaml` is the
only lock file, and `pnpm-workspace.yaml` holds the settings of pnpm.

## Change a page

Open the page in `src/content/docs/`. [docs/CONTENT.md](docs/CONTENT.md) says
how a page is written and how to add an example. After you change an example,
run:

```bash
go test ./examples -update
go run ./cmd/sync
```

The first command writes the output of each example. The second command
copies the code and the output into the pages.

## Before you open a pull request

```bash
bash scripts/precommit.sh
```

The last line says whether the change passes.

## Update dbmeta

```bash
go get github.com/xo/dbmeta@latest
go test ./examples -update
go run ./cmd/sync
```

Read the diff. A change in an output is a change that a reader will see. Then
update a count in the prose if the catalog changed. A test tells you which.

## Rules

- One pull request does one thing.
- A durable choice gets a decision in `docs/decisions/`.
- Known work goes in `docs/BACKLOG.md`, with the next `W` number.
- Never commit a password, a token, or the address of a private server.

## Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. The standing rules in
[AGENTS.md](AGENTS.md) say when to load each. `skills-lock.json` names the
source of each skill, and the two copies in `.agents/skills` and
`.claude/skills` must be the same.
