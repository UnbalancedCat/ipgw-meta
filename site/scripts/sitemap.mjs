import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../../', import.meta.url));
const docs = 'site/src/content/docs/';
const landing = 'site/src/components/landing/';

// Read the history once. Never stamp a page with the build time or a shallow
// checkout's initial commit. A source archive can still build without dates.
function history() {
  const git = (...args) => execFileSync('git', args, { cwd: root, encoding: 'utf8', stdio: 'pipe' });
  const dates = new Map();
  try {
    if (git('rev-parse', '--is-shallow-repository').trim() !== 'false') return dates;
    const log = git('log', '--no-merges', '--format=%ct', '--name-only', '--',
      docs, landing, 'site/src/contracts.json', 'site/src/download-versions.json');
    let date;
    for (const line of log.split(/\r?\n/)) {
      if (/^\d+$/.test(line)) date = new Date(Number(line) * 1000).toISOString();
      else if (line && !dates.has(line)) dates.set(line, date);
    }
  } catch (error) {
    if (process.env.CI) throw error;
    console.warn('Git history unavailable, omitting sitemap dates.');
  }
  return dates;
}

let dates;
export function sitemapEntry(item) {
  const path = new URL(item.url).pathname;
  const slug = path === '/' ? 'index' : path.slice(1).replace(/\/$/, '');
  dates ??= history();
  const sources = [docs + slug + '.md', docs + slug + '.mdx'];
  if (slug === 'index') sources.push(landing + 'Landing.astro', landing + 'installation.ts',
    landing + 'Installer.tsx', 'site/src/download-versions.json');
  if (slug === 'changelog') sources.push(...['ui', 'cli', 'site'].map(id => docs + 'changelog/' + id + '.md'));
  if (slug === 'cli/commands' || slug === 'developer/sdk') sources.push('site/src/contracts.json');
  const lastmod = sources.map(file => dates.get(file)).filter(Boolean).sort().at(-1);
  return lastmod ? { ...item, lastmod } : item;
}
