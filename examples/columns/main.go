package main

import (
	"context"
	"fmt"
	"log"

	"github.com/xo/dbmeta"
	"github.com/xo/dbmeta-site/internal/demo"
	_ "github.com/xo/dbmeta/all"
)

func main() {
	ctx := context.Background()
	db, err := demo.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	m, err := dbmeta.Open(ctx, dbmeta.SQLite3, db)
	if err != nil {
		log.Fatal(err)
	}
	// region:main
	args := dbmeta.Args{Parent: "book"}
	for c, err := range dbmeta.Columns.Each(ctx, m, db, args) {
		if err != nil {
			log.Fatal(err)
		}
		null := "NOT NULL"
		if c.Nullable {
			null = "NULL"
		}
		// Default is a sql.Null[string]. A column with no default is absent,
		// which is not the same as a default of the empty string.
		def := "no default"
		if c.Default.Valid {
			def = "default " + c.Default.V
		}
		fmt.Printf("%d %-10s %-14s %-9s %s\n", c.Ordinal, c.Name, c.DataType, null, def)
	}
	// endregion
}
