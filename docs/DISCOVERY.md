# Discovery

This document says what makes the site easy to find and to use, for search
engines and for AI agents, and who does each step. The maintainer asked two
flagship models on 2026-12-11. They are Gemini Pro and OpenAI Pro. A third,
DeepSeek Pro, did not answer, because its account had no balance. D5 holds
what they agreed on. This document holds the steps.

A new domain has no authority. Most of the work is to give search engines a
path in from places they already trust, and to answer the questions that
developers type.

## In this repository

These are done, and the build checks them with `scripts/check-seo.mjs`.

| What                                                            | Where                                                                                                                          |
| --------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| One title, one description, one canonical address on every page | Starlight, and `scripts/check-seo.mjs`                                                                                         |
| A link preview image, 1200 by 630                               | `public/og.png`, made by `scripts/og.mjs`                                                                                      |
| Structured data in JSON-LD                                      | `src/components/Head.astro`: `SoftwareSourceCode` and `WebSite` on the home page, `TechArticle` and `BreadcrumbList` on a page |
| A sitemap                                                       | `@astrojs/sitemap`, at `/sitemap-index.xml`                                                                                    |
| `robots.txt` that names the AI crawlers                         | `src/pages/robots.txt.ts`                                                                                                      |
| A Markdown twin of every page                                   | `src/pages/[...slug].md.ts`, and a link in the head                                                                            |
| `llms.txt` and `llms-full.txt`                                  | `src/pages/llms.txt.ts`, `src/pages/llms-full.txt.ts`                                                                          |
| A catalog as JSON                                               | `public/api/catalog.json`, made by `cmd/catalog`                                                                               |
| Search in the browser                                           | Pagefind, which Starlight builds                                                                                               |
| IndexNow                                                        | `public/<key>.txt`, `scripts/indexnow.mjs` and the job `indexnow` of the workflow. See D8                                      |
| The SQL on the pages                                            | people search for the SQL, and then find the library                                                                           |

## The content that is found

Search engines and agents match a question. The guides are named as a
developer asks: list tables in Go, get the columns of a table in Go, find
foreign keys that have no index. Each opens with the answer, then the code,
then real output. The kinds of object that have the most queries on the web
come next: constraints, privileges, sequences, views and functions. Each can
has a guide that shows the SQL of three databases side by side. A page for each of the six databases that dbmeta calls complete matches the searches of people who use one database.

## Steps for the maintainers

Each step says who does it. A hosting step belongs to the session that sets up
the infrastructure.

1. Set the website field of `xo/dbmeta` on GitHub to
   `https://dbmeta.xoxo.sh`, and put the link on the first lines of its
   README. This is the strongest link, because GitHub is trusted.
2. Put the address of the site in the package comment of `dbmeta`, so that
   pkg.go.dev shows it. pkg.go.dev is the page that Go developers read.
3. Link to the site from the READMEs of `xo/usql` and `xo/dbtpl`, which use
   dbmeta.
4. Hosting: publish `dist/`, and meet the list in [DEPLOY.md](DEPLOY.md).
5. Hosting: verify `xoxo.sh` in Google Search Console with a DNS TXT record,
   which covers every subdomain. Submit `https://dbmeta.xoxo.sh/sitemap-index.xml`.
   Inspect the home page and ask for its indexing.
6. Hosting: verify the site in Bing Webmaster Tools. Bing also feeds
   DuckDuckGo and several AI search products. Import it from Search Console.
7. Hosting: IndexNow tells Bing and others about a change at once. It needs a
   key file at the root and a request after each publish. The workflow does it, and D8 says how. It does not
   reach Google.
8. Ask for a place in awesome-go and in the lists of database tools, when the
   site has been up for some weeks. Follow the rules of each list.
9. Announce a release of dbmeta with a link to the guide that matters for it.

## What is not worth doing

- A meta keywords tag. No engine reads it.
- Schema markup that no engine shows, such as `FAQPage` on a page that is not
  a list of questions. The faq page is a list of questions, and it can carry it.
- A model context protocol server. `/api/catalog.json` is a file, and a file
  is enough until a person needs a protocol.
- Blocking the AI crawlers. The library is open source, and a reader who asks
  an agent for a Go library that reads metadata must find it.

## What the models said that the maintainer must know

`llms.txt` is a convention, and no large search crawler is known to fetch it.
Its use is for a person who gives the address to an agent, and for coding
agents that read a documentation site. It costs little, so the site has it.
Do not expect it to raise a ranking.

Structured data does not give a special result by itself. It helps a machine
read the page, and that is all.

Links from trusted sites are what make a new domain visible. The steps 1 to 3
matter more than any file in this repository.
