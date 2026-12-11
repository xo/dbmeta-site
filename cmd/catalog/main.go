// Command catalog prints the machine readable catalog of dbmeta as JSON: the
// kinds of object that dbmeta reads, the databases that it has a model for, and
// which database answers which kind. It reads dbmeta itself, so the catalog is
// the release of dbmeta that go.mod pins and never a copy that can drift.
//
//	go run ./cmd/catalog > public/api/catalog.json
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/all"
)

// Catalog is the document that the command prints.
type Catalog struct {
	Module    string     `json:"module"`
	Version   string     `json:"version"`
	Docs      string     `json:"documentation"`
	Repo      string     `json:"repository"`
	Reference string     `json:"reference"`
	Note      string     `json:"note"`
	Kinds     []Kind     `json:"kinds"`
	Databases []Database `json:"databases"`
}

// Kind is a kind of object, such as a table.
type Kind struct {
	Name string `json:"name"`
	// Value is the Go value that reads the kind, such as dbmeta.Tables.
	Value  string   `json:"value"`
	Fields []string `json:"fields"`
	Params []string `json:"params"`
	// Answered lists the databases that answer the kind.
	Answered []string `json:"answered_by"`
}

// Database is a database product that dbmeta has a model for. Two products
// can share a dialect, such as MariaDB and MySQL, so a product is not a dialect.
type Database struct {
	// ID is the name that the catalog uses for the product.
	ID   string `json:"id"`
	Name string `json:"name"`
	// Dialect is the Go constant to pass to dbmeta.Open or dbmeta.New, such as
	// dbmeta.PostgreSQL, and DialectName is its string value.
	Dialect     string `json:"dialect"`
	DialectName string `json:"dialect_name"`
	// Embedded is true for a library with no server.
	Embedded bool `json:"embedded"`
	// Answers is the number of kinds the product answers at its newest release.
	Answers int      `json:"answers"`
	Kinds   []string `json:"kinds"`
}

// product is a row of the table of products. The version keys are the product
// keys that a model gates on (D44), the same ones that the coverage test of
// dbmeta sets to count what each product answers.
type product struct {
	id, name string
	dialect  dbmeta.Dialect
	keys     []string
}

