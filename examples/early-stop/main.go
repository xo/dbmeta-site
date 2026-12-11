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
	// First returns the first row and closes the rows at once.
	t, ok, err := dbmeta.First(dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{Name: "book"}))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ok, t.Name, t.Type)

	// A break releases the connection too.
	for t, err := range dbmeta.Tables.Each(ctx, m, db, dbmeta.Args{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(t.Name)
		break
	}
	// endregion
}
