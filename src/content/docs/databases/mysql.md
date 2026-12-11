---
title: "Read MySQL metadata in Go with dbmeta"
description: "What dbmeta reads from a MySQL catalog, which permission a user needs, what MySQL does not have, and which tier each release is in."
sidebar:
  order: 3
---

dbmeta answers 31 of the 80 [kinds of object](/reference/object-kinds/) on MySQL. The dialect is `dbmeta.MySQL`, and MariaDB shares it. See [the MariaDB page](/databases/mariadb/) for how the model tells the two products apart.

## Which permission a user needs

Most queries read `information_schema`, which shows a user only the objects that the user has a right to. Five queries read tables of the `mysql` database: `foreign_servers`, `functions`, `role_grants`, `roles` and `user_mappings`. A user that holds ALL PRIVILEGES on only its own database is refused on those on release 8.4. Connect as a user that can read the `mysql` database to get them.

## What MySQL does not have

dbmeta returns `ErrNotSupported` for each of these. It never returns an empty result, because an empty result says that you have none.

- Sequences. MySQL has never had them.
- Aggregates. MySQL dropped `mysql.proc` in 8.0 and has no aggregate function of its own.
- Column statistics. `information_schema.COLUMN_STATISTICS` holds one JSON histogram and no width, null fraction or distinct count.

The [sequences guide](/guides/sequences/) shows what the refusal looks like.

## Where it differs from MariaDB

| Question | MySQL reads |
| --- | --- |
| Check clause of a constraint | `information_schema.CHECK_CONSTRAINTS` from 8.0.16, joined on the schema and the name |
| Settings | `performance_schema.global_variables` on 8.4, and `variables_metadata` joined to it from 9 |
| Can a role log in | `account_locked`, because MySQL marks a role by locking the account |
| Role grants | `mysql.role_edges` |

## Tiers

Tested, which means CI runs them on every change: 8.4 and 26.10. Nightly, which means CI runs them once a night: 9.7 and 26.7. This is the tier list of dbmeta v0.54.1.

## Next

- Run [the quick start](/start/quick-start/) against your own connection.
- Read [the object kinds](/reference/object-kinds/) to see what each kind returns.
- See [the databases reference](/reference/databases/) for the tiers of every product.

