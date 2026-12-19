import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';
import { discover, required } from './sync-downloads.mjs';

const local = { cli: 'v1.9.5', ui: 'ui-v0.2.0-beta', docker: '0.2.0-beta' };
const deployed = { cli: 'v1.9.7', ui: 'ui-v0.2.1-beta.2', docker: '0.2.1-beta' };
const hash = data => createHash('sha256').update(data).digest('hex');

function release(tag) {
  const names = tag.startsWith('ui-v') ? required.ui : required.cli;
  const sums = names.map(name => hash(name) + '  ' + name + '\n').join('');
  const assets = [...names, 'SHA256SUMS'].map(name => ({
    name, state: 'uploaded', size: 42, digest: 'sha256:' + hash(name === 'SHA256SUMS' ? sums : name),
  }));
  return { tag_name: tag, draft: false, prerelease: tag.includes('-beta'), published_at: '2026-01-01', assets, sums };
}

function image(name, architectures = ['arm64', 'amd64']) {
  return {
    name, tag_status: 'active',
    images: architectures.map(architecture => ({
      os: 'linux', architecture, status: 'active', digest: 'sha256:' + hash(architecture),
    })),
  };
}

// Every request is resolved locally. Reject unrecognised hosts and floating URLs.
function fixtures(github = [], docker = [], more = {}) {
  return async url => {
    const { hostname, searchParams, pathname } = new URL(url);
    const first = searchParams.get('page') === '1';
    if (hostname === 'api.github.com' && pathname === '/repos/UnbalancedCat/ipgw-meta/releases') {
      if (!github) throw new Error('offline');
      const headers = first && more.github ? { link: '<https://unused.invalid>; rel="next"' } : {};
      return Response.json(first ? github : more.github, { headers });
    }
    if (hostname === 'hub.docker.com' && pathname === '/v2/namespaces/unbalancedcat/repositories/ipgw-meta/tags') {
      if (!docker) throw new Error('offline');
      return Response.json({ results: first ? docker : more.docker, next: first && more.docker ? 'ignored' : null });
    }
    const sums = [...github, ...(more.github ?? [])].find(item =>
      url === 'https://github.com/UnbalancedCat/ipgw-meta/releases/download/' + item.tag_name + '/SHA256SUMS');
    if (!sums?.sums) throw new Error('unavailable');
    return new Response(sums.sums);
  };
}

async function select(github, docker, more) {
  return discover(deployed, fixtures(github, docker, more), () => {});
}

test('the committed manifest is usable offline and the release workflows publish all required assets', async () => {
  const committed = JSON.parse(await readFile(new URL('../src/download-versions.json', import.meta.url), 'utf8'));
  assert.deepEqual(await discover(committed, fixtures()), committed);
  for (const [line, file] of [['ui', 'release-gui'], ['cli', 'release']]) {
    const workflow = await readFile(new URL('../../.github/workflows/' + file + '.yml', import.meta.url), 'utf8');
    const files = [...workflow.matchAll(/^\s+release(?:-assets)?\/([^ ]+) \\/gm)].map(match => match[1]);
    assert.deepEqual(files.sort(), [...required[line], 'SHA256SUMS'].sort());
  }
});

test('paginate, compare numeric versions and keep all channels independent', async () => {
  const result = await select([release('v1.9.9'), release('ui-v0.3.0-beta.9')], [image('beta')], {
    github: [release('ui-v0.3.0-beta.11'), release('v1.10.0')],
    docker: [image('0.2.9-beta'), image('0.2.11-beta')],
  });
  assert.deepEqual(result, { cli: 'v1.10.0', ui: 'ui-v0.3.0-beta.11', docker: '0.2.11-beta' });
});

test('stable beats beta of the same version and beta.N beats plain beta', async () => {
  const result = await select([release('ui-v0.3.0-beta.99'), release('ui-v0.3.0')], [image('0.3.0-beta.1'), image('0.3.0-beta')]);
  assert.deepEqual(result, { ...deployed, ui: 'ui-v0.3.0', docker: '0.3.0-beta.1' });
});

test('exclude drafts, CLI prereleases, malformed or development tags and unpublished entries', async () => {
  const result = await select([
    { ...release('v3.0.0'), draft: true }, { ...release('v3.0.1'), prerelease: true },
    { ...release('ui-v0.5.0-beta'), published_at: null }, release('v3.1.0-beta'),
    release('ui-v3.1.0-dev'), release('ui-v3.00.1'), release('ui-v3.1.1-beta;true'),
  ], ['latest', '3.1', '3.1.0-dev', 'sha-1234567', '3.1.1-beta/extra'].map(name => image(name)));
  assert.deepEqual(result, deployed);
});

test('skip incomplete packages, mismatched and missing checksums without suppressing a complete release', async () => {
  const missing = release('ui-v0.5.0');
  missing.assets = missing.assets.filter(asset => !asset.name.endsWith('.deb'));
  const wrong = release('ui-v0.4.0');
  wrong.assets[0].digest = 'sha256:' + hash('wrong');
  const incomplete = release('v1.11.0');
  incomplete.assets[1].state = 'new';
  const invalid = release('v1.10.0');
  invalid.sums = invalid.sums.replace(/^[^\n]*\n/, '');
  invalid.assets.at(-1).digest = 'sha256:' + hash(invalid.sums);
  const noScript = release('v1.9.8');
  noScript.assets = noScript.assets.filter(asset => asset.name !== 'install.ps1');
  const result = await select([missing, wrong, release('ui-v0.3.0'), incomplete, invalid, noScript], []);
  assert.deepEqual(result, { ...deployed, ui: 'ui-v0.3.0' });
});

test('Docker Hub requires two active Linux architectures even when GUI packages are ready', async () => {
  const otherOS = image('0.4.0');
  otherOS.images[0].os = 'windows';
  const disabled = image('0.5.0');
  disabled.images[0].status = 'inactive';
  const result = await select([release('ui-v0.5.0')], [image('0.3.0', ['amd64']), otherOS, disabled]);
  assert.deepEqual(result, { ...deployed, ui: 'ui-v0.5.0' });
});

test('outages, missing releases and older versions retain each previously deployed version', async () => {
  assert.deepEqual(await select(null, null), deployed);
  assert.deepEqual(await select([release(local.cli), release(local.ui)], [image(local.docker)]), deployed);
  const unavailable = { ...release('v1.12.0'), sums: null };
  assert.deepEqual(await select([unavailable, release('ui-v0.3.0')], null), { ...deployed, ui: 'ui-v0.3.0' });
  assert.deepEqual(await select(null, [image('0.4.0')]), { ...deployed, docker: '0.4.0' });
});

test('fail closed on invalid deployed state and retain the bootstrap version offline', async () => {
  await assert.rejects(discover({ ...deployed, ui: 'ui-v9.0.0\n' }, fixtures()), /Invalid ui version/);
  assert.deepEqual(await discover(local, fixtures()), local);
});