var products = []product{
	{"postgres", "PostgreSQL", dbmeta.PostgreSQL, nil},
	{"mariadb", "MariaDB", dbmeta.MySQL, []string{"mariadb"}},
	{"mysql", "MySQL", dbmeta.MySQL, []string{"mysql"}},
	{"sqlite3", "SQLite", dbmeta.SQLite3, nil},
	{"duckdb", "DuckDB", dbmeta.DuckDB, nil},
	{"sqlserver", "SQL Server", dbmeta.SQLServer, nil},
	{"oracle", "Oracle", dbmeta.Oracle, nil},
	{"cassandra", "Apache Cassandra", dbmeta.Cassandra, nil},
	{"scylla", "ScyllaDB", dbmeta.Cassandra, []string{"scylla"}},
	{"clickhouse", "ClickHouse", dbmeta.ClickHouse, nil},
	{"trino", "Trino", dbmeta.Trino, nil},
	{"presto", "Presto", dbmeta.Presto, nil},
	{"firebird", "Firebird", dbmeta.Firebird, nil},
	{"hana", "SAP HANA", dbmeta.HANA, nil},
	{"hive", "Apache Hive", dbmeta.Hive, nil},
	{"exasol", "Exasol", dbmeta.Exasol, nil},
	{"vertica", "Vertica", dbmeta.Vertica, nil},
	{"couchbase", "Couchbase", dbmeta.Couchbase, nil},
	{"cockroachdb", "CockroachDB", dbmeta.CockroachDB, []string{"cockroachdb"}},
	{"cratedb", "CrateDB", dbmeta.CrateDB, []string{"cratedb"}},
	{"questdb", "QuestDB", dbmeta.QuestDB, nil},
	{"tidb", "TiDB", dbmeta.TiDB, []string{"tidb", "mysql"}},
	{"vitess", "Vitess", dbmeta.Vitess, []string{"vitess", "mysql"}},
	{"databend", "Databend", dbmeta.Databend, nil},
	{"singlestore", "SingleStore", dbmeta.MemSQL, []string{"memsql", "mysql"}},
	{"snowflake", "Snowflake", dbmeta.Snowflake, nil},
	{"redshift", "Amazon Redshift", dbmeta.Redshift, nil},
	{"impala", "Apache Impala", dbmeta.Impala, nil},
	{"rqlite", "rqlite", dbmeta.Rqlite, nil},
	{"influxdb", "InfluxDB 3", dbmeta.InfluxDB, nil},
	{"libsql", "libSQL", dbmeta.LibSQL, []string{"libsql"}},
	{"neo4j", "Neo4j", dbmeta.Neo4j, nil},
	{"ydb", "YDB", dbmeta.YDB, nil},
	{"arangodb", "ArangoDB", dbmeta.ArangoDB, nil},
	{"influxql", "InfluxQL", dbmeta.InfluxQL, nil},
	{"surrealdb", "SurrealDB", dbmeta.SurrealDB, nil},
	{"avatica", "Apache Avatica", dbmeta.Avatica, nil},
	{"druid", "Apache Druid", dbmeta.Druid, nil},
	{"drill", "Apache Drill", dbmeta.Drill, nil},
	{"elasticsearch", "Elasticsearch", dbmeta.Elasticsearch, nil},
	{"opensearch", "OpenSearch", dbmeta.OpenSearch, nil},
	{"solr", "Apache Solr", dbmeta.Solr, nil},
	{"spanner", "Google Spanner", dbmeta.Spanner, nil},
	{"bigquery", "Google BigQuery", dbmeta.BigQuery, nil},
	{"athena", "Amazon Athena", dbmeta.Athena, nil},
	{"databricks", "Databricks", dbmeta.Databricks, nil},
	{"cosmos", "Azure Cosmos DB", dbmeta.Cosmos, nil},
	{"maxcompute", "Alibaba MaxCompute", dbmeta.MaxCompute, nil},
	{"tablestore", "Tablestore", dbmeta.Tablestore, nil},
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cat := Catalog{
		Module:    "github.com/xo/dbmeta",
		Version:   version(),
		Docs:      "https://dbmeta.xoxo.sh/",
		Repo:      "https://github.com/xo/dbmeta",
		Reference: "https://pkg.go.dev/github.com/xo/dbmeta",
		Note: "A database answers a kind when its model has a query for it. " +
			"A count is for the newest release of the product. An older release can answer fewer. " +
			"Ask Query.Support with a Meta for the release that you run.",
	}
	values, dialects, err := goNames()
	if err != nil {
		return err
	}
	kinds := map[string]*Kind{}
	var order []string
	for _, q := range dbmeta.Queries() {
		v, ok := values[q.Name()]
		if !ok {
			return fmt.Errorf("no Go value reads the kind %s", q.Name())
		}
		kinds[q.Name()] = &Kind{Name: q.Name(), Value: "dbmeta." + v, Fields: []string{}, Params: []string{}, Answered: []string{}}
		order = append(order, q.Name())
	}
	for _, p := range products {
		info, ok := p.dialect.Info()
		if !ok {
			return fmt.Errorf("the model of %s is not in this build", p.id)
		}
		// The newest release of the product, because a count says what the
		// model can do and not what an old server allows.
		var versions dbmeta.VersionSet
		versions.Set("", dbmeta.V(9999))
		for _, key := range p.keys {
			versions.Set(key, dbmeta.V(9999))
		}
		m, err := dbmeta.New(p.dialect, versions)
		if err != nil {
			return fmt.Errorf("making a model for %s: %w", p.id, err)
		}
		db := Database{ID: p.id, Name: p.name, Dialect: "dbmeta." + dialects[string(p.dialect)], DialectName: string(p.dialect), Embedded: info.Embedded, Kinds: []string{}}
		for _, q := range dbmeta.Queries() {
			if q.Support(m) != dbmeta.Supported {
				continue
			}
			k := kinds[q.Name()]
			db.Kinds = append(db.Kinds, q.Name())
			k.Answered = append(k.Answered, p.id)
			if len(k.Fields) == 0 {
				fields, err := q.Fields(m)
				if err != nil {
					return fmt.Errorf("reading the fields of %s for %s: %w", q.Name(), p.id, err)
				}
				for _, f := range fields {
					k.Fields = append(k.Fields, f.Name)
				}
				params, err := q.Params(m)
				if err != nil {
					return fmt.Errorf("reading the parameters of %s for %s: %w", q.Name(), p.id, err)
				}
				for _, param := range params {
					k.Params = append(k.Params, param.Name)
				}
			}
		}
		db.Answers = len(db.Kinds)
		cat.Databases = append(cat.Databases, db)
	}
	for _, name := range order {
		cat.Kinds = append(cat.Kinds, *kinds[name])
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(cat)
}

// goNames reads the source of dbmeta for the name of the Go value of each
// kind and the name of the Go constant of each dialect, because no API returns
// them.
func goNames() (values, dialects map[string]string, err error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/xo/dbmeta").Output()
	if err != nil {
		return nil, nil, fmt.Errorf("finding dbmeta: %w", err)
	}
	dir := strings.TrimSpace(string(out))
	values, dialects = map[string]string{}, map[string]string{}
	valueRE := regexp.MustCompile(`(?m)^\s*(?:var )?(\w+) += NewQuery\[\w+\]\("(\w+)"\)`)
	dialectRE := regexp.MustCompile(`(?m)^\s+(\w+)\s+Dialect = "(\w+)"`)
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, nil, fmt.Errorf("listing the source of dbmeta: %w", err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, fmt.Errorf("reading %s: %w", f, err)
		}
		for _, m := range valueRE.FindAllSubmatch(b, -1) {
			values[string(m[2])] = string(m[1])
		}
		for _, m := range dialectRE.FindAllSubmatch(b, -1) {
			if _, dup := dialects[string(m[2])]; !dup {
				dialects[string(m[2])] = string(m[1])
			}
		}
	}
	return values, dialects, nil
}

// version returns the release of dbmeta that go.mod pins.
func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range bi.Deps {
			if dep.Path == "github.com/xo/dbmeta" {
				return dep.Version
			}
		}
	}
	return "unknown"
}
