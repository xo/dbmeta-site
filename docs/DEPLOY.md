# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain files,
and any static host serves it. Another session sets up the hosting at
`dbmeta.xoxo.sh`, so this document says what the build needs and what the host
must do. It does not say how the host works.

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

`pnpm run build` runs `scripts/prepare.mjs`, which runs `go run ./cmd/catalog`
to write `public/api/catalog.json`, then `astro build`. So the build needs Go
1.27.1 or later and network access to fetch the module of dbmeta, unless the
module cache is full.

| Variable   | What it sets                                                                | Default                  |
| ---------- | --------------------------------------------------------------------------- | ------------------------ |
| `SITE_URL` | the address of the site, for the sitemap, the canonical links and the twins | `https://dbmeta.xoxo.sh` |

## What the host must do

1. Serve `dist/` at `https://dbmeta.xoxo.sh`, over HTTPS, with compression.
2. Serve a path with no file extension as the `index.html` of its folder.
3. Serve `*.md` as `text/markdown; charset=utf-8`, and `llms.txt` and
   `llms-full.txt` as `text/plain; charset=utf-8`.
4. Never send `X-Robots-Tag: noindex` for this host, and never put a bot
   challenge in front of `robots.txt`, `sitemap-index.xml`, a page or a twin.
5. Send `Cache-Control: public, max-age=300` for HTML and the twins, and a long
   `max-age` with `immutable` for `/_astro/`.
6. Optional: add `Link: </llms.txt>; rel="alternate"; type="text/plain"` to the
   HTML responses. The head of each page already holds the link to its twin.

[DISCOVERY.md](DISCOVERY.md) lists the steps after the first publish.

## CI

`.github/workflows/site.yml` runs `scripts/precommit.sh` for every push and
pull request. It does not publish. Publishing is the host's work, and it can
take the `dist` folder of the workflow artifact.
