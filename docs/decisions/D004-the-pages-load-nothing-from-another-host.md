# D4. The pages load nothing from another host

Status: Decided.

No font, script, style, image or analytics comes from another host. The fonts
are npm packages that the build copies. `scripts/check-dist.mjs` checks the
built pages. A reader is not tracked, the site works offline from a cache, and
the host needs no content security exception.
