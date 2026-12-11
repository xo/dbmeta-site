---
title: "Read SQLite metadata in Go with dbmeta"
description: "What dbmeta reads from a SQLite database, why no permission or server is involved, and how the drivers mattn/go-sqlite3 and modernc.org/sqlite are tested."
sidebar:
  order: 4
---

SQLite has no server and no users. dbmeta answers 15 of the 80 [kinds of object](/reference/object-kinds/) on it, and every example on this site runs on it. The dialect is `dbmeta.SQLite3`.

## Which permission a user needs

None. SQLite has no users, so the file that you can open is the file that you can read. Nothing in the answer depends on who asks.

## Which release

The release is the one that the Go driver was built with. There is nothing to upgrade on its own, and the model has no version gate, because every pragma that it reads exists since SQLite 3.37, from 2021. The only way to reach an older one is to pin an old driver on purpose.

## The drivers

Two drivers are tested, and each is a subtest named for it:

- `mattn/go-sqlite3` builds the real SQLite source and needs cgo. It is the primary driver.
- `modernc.org/sqlite` is a translation to pure Go. It is what a program that cannot use cgo runs, and it is what the examples on this site use.

The dbmeta package itself has no driver and no cgo, so a program that imports it can cross compile.

## Tiers

SQLite is Tested, which means CI runs it on every change. The release under test is the one that the driver carries.

## What SQLite does not answer

One query answers incompletely, and the model says so. See [COVERAGE.md](https://github.com/xo/dbmeta/blob/main/docs/COVERAGE.md) for the list.

## Next

- Run [the quick start](/start/quick-start/) against your own connection.
- Read [the object kinds](/reference/object-kinds/) to see what each kind returns.
- See [the databases reference](/reference/databases/) for the tiers of every product.

