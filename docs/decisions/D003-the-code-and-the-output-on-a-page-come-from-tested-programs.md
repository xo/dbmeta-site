# D3. The code and the output on a page come from tested programs

Status: Proposed.

A Go program on a page is a program of `examples/`, and its output is the
`expected.txt` of the program. A test runs each program and compares what it
prints with `expected.txt`. `cmd/sync` copies the code and the output into the
page, between comments that stay in the Markdown. So a page never shows code
that does not compile or output that no program printed. A page is plain
Markdown, so the Markdown twin of a page is the page, and it needs no
expansion.

The cost is that a page holds a copy. `go run ./cmd/sync -check` fails when
the copy is out of date.

Two other ways were rejected. A directive that reads the program at build
time needs a plugin and an expansion for the twins, which `chromedp-site`
carries. An MDX import cannot be read as Markdown by an agent.
