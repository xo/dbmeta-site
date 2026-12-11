package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
)

func main() {
	// region:main
	// The same call gives the statement of each database.
	args := dbmeta.Args{Schema: "shop", Name: "orders"}.Map()
	for _, p := range []struct {
		name    string
		dialect dbmeta.Dialect
		release string
	}{
		{"PostgreSQL 19", dbmeta.PostgreSQL, "19"},
		{"MySQL 9.5", dbmeta.MySQL, "9.5"},
		{"SQL Server 2025", dbmeta.SQLServer, "17"},
	} {
		var versions dbmeta.VersionSet
		versions.Set("", dbmeta.ParseVersion(p.release))
		m, err := dbmeta.New(p.dialect, versions)
		if err != nil {
			log.Fatal(err)
		}
		query, params, err := dbmeta.Sequences.Build(m, args)
		if errors.Is(err, dbmeta.ErrNotSupported) {
			// MySQL has no sequences. dbmeta says so and never returns an empty answer.
			fmt.Printf("-- %s: not supported\n\n", p.name)
			continue
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("-- %s, parameters %v\n%s\n\n", p.name, params, query)
	}
	// endregion
}
