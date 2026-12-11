---
title: "dbmeta output from PostgreSQL, MariaDB and SQL Server"
description: "The same dbmeta program run against real PostgreSQL 19, MariaDB 13.1 and SQL Server 2025 servers, with the output of each, and the steps to make the output again."
sidebar:
  order: 14
---

Every other page on this site runs on SQLite, because SQLite needs no server and CI can check it. This page shows the same calls on three real servers. The answers are richer, and they differ in ways that matter. The output below is a recording. CI does not check it, because CI has no server for it.

## What was run

The program creates a small `shop` schema on the server, and then reads it with `dbmeta.Tables`, `dbmeta.Columns`, `dbmeta.Indexes`, `dbmeta.Constraints` and `dbmeta.Views`. The same schema is written in the SQL of each database.

<!-- include recordings/schema/postgres.sql -->
```sql
CREATE SCHEMA shop;

CREATE TABLE shop.author (
    id   integer NOT NULL PRIMARY KEY,
    name text NOT NULL UNIQUE,
    born date
);

CREATE TABLE shop.book (
    id        integer NOT NULL PRIMARY KEY,
    author_id integer NOT NULL REFERENCES shop.author (id),
    title     text NOT NULL,
    isbn      text,
    price     numeric(8, 2) DEFAULT 9.99 CHECK (price >= 0)
);

COMMENT ON TABLE shop.book IS 'Books for sale';

CREATE INDEX book_author ON shop.book (author_id);

CREATE VIEW shop.recent_book AS
    SELECT id, title FROM shop.book ORDER BY id DESC LIMIT 10;
```
<!-- /include -->

The Go side is one loop for every database. Only the dialect and the driver change. The source is [recordings/main.go](https://github.com/xo/dbmeta-site/blob/main/recordings/main.go).

## PostgreSQL 19

<!-- include recordings/out/postgres-19.txt -->
```text
PostgreSQL 19.0 (Debian 19.0-2.pgdg13+1)

tables
  author       table  comment=NULL
  book         table  comment=Books for sale
  recent_book  view   comment=NULL

columns of book
  id         integer        nullable=false pk=true  default=NULL
  author_id  integer        nullable=false pk=false default=NULL
  title      text           nullable=false pk=false default=NULL
  isbn       text           nullable=true  pk=false default=NULL
  price      numeric(8,2)   nullable=true  pk=false default=9.99

indexes of book
  book_author                  unique=false type=btree
  book_pkey                    unique=true  type=btree

constraints of book
  book_author_id_fkey          foreign key  definition=FOREIGN KEY (author_id) REFERENCES shop.author(id)
  book_pkey                    primary key  definition=PRIMARY KEY (id)
  book_price_check             check        definition=CHECK (price >= 0::numeric)

views
  recent_book  definition= SELECT id, title FROM shop.book ORDER BY id DESC LIMIT 10;
```
<!-- /include -->

## MariaDB 13.1

<!-- include recordings/out/mariadb-13.1.txt -->
```text
MariaDB 13.1.2-MariaDB-ubu2604

tables
  author       table  comment=NULL
  book         table  comment=Books for sale
  recent_book  view   comment=NULL

columns of book
  id         int(11)        nullable=false pk=true  default=NULL
  author_id  int(11)        nullable=false pk=false default=NULL
  title      varchar(200)   nullable=false pk=false default=NULL
  isbn       varchar(20)    nullable=true  pk=false default=NULL
  price      decimal(8,2)   nullable=true  pk=false default=9.99

indexes of book
  book_author                  unique=false type=BTREE
  PRIMARY                      unique=true  type=BTREE

constraints of book
  book_author_fk               foreign key  definition=NULL
  price                        check        definition=`price` >= 0
  PRIMARY                      primary key  definition=NULL

views
  recent_book  definition=select `shop`.`book`.`id` AS `id`,`shop`.`book`.`title` AS `title` from `shop`.`book` order by `shop`.`book`.`id` desc limit 10
```
<!-- /include -->

## SQL Server 2025

<!-- include recordings/out/sqlserver-2025.txt -->
```text
Microsoft SQL Server 2025 17.0.5005.3, RTM-CU9, Enterprise Developer Edition (64-bit)

tables
  author       table  comment=NULL
  book         table  comment=Books for sale
  recent_book  view   comment=NULL

columns of book
  id         int            nullable=false pk=true  default=NULL
  author_id  int            nullable=false pk=false default=NULL
  title      nvarchar(200)  nullable=false pk=false default=NULL
  isbn       nvarchar(20)   nullable=true  pk=false default=NULL
  price      decimal(8,2)   nullable=true  pk=false default=((9.99))

indexes of book
  book_author                  unique=false type=nonclustered
  PK__book__3213E83FB33178AD   unique=true  type=clustered

constraints of book
  CK__book__price__33F4B129    check        definition=([price]>=(0))
  DF__book__price__33008CF0    default      definition=((9.99))
  FK__book__author_id__320C68B7 foreign key  definition=NULL
  PK__book__3213E83FB33178AD   primary key  definition=NULL

views
  recent_book  definition=CREATE VIEW shop.recent_book AS SELECT TOP 10 id, title FROM shop.book ORDER BY id DESC
```
<!-- /include -->

## What to see in the output

- The table comment `Books for sale` arrives on all three, from three different places: `COMMENT ON` in PostgreSQL, the table option in MariaDB and an extended property in SQL Server. dbmeta hides that difference.
- A field that a database cannot fill is NULL, and the program prints it as `NULL`. MariaDB and SQL Server give no text for the definition of a primary key or a foreign key, so `definition=NULL` is the true answer. PostgreSQL has `pg_get_constraintdef`, so it gives the text. See [how NULL works](/concepts/nulls/).
- SQL Server makes up a name for a constraint that you did not name, such as `CK__book__price__33F4B129`. The suffix differs on each run, so a name like it is not a stable key.
- The type names are the ones of each database: `integer`, `int(11)` and `int`.

## Make the output again

The recording was made on 2026-12-11 with `dbmeta` v0.54.1, on the releases that the headings name. You need `podman` or `docker`, and a clone of [xo/dbmeta](https://github.com/xo/dbmeta). The `dbrun` command of that repository starts every database, and it is the only thing that does.

```bash
cd dbmeta/test
go run ./cmd/dbrun start postgres-19 mariadb-13.1 sqlserver-2025
```

The `start` command prints the connection string of each server, as `DBMETA_POSTGRES`, `DBMETA_MYSQL` and `DBMETA_SQLSERVER`. Then run the program from the `recordings` folder of this site with the name of the product and the connection string. The drivers are `pgx` for PostgreSQL, `go-sql-driver/mysql` for MariaDB and `go-mssqldb` for SQL Server.

```bash
cd dbmeta-site/recordings
go run . postgres "postgres://postgres:...@127.0.0.1:20010/postgres?sslmode=disable"
```

Remove the servers when you are done with `dbrun remove`.
