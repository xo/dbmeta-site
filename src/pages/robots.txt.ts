// robots.txt: every crawler can read every page. The AI crawlers are named so
// that the policy is explicit, and so that a change to one of them is one line.
// See D5.
import type { APIRoute } from "astro";

const crawlers = [
  // search and answers
  "OAI-SearchBot",
  "ChatGPT-User",
  "Claude-SearchBot",
  "Claude-User",
  "PerplexityBot",
  "Perplexity-User",
  // training
  "GPTBot",
  "ClaudeBot",
  "Google-Extended",
  "Applebot-Extended",
  "CCBot",
];

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL("https://dbmeta.xoxo.sh");
  const lines = ["User-agent: *", "Allow: /", ""];
  for (const name of crawlers) lines.push(`User-agent: ${name}`);
  lines.push("Allow: /", "", `Sitemap: ${new URL("/sitemap-index.xml", base)}`, "");
  return new Response(lines.join("\n"), {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
