---
title: "Read PostgreSQL metadata in Go with dbmeta"
description: "What dbmeta reads from a PostgreSQL catalog, which permission a role needs, how releases 9.6 to 19 differ, and which tier each release is in."
sidebar:
  order: 1
---

PostgreSQL is the model that all the others follow. dbmeta answers 69 of its 80 [kinds of object](/reference/object-kinds/) on PostgreSQL, more than on any other database, because `psql` has a describe command for almost every one. The dialect is `dbmeta.PostgreSQL`.

## Which permission a role needs

No special permission. Every role can read the catalog tables that dbmeta reads, such as `pg_class`, `pg_attribute` and `pg_constraint`. A role sees the objects that exist, and not only the ones it owns. Two exceptions exist, and in both cases dbmeta refuses the query rather than return a partial answer:

- `SubscriptionConnections` needs a superuser, because the connection string of a subscription can hold a password.
- On release 13, `Subscriptions` fails for an ordinary role, because the column `subsynccommit` is restricted there. From release 14 it works.

Asked as a schema owner and as a plain grantee on release 18, only the `settings` and `tablespaces` queries answer differently from the administrator. A privilege does not change the rows of the other queries.

## How the releases differ

dbmeta supports releases 9.6 to 19. A query that must differ between releases is one statement with version fragments, so you call the same function on every release. [See the SQL](/guides/see-the-sql/) of the `Columns` query on 9.6 and on 19 for an example.

- A kind that the release does not have is refused with `ErrVersionTooOld`. Release 9.6 refuses publications, subscriptions, extended statistics and partitioned tables, which arrived in release 10.
- A field that the release cannot fill arrives as NULL. For example `Column.Compression` is NULL below release 14.
- `NotNulls` reads the NOT NULL constraints that release 18 added.

## Tiers

Tested, which means CI runs them on every change: 9.6, 12, 15 and 19. Nightly, which means CI runs them once a night: 10, 11, 13, 14, 16, 17 and 18. This is the tier list of dbmeta v0.54.1.

Both of the common Go drivers, `jackc/pgx/v5` and `lib/pq`, are tested.

## Next

- Run [the quick start](/start/quick-start/) against your own connection.
- Read [the object kinds](/reference/object-kinds/) to see what each kind returns.
- See [the databases reference](/reference/databases/) for the tiers of every product.

