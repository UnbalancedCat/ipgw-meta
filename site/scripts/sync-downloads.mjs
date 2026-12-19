import { createHash } from 'node:crypto';
import { readFile, writeFile } from 'node:fs/promises';
import { pathToFileURL } from 'node:url';

const repository = 'UnbalancedCat/ipgw-meta';
const releases = 'https://api.github.com/repos/' + repository + '/releases';
const tags = 'https://hub.docker.com/v2/namespaces/unbalancedcat/repositories/ipgw-meta/tags';
const manifest = new URL('../src/download-versions.json', import.meta.url);

export const required = {
  cli: [
    'ipgw-meta-windows-amd64.zip', 'ipgw-meta-windows-arm64.zip',
    'ipgw-meta-linux-amd64.tar.gz', 'ipgw-meta-linux-arm64.tar.gz',
    'ipgw-meta-darwin-amd64.tar.gz', 'ipgw-meta-darwin-arm64.tar.gz',
    'install.ps1', 'install.sh',
  ],
  ui: [
    'ipgw-gui-windows-amd64.zip', 'ipgw-gui-darwin-arm64.zip',
    'ipgw-gui-linux-amd64.deb', 'ipgw-gui-linux-amd64.tar.gz',
    'ipgw-web-windows-amd64.zip', 'ipgw-web-darwin-arm64.tar.gz',
    'ipgw-web-linux-amd64.tar.gz', 'ipgw-web-linux-arm64.tar.gz',
    'install-ui.ps1', 'install-ui.sh',
  ],
};

// Accept only versions supported by the installers and the public release channels.
function version(line, tag) {
  const prefix = { cli: 'v', ui: 'ui-v', docker: '' }[line];
  if (typeof tag !== 'string' || !tag.startsWith(prefix)) return;
  const parts = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-beta(?:\.(0|[1-9]\d*))?)?$/.exec(tag.slice(prefix.length));
  if (!parts || (line === 'cli' && parts[4])) return;
  const values = [Number(parts[1]), Number(parts[2]), Number(parts[3]), parts[4] ? 0 : 1, Number(parts[5] ?? -1)];
  if (values.every(Number.isSafeInteger)) return values;
}

function compare(line, a, b) {
  const left = version(line, a);
  const right = version(line, b);
  if (!left || !right) throw new Error('Invalid ' + line + ' version in download manifest');
  for (let i = 0; i < left.length; i++) {
    if (left[i] !== right[i]) return left[i] - right[i];
  }
  return 0;
}

async function list(url, request) {
  const items = [];
  const github = url === releases;
  const query = github ? '?per_page=100&page=' : '?page_size=100&page=';
  // Follow only page numbers on the original API endpoints.
  for (let page = 1; page <= 50; page++) {
    const response = await request(url + query + page);
    const data = await response.json();
    items.push(...(github ? data : data.results));
    const more = github ? response.headers.get('link')?.includes('rel="next"') : data.next;
    if (!more) return items;
  }
  throw new Error('Too many pages');
}

async function completeRelease(line, release, request) {
  const assets = new Map(release.assets.map(asset => [asset.name, asset]));
  const expected = required[line];
  for (const name of [...expected, 'SHA256SUMS']) {
    const asset = assets.get(name);
    if (asset?.state !== 'uploaded' || !(asset.size > 0)) return false;
  }
  const url = 'https://github.com/' + repository + '/releases/download/' + release.tag_name + '/SHA256SUMS';
  const sums = await (await request(url)).text();
  if (assets.get('SHA256SUMS').digest !== 'sha256:' + createHash('sha256').update(sums).digest('hex')) return false;
  const missing = new Set(expected);
  for (const entry of sums.trimEnd().split(/\r?\n/)) {
    const match = /^([0-9a-f]{64})  (\S+)$/.exec(entry);
    if (!match || !missing.delete(match[2]) || assets.get(match[2]).digest !== 'sha256:' + match[1]) return false;
  }
  return missing.size === 0;
}

function completeImage(tag) {
  return tag.tag_status === 'active' && ['amd64', 'arm64'].every(arch =>
    tag.images?.some(image => image.os === 'linux' && image.architecture === arch && image.status === 'active'
      && /^sha256:[0-9a-f]{64}$/.test(image.digest)));
}

export async function discover(previous, request, warn = console.warn) {
  const result = {};
  const lines = ['cli', 'ui', 'docker'];
  for (const line of lines) {
    if (!version(line, previous[line])) throw new Error("Invalid " + line + " version in download manifest");
    result[line] = previous[line];
  }
  const github = list(releases, request);
  const docker = list(tags, request);
  await Promise.all(lines.map(async line => {
    try {
      const isImage = line === 'docker';
      const items = await (isImage ? docker : github);
      const name = item => isImage ? item.name : item.tag_name;
      const newer = items.filter(item => {
        if (!isImage && (item.draft !== false || !item.published_at)) return false;
        if (line === 'cli' && item.prerelease !== false) return false;
        return version(line, name(item)) && compare(line, name(item), result[line]) > 0;
      });
      newer.sort((a, b) => compare(line, name(b), name(a)));
      for (const item of newer) {
        if (isImage ? completeImage(item) : await completeRelease(line, item, request)) {
          result[line] = name(item);
          return;
        }
        warn('Incomplete download for ' + line + ' ' + name(item));
      }
    } catch {
      warn('Could not verify ' + line + ' releases, keeping ' + result[line]);
    }
  }));
  return result;
}

async function request(url) {
  const response = await fetch(url, { signal: AbortSignal.timeout(15000) });
  if (!response.ok) throw new Error('HTTP ' + response.status);
  return response;
}

async function sync(previousFile) {
  const previous = JSON.parse(await readFile(previousFile || manifest, 'utf8'));
  const next = await discover(previous, request, message => console.warn('::warning::' + message));
  await writeFile(manifest, JSON.stringify(next, null, 2) + '\n');
  console.log('Selected downloads', next);
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  await sync(process.argv[2]);
}
