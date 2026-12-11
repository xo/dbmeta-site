# D6. The catalog is made from dbmeta itself

Status: Proposed.

`/api/catalog.json` and the tables of the reference come from `cmd/catalog`,
which imports dbmeta at the release of `go.mod` and asks it. A hand written
list would drift. The product table in the command is the one that the
coverage test of dbmeta uses, so the counts are the counts of the README. The
catalog is not committed. The build makes it.
