package main

import (
	"fmt"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
)

func main() {
	// region:main
	// A psql pattern such as public.film* becomes a schema pattern and a name
	// pattern. The dialect folds each part the way the product folds a name.
	for _, d := range []dbmeta.Dialect{dbmeta.PostgreSQL, dbmeta.Oracle, dbmeta.SQLServer} {
		schema, name := d.Pattern("Sales.Order*")
		fmt.Printf("%-10s schema=%q name=%q\n", d, schema, name)
	}
	// endregion
}
