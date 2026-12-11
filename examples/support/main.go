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
	// Ask whether a database answers a question before you ask it. No
	// connection is needed, because the answer comes from the model.
	for _, d := range []dbmeta.Dialect{dbmeta.PostgreSQL, dbmeta.MySQL, dbmeta.SQLite3} {
		var versions dbmeta.VersionSet
		versions.Set("", dbmeta.ParseVersion("99"))
		m, err := dbmeta.New(d, versions)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-10s sequences: %-14s policies: %s\n",
			d, dbmeta.Sequences.Support(m), dbmeta.Policies.Support(m))

		// Building the statement for a kind that the database has no object
		// for returns ErrNotSupported. An empty result would mean something
		// else: that the server holds none.
		_, _, err = dbmeta.Policies.Build(m, dbmeta.Args{}.Map())
		fmt.Println("           ErrNotSupported:", errors.Is(err, dbmeta.ErrNotSupported))
	}
	// endregion
}
