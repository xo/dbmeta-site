package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
	_ "modernc.org/sqlite"

	"github.com/xo/dbmeta-site/internal/demo"
)

func main() {
	ctx := context.Background()
	// region:main
	// The caller opens the connection with the driver of its choice. dbmeta
	// imports no driver. This program uses the pure Go SQLite driver.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // an in-memory database belongs to one connection

	// Create the sample schema from the page. demo.Schema holds its SQL.
	if _, err := db.ExecContext(ctx, demo.Schema); err != nil {
		log.Fatal(err)
	}

	// The caller names the dialect, and dbmeta reads the server version.
	m, err := dbmeta.Open(ctx, dbmeta.SQLite3, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(m)

	// One loop, whatever the database is.
	for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-12s %s\n", t.Name, t.Type)
	}
	// endregion
}
