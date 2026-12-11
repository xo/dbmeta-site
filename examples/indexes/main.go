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
	// Each index is one row. The columns of an index are rows of their own.
	for i, err := range dbmeta.Indexes.Each(ctx, m, db, dbmeta.Args{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s on %s: unique=%t primary=%t\n", i.Name, i.Table, i.Unique, i.Primary)
	}
	fmt.Println()
	for c, err := range dbmeta.IndexColumns.Each(ctx, m, db, dbmeta.Args{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s.%s: column %d is %s\n", c.Table, c.Index, c.Ordinal, c.Name.V)
	}
	// endregion
}
