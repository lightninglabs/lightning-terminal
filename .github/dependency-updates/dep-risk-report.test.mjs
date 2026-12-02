// Tests for the risk report. They run the script as a command against small lockfiles and
// a fake registry, so they never reach the network. Run them from the repository root:
//   node --test .github/dependency-updates/dep-risk-report.test.mjs
import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { after, before, describe, it } from 'node:test';
import { fileURLToPath, pathToFileURL } from 'node:url';

const SCRIPT = fileURLToPath(new URL('dep-risk-report.mjs', import.meta.url));

/**
 * The hash the fake registry and the lockfiles both give a version's tarball.
 * @param {{ name: string, version: string }} pkg
 */
const integrity = pkg =>
  `sha512-${createHash('sha512').update(`${pkg.name}@${pkg.version}`).digest('base64')}`;

/**
 * Renders one yarn v1 lockfile entry.
 * @param {{ name: string, version: string, specs: string[],
 *   deps?: Record<string, string> }} pkg a package version, the lockfile specs that
 *   resolve to it, and the dependencies its entry lists
 */
const lockEntry = pkg => {
  const file = `${pkg.name.split('/').pop()}-${pkg.version}.tgz`;
  const deps = Object.entries(pkg.deps ?? {}).map(([dep, range]) => `    ${dep} "${range}"`);
  return [
    `${pkg.specs.map(spec => `"${spec}"`).join(', ')}:`,
    `  version "${pkg.version}"`,
    `  resolved "https://registry.yarnpkg.com/${pkg.name}/-/${file}#0"`,
    `  integrity ${integrity(pkg)}`,
    ...(deps.length ? ['  dependencies:', ...deps] : []),
    '',
  ].join('\n');
};

/**
 * Renders a lockfile.
 * @param {object[]} pkgs the entries, as `lockEntry` takes them
 */
const lockfile = pkgs => pkgs.map(lockEntry).join('\n');

/**
 * Renders a package.json with the given dependencies and resolutions.
 * @param {Record<string, string>} dependencies
 * @param {Record<string, string>} resolutions
 */
const manifest = (dependencies, resolutions = {}) =>
  JSON.stringify({ name: 'app', dependencies, resolutions });

const CHALK_4 = { name: 'chalk', version: '4.1.2', specs: ['chalk@^4.1.2'] };
const CHALK_5 = { name: 'chalk', version: '5.6.0', specs: ['chalk@^5.6.0'] };
const DEBUG = {
  name: 'debug',
  version: '4.3.4',
  specs: ['debug@^4.3.4'],
  deps: { ms: '2.1.2' },
};
const LODASH = { name: 'lodash', version: '4.17.21', specs: ['lodash@^4.17.0'] };
const LODASH_ES = { name: 'lodash-es', version: '4.17.21', specs: ['lodash-es@^4.17.0'] };
const MS = { name: 'ms', version: '2.1.2', specs: ['ms@2.1.2'] };
const MS_FORCED = { name: 'ms', version: '2.1.3', specs: ['ms@2.1.2', 'ms@2.1.3'] };
const WIDTH = { name: 'string-width', version: '4.2.3', specs: ['string-width@^4.2.0'] };
const WIDTH_ALIAS = { ...WIDTH, specs: ['string-width-cjs@npm:string-width@^4.2.0'] };

/** Every version the fake registry knows. `chalk@5.6.1` is left out on purpose. */
const REGISTRY = [CHALK_4, CHALK_5, DEBUG, LODASH, LODASH_ES, MS, MS_FORCED, WIDTH];

