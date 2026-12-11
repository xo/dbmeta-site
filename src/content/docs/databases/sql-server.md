---
title: "Read SQL Server metadata in Go with dbmeta"
description: "What dbmeta reads from SQL Server, which permission a login needs, how an empty answer differs from a refusal, and the tiers of releases 2008 R2 to 2025."
sidebar:
  order: 6
---

dbmeta answers 41 of the 80 [kinds of object](/reference/object-kinds/) on SQL Server, and only PostgreSQL and CockroachDB answer more. It reads the `sys` catalog views and not `INFORMATION_SCHEMA`, which leaves out sequences, roles, privileges and the rest. The dialect is `dbmeta.SQLServer`.

## Which permission a login needs

A `sys` catalog view shows a caller what the caller is allowed to see. When the caller cannot see an object, the view returns fewer rows and does not raise an error. This differs from PostgreSQL, which shows everything, and from MariaDB, which refuses.

So on SQL Server an empty result can mean "none exist" or "you cannot see them". Three queries are affected:

- `ColumnStats` needs `VIEW STATISTICS`.
- `UserMappings` needs a permission at the server level.
- `ForeignTables` reads `sys.external_tables`, which is empty until PolyBase is set up.

Asked as an administrator, as a server login and as a contained database user, only `roles` differs for the server login. A contained user answers the same as the administrator.

## How the releases differ

A query that needs a newer catalog view is refused with `ErrVersionTooOld`, and is never answered with nothing:

| Release | Kinds refused as too old |
| --- | --- |
| 2016 and newer | none |
| 2012 and 2014 | `ForeignTables` and `Policies` |
| 2008 R2 | the two above, and `Sequences` and `ColumnStats` |

## Tiers

Tested, which means CI runs them on every change: 2017, 2019, 2022 and 2025. Verified, which means a person runs them on a development machine before a release and CI does not: 2008 R2, 2012, 2014 and 2016. They need a Windows virtual machine, because Microsoft shipped SQL Server for Linux from 2017. This is the tier list of dbmeta v0.54.1.

## Next

- Run [the quick start](/start/quick-start/) against your own connection.
- Read [the object kinds](/reference/object-kinds/) to see what each kind returns.
- See [the databases reference](/reference/databases/) for the tiers of every product.

