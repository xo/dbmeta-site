# D9. A recording of a real server is committed and dated

Status: Proposed.

The maintainer asked on 2026-12-11 for all of the work in the backlog. W3 asked
for the output of a real server.

CI has no server for PostgreSQL, MariaDB or SQL Server, so it cannot check what
they print. D3 says that the output on a page comes from a program that a test
runs. A recording is the one exception, and it keeps the spirit of D3 in three
ways. The program is in `recordings/`, a module of its own, so that the drivers
stay out of the module of the site. The output is a file in
`recordings/out/`, and `cmd/sync` copies it to the page, so a page and its file
cannot differ. The page names the release, the date and the version of dbmeta,
and says how to make the output again with `dbrun` of dbmeta.

A person must run the program again when dbmeta changes what it prints.
