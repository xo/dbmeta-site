// The text of the Markdown twins of the pages, of llms.txt and of
// llms-full.txt, for agents. A twin is the Markdown file of a page. The code
// and the output in it are already in the file, because cmd/sync wrote them
// there, so the pages and the twins hold the same facts. See D3.
import { getCollection, type CollectionEntry } from "astro:content";

type Page = CollectionEntry<"docs">;

/** The groups of the sidebar, in its order, with their folders. */
export const groups: [string, string][] = [
  ["Get started", "start"],
  ["Concepts", "concepts"],
  ["Guides", "guides"],
  ["Databases", "databases"],
  ["Reference", "reference"],
  ["Project", "project"],
];

/** pages returns the pages of the site, in the order of the sidebar. */
export async function pages(): Promise<Page[]> {
  const all = await getCollection("docs");
  const order = (p: Page) => p.data.sidebar?.order ?? 1000;
  const out: Page[] = all.filter((p) => p.id === "index");
  for (const [, dir] of groups) {
    out.push(
      ...all
        .filter((p) => p.id.startsWith(dir + "/"))
        .sort((a, b) => order(a) - order(b) || a.data.title.localeCompare(b.data.title))
    );
  }
  return out;
}

/** twinPath returns the address of the twin of a page, such as /start/install.md. */
export function twinPath(p: Page): string {
  return `/${p.id}.md`;
}

/** pagePath returns the address of a page, such as /start/install/. */
export function pagePath(p: Page): string {
  return p.id === "index" ? "/" : `/${p.id}/`;
}

/** twin returns the Markdown twin of a page. */
export function twin(p: Page, site: URL): string {
  const head = [`# ${p.data.title}`, ""];
  if (p.data.description) head.push(`> ${p.data.description}`, "");
  head.push(`The page: ${new URL(pagePath(p), site)}`, "", "");
  // A marker of cmd/sync is a comment in the page and noise in the twin.
  const body = (p.body ?? "").replace(/^<!-- \/?(include|output|generate)\b.*-->\n/gm, "");
  return head.join("\n") + body.trim() + "\n";
}
