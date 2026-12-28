import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import sharp from 'sharp';
import { sitemapEntry } from './sitemap.mjs';

const dist = new URL('../dist/', import.meta.url);
const read = path => readFileSync(new URL(path, dist), 'utf8');
const site = read('../../internal/webui/website.txt').trim();
const cover = site + 'share.png';
const production = process.env.GITHUB_REPOSITORY === 'UnbalancedCat/ipgw-meta' &&
  process.env.GITHUB_REF === 'refs/heads/main' &&
  process.env.PROJECT === 'ipgw-meta-production' && process.env.GITHUB_EVENT_NAME !== 'pull_request';
const { width, height, format } = await sharp(readFileSync(new URL('share.png', dist))).metadata();
assert.deepEqual([width, height, format], [1200, 630, 'png']);
assert.equal(read('robots.txt').trim(), 'Sitemap: ' + site + 'sitemap-index.xml');
assert.match(read('_redirects'), /^\/sitemap\.xml\s+\/sitemap-index\.xml\s+301$/m);
for (const file of ['404.html', 'app-demo/demo.html']) {
  assert.match(read(file), /<meta name="robots" content="noindex"/, file);
}

const pages = readdirSync(dist, { recursive: true }).map(file => file.replaceAll('\\', '/'))
  .filter(file => /(^|\/)index\.html$/.test(file) && !file.startsWith('app-demo/'))
  .map(file => site + file.slice(0, -'index.html'.length)).sort();
const targets = [];
let dated = 0;
for (const [, url] of read('sitemap-index.xml').matchAll(/<loc>([^<]+)<\/loc>/g)) {
  assert.ok(url.startsWith(site) && /^sitemap-\d+\.xml$/.test(url.slice(site.length)), url);
  const xml = read(url.slice(site.length));
  for (const [, block] of xml.matchAll(/<url>([\s\S]*?)<\/url>/g)) {
    const loc = block.match(/<loc>([^<]+)<\/loc>/)?.[1];
    assert.ok(loc && loc.startsWith(site), block);
    targets.push(loc);
    const date = block.match(/<lastmod>([^<]+)<\/lastmod>/)?.[1];
    assert.equal(date, sitemapEntry({ url: loc }).lastmod, loc);
    if (date) {
      assert.ok(Number.isFinite(Date.parse(date)), loc);
      dated++;
    }
  }
}
assert.deepEqual(targets.sort(), pages);
if (process.env.CI) assert.equal(dated, pages.length, 'CI needs full source history');

const titles = new Set(), descriptions = new Set();
for (const url of pages) {
  const html = read(url.slice(site.length) + 'index.html');
  const head = html.split('</head>')[0];
  const one = pattern => {
    const matches = [...head.matchAll(pattern)];
    assert.equal(matches.length, 1, url + ' ' + pattern);
    assert.ok(matches[0][1].trim(), url);
    return matches[0][1];
  };
  const meta = key => one(new RegExp('<meta (?:name|property)="' + key + '" content="([^"]*)"', 'g'));
  const title = one(/<title>(.*?)<\/title>/g);
  if (production && url === site) assert.match(meta('google-site-verification'), /^[\w-]+$/);
  else assert.doesNotMatch(head, /google-site-verification/);
  const description = meta('description');
  assert.ok(!titles.has(title) && !descriptions.has(description), url);
  titles.add(title);
  descriptions.add(description);
  assert.equal(html.match(/<h1\b/g)?.length, 1, url);
  assert.doesNotMatch(head, /<meta name="robots"[^>]*noindex/i);
  assert.equal(one(/<link rel="canonical" href="([^"]+)"/g), url);
  assert.equal(one(/<link rel="sitemap" href="([^"]+)"/g), '/sitemap-index.xml');
  assert.equal(meta('og:url'), url);
  assert.equal(meta('og:type'), url === site ? 'website' : 'article');
  assert.equal(meta('twitter:card'), 'summary_large_image');
  for (const prefix of ['og:', 'twitter:']) {
    assert.equal(meta(prefix + 'title'), title);
    assert.equal(meta(prefix + 'description'), description);
    assert.equal(meta(prefix + 'image'), cover);
    meta(prefix + 'image:alt');
  }
  const json = JSON.parse(one(/<script type="application\/ld\+json">([\s\S]*?)<\/script>/g));
  assert.equal(json['@context'], 'https://schema.org');
  const find = type => json['@graph'].find(node => node['@type'] === type);
  if (url === site) {
    assert.equal(find('WebSite').url, site);
    assert.equal(find('SoftwareApplication').downloadUrl, site + '#install');
    assert.match(html, /id="install"/);
  } else {
    const trail = find('BreadcrumbList').itemListElement;
    assert.equal(trail[0].item, site);
    assert.equal(trail.at(-1).item, url);
    trail.forEach(({ position, name, item }, i) => {
      assert.ok(name && position === i + 1 && pages.includes(item), url);
    });
    if (/^\/(guides|getting-started|cli|developer)\//.test(new URL(url).pathname)) {
      assert.equal(find('TechArticle').url, url);
    }
  }
}
console.log('SEO verified for %d pages, %d lastmod dates and %dx%d cover', pages.length, dated, width, height);
