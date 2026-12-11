# D5. The site is made to be found by people and by agents

Status: Proposed.

The maintainer asked on 2026-12-11 for a site that is easy to find. Gemini Pro
and OpenAI Pro gave advice, and they agreed on these points.

- Every page has its own title, description and canonical address, and a
  sitemap lists the pages.
- `robots.txt` allows every crawler, and names the crawlers of AI products so
  that the policy is plain. An open source library gains from being read. A
  later decision can block the training crawlers.
- Structured data in JSON-LD: `SoftwareSourceCode` for the project and
  `TechArticle` with `BreadcrumbList` for a page.
- A link preview image that is made from text, because the project has no logo.
- A Markdown twin of every page, `llms.txt` and `llms-full.txt`. Both models
  said that no large crawler is known to fetch `llms.txt`. It is cheap, so the
  site has it.
- Pages named as a developer searches, and the SQL on them.
- Links from GitHub, pkg.go.dev, usql and dbtpl matter most, because the
  domain is new. They are listed in `docs/DISCOVERY.md`.

Content negotiation on `Accept: text/markdown`, a protocol server, and
keywords were not adopted. `scripts/check-seo.mjs` checks what the repository
controls.
