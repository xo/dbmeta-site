# Backlog

Work that is known and not done. Each item has a `W` number. An identifier is
never reused and never renumbered. When an item is done, delete it and record
anything decided in `docs/decisions/`.

## W7. Links to the site from the other repositories

Search engines trust GitHub, so links from the other repositories are the
strongest step for a new domain. They are in repositories that this one cannot
change. A maintainer sets the website field of `xo/dbmeta`, puts the address in
the package comment of `dbmeta` for pkg.go.dev, and links from the READMEs of
`xo/usql` and `xo/dbtpl`. See steps 1 to 3 in [DISCOVERY.md](DISCOVERY.md).

## W8. Search Console and Bing Webmaster Tools

A person with access to the DNS of `xoxo.sh` verifies the domain in Google
Search Console and in Bing Webmaster Tools, and submits `sitemap-index.xml`.
IndexNow reaches Bing and not Google. See steps 5 and 6 in
[DISCOVERY.md](DISCOVERY.md).

## W9. Pages for the databases that are in progress

The database pages cover the six that dbmeta calls complete. Oracle has the
most queries of the rest, and CockroachDB shares the model of PostgreSQL. Write
a page for each when its status becomes Complete.
