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
	// region:main
	// Read the version from the server.
	versions, err := dbmeta.SQLite3.Version(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("server:", versions)
	fmt.Println("at least 3.35:", versions.Main().AtLeast(dbmeta.V(3, 35)))

	// Or say what the version is. A proxy can hide the server, and a test has
	// no server at all. dbmeta never detects a version behind your back.
	var forced dbmeta.VersionSet
	forced.Set("", dbmeta.ParseVersion("9.6"))
	m, err := dbmeta.New(dbmeta.PostgreSQL, forced)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("forced:", m.Dialect(), m.Version().Main())
	// endregion
}
