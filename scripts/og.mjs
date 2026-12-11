// Makes public/og.png, the image of a link preview, from the text below. The
// image is committed, because the fonts of the computer that runs this script
// decide how it looks, and the build must not depend on them. Run it when the
// words change:
//
//   node scripts/og.mjs

import sharp from "sharp";

const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630" viewBox="0 0 1200 630">
  <rect width="1200" height="630" fill="#0b1f1e"/>
  <rect x="0" y="0" width="1200" height="10" fill="#2dd4bf"/>
  <g transform="translate(80 90) scale(1.9)">
    <rect width="64" height="64" rx="12" fill="#0f766e"/>
    <rect x="10" y="12" width="44" height="11" rx="3" fill="#5eead4"/>
    <g fill="none" stroke="#e6fffa" stroke-width="3" stroke-linecap="round">
      <path d="M12 33h40M12 43h40M12 53h40"/>
      <path d="M26 24v31M40 24v31" opacity=".55"/>
    </g>
  </g>
  <text x="230" y="185" font-family="DejaVu Sans, Arial, sans-serif" font-size="96" font-weight="700" fill="#e6fffa">dbmeta</text>
  <text x="80" y="330" font-family="DejaVu Sans, Arial, sans-serif" font-size="54" font-weight="700" fill="#ffffff">Database metadata for Go</text>
  <text x="80" y="400" font-family="DejaVu Sans, Arial, sans-serif" font-size="32" fill="#9fded5">Tables, columns, indexes, constraints and 76 more kinds.</text>
  <text x="80" y="446" font-family="DejaVu Sans, Arial, sans-serif" font-size="32" fill="#9fded5">49 databases. One API. No dependencies.</text>
  <rect x="80" y="500" width="1040" height="2" fill="#134e4a"/>
  <text x="80" y="562" font-family="DejaVu Sans Mono, monospace" font-size="30" fill="#5eead4">go get github.com/xo/dbmeta</text>
  <text x="1120" y="562" text-anchor="end" font-family="DejaVu Sans Mono, monospace" font-size="30" fill="#9fded5">dbmeta.xoxo.sh</text>
</svg>`;

await sharp(Buffer.from(svg))
  .png({ compressionLevel: 9 })
  .toFile(new URL("../public/og.png", import.meta.url).pathname);
