# D1. Every xo repository is set up for coding agents the same way

Status: Decided.

`AGENTS.md` holds the rules, and `CLAUDE.md` holds one line that imports it.
The root holds four documents, and every other document is in `docs/`. The
skills `simple-english` and `go-pedantry` are committed in `.agents/skills`
and in `.claude/skills`, and `skills-lock.json` names their source. A test
checks each of these. This is the same rule as in `xo/dbmeta` and in
`chromedp/chromedp-site`.
