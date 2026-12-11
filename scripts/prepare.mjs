// Runs before `astro dev` and `astro build`. It writes public/api/catalog.json,
// the catalog of the kinds of object and the databases of dbmeta as JSON, by
// running cmd/catalog. The file is not committed. It comes from the release of
// dbmeta that go.mod pins, so it cannot drift from the library. See D6.
//
//   node scripts/prepare.mjs

import { execFileSync } from "node:child_process";
import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const out = execFileSync("go", ["run", "./cmd/catalog"], { cwd: root, encoding: "utf8" });
await mkdir(join(root, "public", "api"), { recursive: true });
await writeFile(join(root, "public", "api", "catalog.json"), out);
