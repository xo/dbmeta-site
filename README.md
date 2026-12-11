# dbmeta-site

The site of [dbmeta](https://github.com/xo/dbmeta), at
[dbmeta.xoxo.sh](https://dbmeta.xoxo.sh). dbmeta is a Go library that reads
database metadata for 49 databases with one API. The site teaches it with
programs that a test runs, so every output on it is real.

The site is static. Astro and Starlight build it, and its pages are Markdown
files in `src/content/docs/`.

## Run it

You need Node.js 22.23.4 or later, pnpm 12.26.0 and Go 1.27.1 or later.

```sh
pnpm install
pnpm run dev
```

Run an example with `go run ./examples/quickstart`.

## For agents

The site gives every page as Markdown for coding agents: `/llms.txt`,
`/llms-full.txt`, the address of a page with `.md`, and `/api/catalog.json`.
An agent that works on this repository reads [AGENTS.md](AGENTS.md) first.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE).
