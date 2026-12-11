# D8. IndexNow sends the pages after each publish

Status: Proposed.

The maintainer asked on 2026-12-11 for all of the work in the backlog. W2 asked
who holds the key and which job sends the request.

The key is not a secret. Its only use is to show a search engine that the site
owns it, and for that the key file must be public. So the key is the name of
one file of 32 hexadecimal digits in `public/`, and the file holds the same
digits. The repository holds it, and no CI secret is needed.

The workflow runs the job `indexnow` after the job `deploy`. The job builds the
site, and `scripts/indexnow.mjs` reads the addresses from the sitemap and sends
them to `https://api.indexnow.org/indexnow` in one request. The job can fail
without failing the publish, because the pages are already live.

IndexNow does not reach Google. Google reads the sitemap, which a maintainer
sends once in Search Console. See [DISCOVERY.md](../DISCOVERY.md).

To change the key, delete the file in `public/` and make one with a new name
and the same name as its body.
