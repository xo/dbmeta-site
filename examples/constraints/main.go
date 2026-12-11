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
	// A constraint has its definition as text, for a person to read.
	for c, err := range dbmeta.Constraints.Each(ctx, m, db, dbmeta.Args{Parent: "review"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-12s %-12s %s\n", c.Name, c.Type, c.Definition.V)
	}

	// The same facts in parts, for a program. A composite key is several rows.
	fmt.Println()
	for c, err := range dbmeta.ConstraintColumns.Each(ctx, m, db, dbmeta.Args{Parent: "review"}) {
		if err != nil {
			log.Fatal(err)
		}
		if c.ForeignTable.Valid {
			fmt.Printf("%s.%s -> %s.%s\n", c.Table, c.Name, c.ForeignTable.V, c.ForeignName.V)
		}
	}
	// endregion
}
