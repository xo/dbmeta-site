// @ts-check
import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";

// SITE_URL is the address that the build is published at.
const site = process.env.SITE_URL ?? "https://dbmeta.xoxo.sh";

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  integrations: [
    starlight({
      title: "dbmeta",
      description:
        "dbmeta reads database metadata in Go: tables, columns, indexes, constraints and more, for 49 databases, with one API and no dependencies.",
      logo: { src: "./src/assets/logo.svg", alt: "" },
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/dbmeta" }],
      editLink: { baseUrl: "https://github.com/xo/dbmeta-site/edit/main/" },
      customCss: ["./src/styles/site.css"],
      // The Go code and the other code blocks take the same theme, so that
      // every code block looks the same.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: { Head: "./src/components/Head.astro" },
      // A link to a page that does not exist stops the build. The twins,
      // llms.txt and the catalog are endpoints and files, so they are named.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link === "/robots.txt" ||
            link === "/sitemap-index.xml" ||
            link.startsWith("/api/") ||
            link.endsWith(".md"),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
        { label: "Concepts", items: [{ autogenerate: { directory: "concepts" } }] },
        { label: "Guides", items: [{ autogenerate: { directory: "guides" } }] },
        { label: "Databases", items: [{ autogenerate: { directory: "databases" } }] },
        { label: "Reference", items: [{ autogenerate: { directory: "reference" } }] },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
      ],
    }),
    // The sitemap names the pages. The Markdown twins and the other files are
    // not pages, so they are not in it.
    sitemap(),
  ],
});
