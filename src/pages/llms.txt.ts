// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { groups, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://dbmeta.xoxo.sh");
  const all = await pages();
  const lines = [
    "# dbmeta",
    "",
    "> dbmeta is a Go library that reads database metadata: tables, columns, indexes, constraints, sequences, privileges and more, 80 kinds of object in all, for 49 databases, through one API. It is pure Go with no dependencies, and it reads only. Import path: github.com/xo/dbmeta.",
    "",
    "Each link below is the Markdown of a page. The code on every page is a program that a test runs, and its output is real. The Go API reference is at https://pkg.go.dev/github.com/xo/dbmeta. /llms-full.txt holds every page in one file, and /api/catalog.json lists every kind of object and every database as JSON.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  lines.push(
    "",
    "## Optional",
    "",
    `- [Catalog of kinds and databases, as JSON](${new URL("/api/catalog.json", base)}): every kind, its fields and parameters, and the databases that answer it`,
    "- [Source code](https://github.com/xo/dbmeta): the library, its decisions and its tests",
    "- [Go reference](https://pkg.go.dev/github.com/xo/dbmeta): the exported API"
  );
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
