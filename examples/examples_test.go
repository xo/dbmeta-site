package examples_test

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "write expected.txt from what each program prints")

// TestEveryExampleRuns runs each program of examples/ and compares what it
// prints with its expected.txt. The pages of the site show both, so a program
// that stops working or changes its output fails here before a reader sees it.
func TestEveryExampleRuns(t *testing.T) {
	dirs, err := filepath.Glob("*/main.go")
	if err != nil {
		t.Fatalf("listing the examples: %v", err)
	}
	if len(dirs) == 0 {
		t.Fatal("no example found")
	}
	for _, main := range dirs {
		dir := filepath.Dir(main)
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command("go", "run", "./"+dir)
			var stderr []byte
			out, err := cmd.Output()
			if ee, ok := err.(*exec.ExitError); ok {
				stderr = ee.Stderr
			}
			if err != nil {
				t.Fatalf("running %s: %v\n%s", dir, err, stderr)
			}
			path := filepath.Join(dir, "expected.txt")
			if *update {
				if err := os.WriteFile(path, out, 0o644); err != nil {
					t.Fatalf("writing %s: %v", path, err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("reading %s, run go test ./examples -update: %v", path, err)
			}
			if string(want) != string(out) {
				t.Errorf("%s printed\n%s\nwant\n%s", dir, out, want)
			}
		})
	}
}
