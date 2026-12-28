import { readFileSync, writeFileSync } from 'node:fs';

// The demo is embedded on the homepage. Keep its standalone shell out of search
// without blocking the iframe or changing the shared client build.
const file = new URL('../public/app-demo/demo.html', import.meta.url);
const html = readFileSync(file, 'utf8');
if (!html.includes('</head>')) throw new Error('Missing demo document head');
if (!html.includes('name="robots"')) {
  writeFileSync(file, html.replace('</head>', '  <meta name="robots" content="noindex" />\n  </head>'));
}
