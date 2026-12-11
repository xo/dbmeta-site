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
	// Only base tables, so that views are left out.
	fmt.Println("tables:")
	for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{Types: []string{"table"}}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(" ", t.Name)
	}

	// A name pattern. % matches any run of characters, as in SQL LIKE.
	fmt.Println("names that start with re:")
	for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{Name: "re%"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(" ", t.Name, t.Type)
	}
	// endregion
}
