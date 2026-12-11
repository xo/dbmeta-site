// Checks the built pages in dist/ for what search engines and agents need
// (docs/DISCOVERY.md): on every page a title, a description, a canonical
// address, a link preview, structured data and a Markdown twin, and in the
// site a sitemap, robots.txt, llms.txt and the catalog.
//
//   node scripts/check-seo.mjs

import { readdir, readFile, stat } from "node:fs/promises";
import { join, relative } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const dist = join(root, "dist");
const site = process.env.SITE_URL ?? "https://dbmeta.xoxo.sh";
const problems = [];

async function* walk(dir) {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) yield* walk(path);
    else yield path;
  }
}

const exists = (p) =>
  stat(p).then(
    () => true,
    () => false
  );

const titles = new Map();
let pages = 0;
for await (const path of walk(dist)) {
  if (!path.endsWith("index.html")) continue;
  const name = relative(dist, path);
  if (name === "404.html" || name.startsWith("404")) continue;
  const html = await readFile(path, "utf8");
  pages++;
  const title = html.match(/<title>([^<]*)<\/title>/)?.[1] ?? "";
  const description = html.match(/<meta name="description" content="([^"]*)"/)?.[1] ?? "";
  const canonical = html.match(/<link rel="canonical" href="([^"]*)"/)?.[1] ?? "";
  if (title === "") problems.push(`${name}: no title`);
  if (title.length > 70)
    problems.push(`${name}: the title has ${title.length} characters, and 70 is the most`);
  if (titles.has(title)) problems.push(`${name}: the title of ${titles.get(title)} too`);
  titles.set(title, name);
  if (description.length < 50) problems.push(`${name}: the description is missing or short`);
  if (description.length > 200)
    problems.push(
      `${name}: the description has ${description.length} characters, and 200 is the most`
    );
  if (!canonical.startsWith(site))
    problems.push(`${name}: the canonical address is "${canonical}"`);
  if (!html.includes('property="og:image"')) problems.push(`${name}: no og:image`);
  if (!html.includes("application/ld+json")) problems.push(`${name}: no structured data`);
  const dir = name.replace(/index\.html$/, "").replace(/\/$/, "");
  const twin = dir === "" ? "index.md" : dir + ".md";
  if (!(await exists(join(dist, twin)))) problems.push(`${name}: no Markdown twin ${twin}`);
}

for (const file of [
  "sitemap-index.xml",
  "robots.txt",
  "llms.txt",
  "llms-full.txt",
  "api/catalog.json",
  "og.png",
  "favicon.svg",
]) {
  if (!(await exists(join(dist, file)))) problems.push(`dist/${file} is missing`);
}
const robots = await readFile(join(dist, "robots.txt"), "utf8").catch(() => "");
if (/^Disallow:\s*\/\s*$/m.test(robots)) problems.push("robots.txt blocks the whole site");
if (!robots.includes(`Sitemap: ${site}/sitemap-index.xml`))
  problems.push("robots.txt names no sitemap");

// IndexNow needs a key file at the root whose name is the key and whose body
// is the key. See D8.
const keys = (await readdir(dist)).filter((n) => /^[0-9a-f]{32}\.txt$/.test(n));
if (keys.length !== 1) problems.push(`dist holds ${keys.length} IndexNow key files, want 1`);
else if ((await readFile(join(dist, keys[0]), "utf8")).trim() !== keys[0].slice(0, -4))
  problems.push(`the IndexNow key file ${keys[0]} does not hold its own name`);

if (problems.length > 0) {
  console.error("the built site fails the discovery check:\n" + problems.join("\n"));
  process.exit(1);
}
console.log(`${pages} pages pass the discovery check`);
