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
  <rect width="64" height="64" rx="14" fill="#0f766e"/>
  <!-- A database drum, read through a lens. -->
  <g fill="none" stroke="#e6fffa" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round">
    <ellipse cx="29" cy="16" rx="15" ry="5.5" fill="#5eead4" stroke="#5eead4"/>
    <path d="M14 16v22c0 3 6.7 5.5 15 5.5M44 16v10"/>
    <path d="M14 27c0 3 6.7 5.5 15 5.5 3.600 0 6.900-.5 9.500-1.300" opacity=".6"/>
  </g>
  <g fill="none" stroke="#e6fffa" stroke-width="3.6" stroke-linecap="round">
    <circle cx="42" cy="40" r="9" fill="#0f766e"/>
    <path d="M48.700 46.700L55 53"/>
  </g>
  <path d="M37.500 40h9M42 35.500v9" stroke="#5eead4" stroke-width="2.4" stroke-linecap="round" opacity="0"/>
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
