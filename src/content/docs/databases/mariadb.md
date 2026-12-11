---
title: "Read MariaDB metadata in Go with dbmeta"
description: "What dbmeta reads from a MariaDB catalog, which permission a user needs, how it differs from MySQL, and which tier each release is in."
sidebar:
  order: 2
---

MariaDB and MySQL share one dialect, `dbmeta.MySQL`, and one model. dbmeta answers 33 of the 80 [kinds of object](/reference/object-kinds/) on MariaDB and 31 on MySQL. MariaDB answers three that MySQL cannot: sequences, aggregates and column statistics.

## Tell dbmeta that the server is MariaDB

MariaDB 13.0 and MySQL 26.7 are different products with unrelated version numbers. A gate such as "10.2 and later" then means "MariaDB only", and it is silently wrong. So the version set names the product. Read [detect the server version](/guides/detect-the-server-version/) to see how, and [versions](/concepts/versions/) for the reason.

## Which permission a user needs

Most queries read `information_schema`, which shows a user the objects that the user has a right to. Six queries read tables of the `mysql` database instead: `aggregates`, `column_stats`, `foreign_servers`, `role_grants`, `roles` and `user_mappings`. A user that holds ALL PRIVILEGES on only its own database is refused on those six, with an error, because the user cannot read the `mysql` database. dbmeta does not hide this. On the older releases 10.6 and 10.11 `functions` is refused too.

If you need those six, connect as a user that can read the `mysql` database.

## What MariaDB answers that MySQL does not

- `Sequences`. MySQL has none.
- `Aggregates`, from `mysql.proc` and `mysql.func`.
- `ColumnStats`, from `mysql.column_stats` and `mysql.table_stats`.

## Tiers

Tested, which means CI runs them on every change: 10.6 and 13.1. Nightly, which means CI runs them once a night: 10.11, 11.4, 11.8, 12.3 and 13.0. This is the tier list of dbmeta v0.54.1. A job also runs MariaDB and MySQL against the same schema and compares the answers.

## Next

- Run [the quick start](/start/quick-start/) against your own connection.
- Read [the object kinds](/reference/object-kinds/) to see what each kind returns.
- See [the databases reference](/reference/databases/) for the tiers of every product.