describe('dep-risk-report', () => {
  let dir;
  // Git sets `GIT_DIR` when it runs a command itself, as `git rebase --exec` does. Left in
  // place, it would point the git calls below at the developer's repository.
  const env = Object.fromEntries(
    Object.entries(process.env).filter(([key]) => !key.startsWith('GIT_')),
  );

  /**
   * Runs the report on a change from `base` to `head` and returns its exit status and its
   * flags as `package: flag` strings.
   * @param {[string, string]} base a package.json and a lockfile
   * @param {[string, string]} head a package.json and a lockfile
   */
  const report = (base, head) => {
    const git = (...args) =>
      execFileSync('git', args, { cwd: dir, env, encoding: 'utf8' }).trim();
    const write = ([pkg, lock]) => {
      writeFileSync(join(dir, 'app', 'package.json'), pkg);
      writeFileSync(join(dir, 'app', 'yarn.lock'), lock);
    };
    // The report reads the base from git. A tree is enough, so nothing is committed.
    write(base);
    git('add', 'app/package.json', 'app/yarn.lock');
    const tree = git('write-tree');
    write(head);
    const registry = pathToFileURL(join(dir, 'registry.mjs')).href;
    const args = ['--base', tree, '--lockfile', 'app/yarn.lock', '--format', 'json'];
    const { status, stdout } = spawnSync(
      process.execPath,
      ['--import', registry, SCRIPT, ...args],
      { cwd: dir, env, encoding: 'utf8' },
    );
    const results = stdout ? JSON.parse(stdout).results : [];
    const flags = results.flatMap(row => row.flags.map(flag => `${row.name}: ${flag[1]}`));
    return { status, flags: flags.sort() };
  };

  before(() => {
    dir = mkdtempSync(join(tmpdir(), 'dep-risk-report-'));
    mkdirSync(join(dir, 'app'));
    execFileSync('git', ['init', '-q'], { cwd: dir, env });
    // The report runs with this module loaded first, so its registry lookups are answered
    // from `REGISTRY`.
    const docs = {};
    for (const pkg of REGISTRY) {
      const doc = (docs[pkg.name] ??= { versions: {}, time: {} });
      doc.versions[pkg.version] = {
        dist: { integrity: integrity(pkg) },
        _npmUser: { name: 'someone' },
        maintainers: [{ name: 'someone' }],
      };
      doc.time[pkg.version] = '2020-01-01T00:00:00.000Z';
    }
    writeFileSync(
      join(dir, 'registry.mjs'),
      `const docs = ${JSON.stringify(docs)};
      globalThis.fetch = async url => {
        const doc = docs[decodeURIComponent(new URL(url).pathname.slice(1))];
        return doc ? { ok: true, json: async () => doc } : { ok: false, status: 404 };
      };`,
    );
  });

  after(() => rmSync(dir, { recursive: true, force: true }));

  it('raises no flag when the lockfile matches package.json', () => {
    const pkg = manifest({ debug: '^4.3.4', lodash: '^4.17.0' });
    const lock = lockfile([DEBUG, LODASH, MS]);
    assert.deepEqual(report([pkg, lock], [pkg, lock]), { status: 0, flags: [] });
  });

  it('accepts a forced resolution and an alias', () => {
    const pkg = manifest(
      { debug: '^4.3.4', 'string-width-cjs': 'npm:string-width@^4.2.0' },
      { ms: '2.1.3' },
    );
    const lock = lockfile([DEBUG, MS_FORCED, WIDTH_ALIAS]);
    assert.deepEqual(report([pkg, lock], [pkg, lock]), { status: 0, flags: [] });
  });

  it('accepts an alias that shares an entry with the package it points to', () => {
    const pkg = manifest({
      'string-width': '^4.2.0',
      'string-width-cjs': 'npm:string-width@^4.2.0',
    });
    const lock = lockfile([{ ...WIDTH, specs: [...WIDTH_ALIAS.specs, ...WIDTH.specs] }]);
    assert.deepEqual(report([pkg, lock], [pkg, lock]), { status: 0, flags: [] });
  });

  it('blocks a package.json range that has no lockfile entry', () => {
    const lock = lockfile([LODASH]);
    const result = report(
      [manifest({ lodash: '^4.17.0' }), lock],
      [manifest({ lodash: '^4.18.0' }), lock],
    );
    const flags = ['lodash: dependency without a lockfile entry'];
    assert.deepEqual(result, { status: 1, flags });
  });

  it('blocks an indirect dependency that has no lockfile entry', () => {
    const pkg = manifest({ debug: '^4.3.4' });
    const result = report([pkg, lockfile([DEBUG, MS])], [pkg, lockfile([DEBUG])]);
    const flags = ['ms: dependency without a lockfile entry'];
    assert.deepEqual(result, { status: 1, flags });
  });

  it('blocks an entry that is listed under the names of two packages', () => {
    const pkg = manifest({ lodash: '^4.17.0', 'lodash-es': '^4.17.0' });
    const merged = { ...LODASH_ES, specs: [...LODASH_ES.specs, ...LODASH.specs] };
    const result = report([pkg, lockfile([LODASH_ES, LODASH])], [pkg, lockfile([merged])]);
    const flags = ['lodash-es: lockfile entry for several packages'];
    assert.deepEqual(result, { status: 1, flags });
  });

  it('blocks a lockfile line that yarn reads and yarn would not write', () => {
    const pkg = manifest({ lodash: '^4.17.0' });
    const lock = lockfile([LODASH]);
    const tampered = `${lock.trimEnd()}\n  resolved: "https://example.com/lodash.tgz"\n`;
    const result = report([pkg, lock], [pkg, tampered]);
    const flags = ['lodash: lockfile line not understood'];
    assert.deepEqual(result, { status: 1, flags });
  });

  it('blocks an entry that downloads from outside the registry', () => {
    const pkg = manifest({ lodash: '^4.17.0' });
    const lock = lockfile([LODASH]);
    const result = report(
      [pkg, lock],
      [pkg, lock.replace('registry.yarnpkg.com', 'example.com')],
    );
    const flags = ['lodash: lockfile source', 'lodash: lockfile source changed'];
    assert.deepEqual(result, { status: 1, flags });
  });

  it('flags an alias that now points at another package', () => {
    const alias = { ...LODASH, specs: ['x@npm:lodash@^4.17.0'] };
    const swapped = {
      ...LODASH_ES,
      specs: [...LODASH_ES.specs, 'x@npm:lodash-es@^4.17.0'],
    };
    const result = report(
      [manifest({ x: 'npm:lodash@^4.17.0' }), lockfile([alias, LODASH_ES])],
      [manifest({ x: 'npm:lodash-es@^4.17.0' }), lockfile([swapped])],
    );
    const flags = ['lodash-es: new direct dependency'];
    assert.deepEqual(result, { status: 0, flags });
  });

  it('flags a major bump of a direct dependency', () => {
    const result = report(
      [manifest({ chalk: '^5.6.0' }), lockfile([CHALK_5])],
      [manifest({ chalk: '^4.1.2' }), lockfile([CHALK_4])],
    );
    const flags = ['chalk: major bump of a direct dependency'];
    assert.deepEqual(result, { status: 0, flags });
  });

  it('blocks, and still flags the major bump, when npm removed the old version', () => {
    const removed = { name: 'chalk', version: '5.6.1', specs: ['chalk@^5.6.0'] };
    const result = report(
      [manifest({ chalk: '^5.6.0' }), lockfile([removed])],
      [manifest({ chalk: '^4.1.2' }), lockfile([CHALK_4])],
    );
    const flags = [
      'chalk: major bump of a direct dependency',
      'chalk: replaced version missing from the registry',
    ];
    assert.deepEqual(result, { status: 1, flags });
  });
});
