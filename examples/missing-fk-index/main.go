package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"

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
	// Read every row of each kind once. A second query inside the loop of a
	// first one needs a second connection, and a pool of one deadlocks.
	type key struct{ table, name string }
	foreign := map[key][]string{}
	for c, err := range dbmeta.ConstraintColumns.Each(ctx, m, db, dbmeta.Args{}) {
		if err != nil {
			log.Fatal(err)
		}
		if !c.ForeignTable.Valid {
			continue // not a foreign key
		}
		k := key{c.Table, c.Constraint}
		foreign[k] = append(foreign[k], c.Name)
	}
	indexed := map[key][]string{} // the columns of each index, in order
	for c, err := range dbmeta.IndexColumns.Each(ctx, m, db, dbmeta.Args{}) {
		if err != nil {
			log.Fatal(err)
		}
		k := key{c.Table, c.Index}
		indexed[k] = append(indexed[k], c.Name.V)
	}

	// A foreign key is covered when an index starts with its columns.
	var missing []string
	for k, cols := range foreign {
		covered := false
		for ik, icols := range indexed {
			if ik.table == k.table && len(icols) >= len(cols) &&
				strings.Join(icols[:len(cols)], ",") == strings.Join(cols, ",") {
				covered = true
			}
		}
		if !covered {
			missing = append(missing, fmt.Sprintf("%s (%s) has no index", k.table, strings.Join(cols, ", ")))
		}
	}
	sort.Strings(missing)
	for _, line := range missing {
		fmt.Println(line)
	}
	// endregion
}
