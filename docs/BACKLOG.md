# Backlog

Work that is known and not done. Each item has a `W` number. An identifier is
never reused and never renumbered. When an item is done, delete it and record
anything decided in `docs/decisions/`.

## W1. Guides that show the SQL of several databases

For each of constraints, privileges, sequences, views and functions, write a
guide that shows the Go call and the SQL that dbmeta runs on PostgreSQL, MySQL
and SQL Server, from `Query.Build`. People search for the SQL, so these pages
are the way in. Source: the advice in [DISCOVERY.md](DISCOVERY.md).

## W2. IndexNow

Generate a key, serve it at the root, and send a request after each publish.
It needs a decision about who holds the key and which job sends the request.

## W3. A recording of a real server

Every output on the site is from SQLite, because it needs no server and runs in
CI. A page that shows the output of PostgreSQL, MariaDB or SQL Server, taken with
`dbrun` of dbmeta, can show the richer answers. The output cannot be checked
in CI, so a page must say which release it was taken from, and how to repeat it.

## W4. A logo

dbmeta has no logo. The mark in `src/assets/logo.svg` and the image in
`public/og.png` stand in for one. Replace both when the maintainers have one,
and run `node scripts/og.mjs`.

## W5. A page for each database

The faq and the databases reference name the databases. Write a page for each
of the six that dbmeta calls complete. Each page says which permission a user
needs to read the catalog, and how the releases differ. Such a page matches the
searches of people who use one database.

## W6. Publish the site

Another session sets up the hosting. When it is ready, set `SITE_URL` if the
address differs, and follow [DISCOVERY.md](DISCOVERY.md).
