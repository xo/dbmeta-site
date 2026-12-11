---
title: Install dbmeta for Go
description: Install dbmeta with go get, import the models for your databases, and open a connection with the driver of your choice. dbmeta has no dependencies.
sidebar:
  order: 1
---

dbmeta is a Go module. Its import path is `github.com/xo/dbmeta`. It needs Go 1.27.1 or later, and it is pure Go with no cgo.

```sh
go get github.com/xo/dbmeta
```

## Import the models

A model holds the queries for one database. A model registers itself when you import it, so you import it for its effect.

```go
import (
	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
)
```

The package `all` imports every model. If you want a smaller binary, import only the models that you need:

```go
import (
	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/models/postgres"
	_ "github.com/xo/dbmeta/models/sqlite3"
)
```

A model is a package in `github.com/xo/dbmeta/models/<name>`. The list of models is in [the databases reference](/reference/databases/).

## Bring your own driver

dbmeta imports no database driver. It needs only a value with one method, `QueryContext`, which `*sql.DB`, `*sql.Tx` and `*sql.Conn` all have. You open the connection with the driver of your choice and pass it in.

```go
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}
```

This means that dbmeta never limits the version of your driver. It also means that dbmeta never parses a connection string. If you have a URL, the package [dburl](https://github.com/xo/dburl) opens it and names the dialect for you.

Pass a `*sql.Tx` when you want to read several catalogs from one snapshot.

## Next

Go to the [quick start](/start/quick-start/).
