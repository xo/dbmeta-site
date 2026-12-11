// Command sync keeps the code and the output on the pages of the site equal to
// the tested programs in examples/. A page marks a place with a comment, and
// this command rewrites what lies between the comment and its closing comment.
//
//	<!-- include examples/columns/main.go#main -->
//	<!-- /include -->
//	<!-- output examples/columns -->
//	<!-- /output -->
//	<!-- generate databases -->
//	<!-- /generate -->
//
// include copies a region of a Go file, between "// region:NAME" and
// "// endregion", with the indent of the function removed. Without #NAME it
// copies the whole file. output copies expected.txt of an example, which a
// test compares with what the program prints. generate writes a table from
// the catalog that cmd/catalog prints.
//
// With -check the command changes nothing and fails when a page is out of date.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const docs = "src/content/docs"

// marker finds a marked place: the opening comment, the old body and the
// closing comment.
var marker = regexp.MustCompile(`(?s)<!-- (include|output|generate) ([^>]*?) -->\n(.*?)<!-- /(include|output|generate) -->`)

func main() {
	check := flag.Bool("check", false, "fail when a page is out of date and change nothing")
	flag.Parse()
	if err := run(*check); err != nil {
		log.Fatal(err)
	}
}

func run(check bool) error {
	cat, err := loadCatalog()
	if err != nil {
		return err
	}
	var stale []string
	err = filepath.WalkDir(docs, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		old, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		var ferr error
		out := marker.ReplaceAllFunc(old, func(m []byte) []byte {
			sub := marker.FindSubmatch(m)
			kind, arg := string(sub[1]), strings.TrimSpace(string(sub[2]))
			if kind != string(sub[4]) {
				ferr = errors.Join(ferr, fmt.Errorf("%s: <!-- %s --> is closed by <!-- /%s -->", path, kind, sub[4]))
				return m
			}
			body, err := render(cat, kind, arg)
			if err != nil {
				ferr = errors.Join(ferr, fmt.Errorf("%s: %s %s: %w", path, kind, arg, err))
				return m
			}
			return []byte(fmt.Sprintf("<!-- %s %s -->\n%s<!-- /%s -->", kind, arg, body, kind))
		})
		if ferr != nil {
			return ferr
		}
		if !bytes.Equal(old, out) {
			stale = append(stale, path)
			if !check {
				return os.WriteFile(path, out, 0o644)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if check && len(stale) > 0 {
		return fmt.Errorf("out of date, run go run ./cmd/sync: %s", strings.Join(stale, ", "))
	}
	return nil
}

func render(cat *catalog, kind, arg string) (string, error) {
	switch kind {
	case "include":
		return include(arg)
	case "output":
		b, err := os.ReadFile(filepath.Join(arg, "expected.txt"))
		if err != nil {
			return "", fmt.Errorf("reading the expected output: %w", err)
		}
		return fence("text", strings.TrimRight(string(b), "\n")), nil
	case "generate":
		switch arg {
		case "databases":
			return cat.databases(), nil
		case "kinds":
			return cat.kinds(), nil
		}
		return "", fmt.Errorf("no generator named %q", arg)
	}
	return "", fmt.Errorf("no marker named %q", kind)
}

func fence(lang, text string) string {
	return "```" + lang + "\n" + text + "\n```\n"
}

func include(arg string) (string, error) {
	file, name, _ := strings.Cut(arg, "#")
	b, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("reading the program: %w", err)
	}
	text := string(b)
	if name != "" {
		lines := strings.Split(text, "\n")
		var body []string
		in := false
		for _, l := range lines {
			switch t := strings.TrimSpace(l); {
			case t == "// region:"+name:
				in = true
			case t == "// endregion" && in:
				in = false
			case in:
				body = append(body, strings.TrimPrefix(l, "\t"))
			}
		}
		if len(body) == 0 {
			return "", fmt.Errorf("no region %q in %s", name, file)
		}
		text = strings.Join(body, "\n")
	}
	lang := "go"
	switch filepath.Ext(file) {
	case ".sql":
		lang = "sql"
	case ".txt":
		lang = "text"
	}
	return fence(lang, strings.TrimRight(text, "\n")), nil
}

// catalog is the part of the output of cmd/catalog that the tables need.
type catalog struct {
	Version string `json:"version"`
	Kinds   []struct {
		Name     string   `json:"name"`
		Value    string   `json:"value"`
		Answered []string `json:"answered_by"`
		Fields   []string `json:"fields"`
	} `json:"kinds"`
	Databases []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Dialect  string `json:"dialect"`
		Embedded bool   `json:"embedded"`
		Answers  int    `json:"answers"`
	} `json:"databases"`
}

func loadCatalog() (*catalog, error) {
	out, err := exec.Command("go", "run", "./cmd/catalog").Output()
	if err != nil {
		return nil, fmt.Errorf("running cmd/catalog: %w", err)
	}
	var c catalog
	if err := json.Unmarshal(out, &c); err != nil {
		return nil, fmt.Errorf("reading the catalog: %w", err)
	}
	return &c, nil
}

func (c *catalog) databases() string {
	var b strings.Builder
	fmt.Fprintf(&b, "| Database | `dbmeta.Dialect` | Kinds answered of %d |\n| --- | --- | ---: |\n", len(c.Kinds))
	for _, d := range c.Databases {
		name := d.Name
		if d.Embedded {
			name += " (embedded)"
		}
		fmt.Fprintf(&b, "| %s | `%s` | %d |\n", name, d.Dialect, d.Answers)
	}
	return b.String()
}

func (c *catalog) kinds() string {
	var b strings.Builder
	b.WriteString("| Kind | Value | Databases that answer it |\n| --- | --- | ---: |\n")
	for _, k := range c.Kinds {
		fmt.Fprintf(&b, "| %s | `%s` | %d |\n", strings.ReplaceAll(k.Name, "_", " "), k.Value, len(k.Answered))
	}
	return b.String()
}
