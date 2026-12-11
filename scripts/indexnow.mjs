// Tells the search engines that take IndexNow that the pages changed. The CI
// workflow runs it after a publish. It reads the addresses from the sitemap in
// dist/ and sends them in one request. The key is the name of the one file of
// 32 hexadecimal digits in public/, and the same file is served at the root of
// the site, which is how the search engine knows that the site owns the key.
// The key is not a secret. See D8.
//
//   node scripts/indexnow.mjs          send the request
//   node scripts/indexnow.mjs --dry    print the request and send nothing

import { readdir, readFile } from "node:fs/promises";
import { join } from "node:path";

const dry = process.argv.includes("--dry");
const site = (process.env.SITE_URL ?? "https://dbmeta.xoxo.sh").replace(/\/$/, "");
const dist = new URL("../dist/", import.meta.url).pathname;
const pub = new URL("../public/", import.meta.url).pathname;

const keys = (await readdir(pub)).filter((n) => /^[0-9a-f]{32}\.txt$/.test(n));
if (keys.length !== 1) throw new Error(`public/ holds ${keys.length} key files, want 1`);
const key = keys[0].slice(0, -4);

// Every address in every sitemap that dist/ holds, which are the pages.
const urls = [];
for (const name of await readdir(dist)) {
  if (!/^sitemap-\d+\.xml$/.test(name)) continue;
  const xml = await readFile(join(dist, name), "utf8");
  for (const m of xml.matchAll(/<loc>([^<]+)<\/loc>/g)) urls.push(m[1]);
}
if (urls.length === 0) throw new Error("the sitemap in dist/ names no page");

const body = {
  host: new URL(site).host,
  key,
  keyLocation: `${site}/${key}.txt`,
  urlList: urls,
};
if (dry) {
  console.log(JSON.stringify(body, null, 2));
  process.exit(0);
}
const res = await fetch("https://api.indexnow.org/indexnow", {
  method: "POST",
  headers: { "Content-Type": "application/json; charset=utf-8" },
  body: JSON.stringify(body),
});
console.log(`IndexNow answered ${res.status} for ${urls.length} addresses`);
// 200 and 202 mean that the request was taken.
if (res.status !== 200 && res.status !== 202) process.exit(1);
