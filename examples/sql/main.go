package main

import (
	"fmt"
	"log"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
)

func main() {
	// region:main
	// Build returns a statement and runs nothing. No connection is needed.
	args := dbmeta.Args{Schema: "public", Parent: "book"}.Map()
	for _, release := range []string{"9.6", "19"} {
		var versions dbmeta.VersionSet
		versions.Set("", dbmeta.ParseVersion(release))
		m, err := dbmeta.New(dbmeta.PostgreSQL, versions)
		if err != nil {
			log.Fatal(err)
		}
		query, params, err := dbmeta.Columns.Build(m, args)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("-- PostgreSQL %s, parameters %v\n%s\n\n", release, params, query)
	}
	// endregion
}
