// Reports the supply-chain risks in a change to the app's dependencies. The
// `dependency-updates` workflow runs it before it lets any package's install script run,
// and pastes the report into each PR it opens, so a reviewer can see the risks without
// reading the `yarn.lock` diff line by line.
//
// It compares the lockfile against a base git ref and, for every package version the
// change introduces, looks the version up in the public npm registry. It never installs or
// runs package code, so it is safe to run on a lockfile nobody has reviewed. It flags:
//
// - blocking: a package resolved from outside the npm registry, a download URL that is not
//   the registry's URL for the package's name and version, a missing integrity hash, an
//   integrity hash that does not match the registry's or cannot be compared with it, a
//   version the registry does not have, a replaced version the registry no longer has, or
//   a registry lookup that fails. Also a lockfile that does not describe what yarn would
//   install: a dependency with no lockfile entry, an entry listed under the names of two
//   packages, or a line that is not in the form yarn writes. Any of these makes the
//   script exit with status 1.
// - high: a release under 7 days old, an install script that was added or changed, a new
//   package name, a dropped npm provenance attestation, a package that was published from
//   CI and is now published by hand, a dependency added to package.json, and a direct
//   dependency that moves to another major, up or down. Below 1.0.0 a minor counts as a
//   major, and below 0.1.0 a patch does, as in semver.
// - medium: a release under 14 days old, a new publisher, new maintainers, and a download
//   URL or hash that changed while the version stayed the same.
// - info: a major jump of a transitive package, and a deprecated version.
//
// Malicious releases are usually found and pulled within days, and usually run their
// payload from an install script, which is why age and install scripts rank high.
//
// Usage, from the repository root:
//   node .github/dependency-updates/dep-risk-report.mjs --base <git-ref>
//     --lockfile app/yarn.lock [--head <git-ref>] [--format md|json] [--recent-days 7]
//     [--watch-days 14] [--now <ISO date>]
//
// Without `--head` it reads the lockfile in the working tree. `--now` measures release ages
// from another date, for replaying an old change. Exit status 2 means the script could
// not run, for example because the base ref does not exist.
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';

/** The registry every package is looked up in. */
const REGISTRY = 'https://registry.npmjs.org';
/** The hosts a lockfile entry may be downloaded from. Both serve the npm registry. */
const ALLOWED_HOSTS = new Set(['registry.yarnpkg.com', 'registry.npmjs.org']);
/** The lifecycle scripts that npm and yarn run when a package is installed. */
const INSTALL_HOOKS = ['preinstall', 'install', 'postinstall'];
/** One day in milliseconds. */
const DAY = 24 * 60 * 60 * 1000;
/** The order flags are listed in, most severe first. */
const SEVERITY_ORDER = { blocking: 0, high: 1, medium: 2, info: 3 };

/**
 * Reads the command-line options, filling in the defaults.
 * @param {string[]} argv the arguments after the script path
 */
function parseArgs(argv) {
  const opts = { lockfile: 'yarn.lock', format: 'md', recentDays: 7, watchDays: 14 };
  for (let i = 0; i < argv.length; i += 2) {
    const [key, val] = [argv[i], argv[i + 1]];
    if (key === '--base') opts.base = val;
    else if (key === '--head') opts.head = val;
    else if (key === '--now') opts.now = Date.parse(val);
    else if (key === '--lockfile') opts.lockfile = val;
    else if (key === '--format') opts.format = val;
    else if (key === '--recent-days') opts.recentDays = Number(val);
    else if (key === '--watch-days') opts.watchDays = Number(val);
    else throw new Error(`unknown argument ${key}`);
  }
  if (!opts.base) throw new Error('--base <git-ref> is required');
  if (Number.isNaN(opts.now)) throw new Error('--now must be an ISO date');
  if (!(opts.recentDays >= 0) || !(opts.watchDays >= 0)) {
    throw new Error('--recent-days and --watch-days must be numbers of days');
  }
  return opts;
}

/**
 * Returns the package name from one lockfile spec such as `"@scope/name@^1.2.0"`. For an
 * alias such as `string-width-cjs@npm:string-width@^4.2.0`, it returns the real package.
 * @param {string} spec
 */
function specName(spec) {
  let name = spec.trim().replace(/^"|"$/g, '');
  const alias = name.indexOf('@npm:');
  if (alias > 0) name = name.slice(alias + 5);
  const at = name.lastIndexOf('@');
  return at > 0 ? name.slice(0, at) : name;
}

/** One spec in a lockfile header or one value: quoted, or a bare word. */
const WORD = '(?:"[^"]*"|[^\\s",:]+)';
/** A lockfile header: the specs that share an entry, such as `a@^1.0.0, a@^1.2.0:`. */
const HEADER_LINE = new RegExp(`^${WORD}(?:, ${WORD})*:$`);
/** One dependency of a lockfile entry: its name, then the range the entry asks for. */
const DEP_LINE = new RegExp(`^ {4}(${WORD}) (${WORD})$`);

/**
 * Parses a yarn v1 lockfile into one entry per block, each with the package name, the
 * specs that resolve to it, its version, resolved URL, integrity hash, and the specs it
 * depends on.
 *
 * It accepts only the lines yarn itself writes. Yarn reads more than that, such as
 * `resolved: "<url>"`, escaped characters, and a field given twice, where the last one
 * wins. A line this parser skipped could therefore change what yarn installs, so every
 * other line is kept in the entry's `unparsed` list, and the report blocks on it.
 * @param {string} text
 */
function parseLockfile(text) {
  const entries = [];
  const unquote = word => word.replace(/^"|"$/g, '');
  let cur;
  let inDeps = false;
  for (const line of text.split('\n')) {
    if (!line.trim() || line.startsWith('#')) continue;
    const header = !line.startsWith(' ');
    if (header || !cur) {
      cur = { name: '(unknown)', specs: [], deps: [], unparsed: [] };
      entries.push(cur);
      inDeps = false;
    }
    const field =
      line.match(/^ {2}(version|resolved) "([^"]*)"$/) ??
      line.match(/^ {2}(integrity) (\S+(?: \S+)*)$/);
    const dep = inDeps && line.match(DEP_LINE);
    if (/[\\\r]/.test(line)) {
      // Yarn decodes a backslash escape and takes a carriage return for a line break.
      cur.unparsed.push(line);
    } else if (header && HEADER_LINE.test(line)) {
      cur.specs = line.slice(0, -1).match(new RegExp(WORD, 'g')).map(unquote);
      cur.name = specName(cur.specs[0]);
    } else if (field && !(field[1] in cur)) {
      cur[field[1]] = field[2];
      inDeps = false;
    } else if (/^ {2}(dependencies|optionalDependencies):$/.test(line)) {
      inDeps = true;
    } else if (dep) {
      cur.deps.push(`${unquote(dep[1])}@${unquote(dep[2])}`);
    } else {
      cur.unparsed.push(line);
    }
  }
  return entries;
}

/**
 * Returns the range the project asks for directly, by dependency name.
 * @param {string} pkgText the contents of the package.json next to the lockfile
 */
function directRanges(pkgText) {
  const pkg = JSON.parse(pkgText);
  const fields = ['dependencies', 'devDependencies', 'optionalDependencies'];
  return new Map(fields.flatMap(field => Object.entries(pkg[field] ?? {})));
}

/**
 * Returns the lockfile entry each spec, such as `name@^1.2.0`, resolves to.
 * @param {object[]} entries the parsed lockfile
 */
function specIndex(entries) {
  return new Map(entries.flatMap(entry => entry.specs.map(spec => [spec, entry])));
}

/**
 * Returns the lockfile entry each direct dependency resolves to, by dependency name. A
 * dependency with no matching entry, such as a git or file dependency, is left out.
 * @param {Map<string, object>} bySpec the lockfile's entries by spec
 * @param {Map<string, string>} ranges the direct dependencies and their ranges
 */
function resolveDirect(bySpec, ranges) {
  const resolved = new Map();
  for (const [name, range] of ranges) {
    const entry = bySpec.get(`${name}@${range}`);
    if (entry) resolved.set(name, entry);
  }
  return resolved;
}

/**
 * Returns the places where the lockfile does not describe what yarn would install, each
 * as a report row with one blocking flag. Yarn fetches a dependency that has no lockfile
 * entry from the registry while it installs, and it installs an entry under every name
 * its header lists. Either one puts a package in `node_modules` that the rest of this
 * report never looked up.
 *
 * A dependency is matched by its exact spec, which is how yarn looks it up. That holds
 * for a version that `resolutions` forces and for an `npm:` alias too, because yarn
 * records every spec that asked for an entry in that entry's header.
 * @param {object[]} entries the parsed lockfile
 * @param {Map<string, object>} bySpec the lockfile's entries by spec
 * @param {Map<string, string>} ranges the direct dependencies and their ranges
 */
function lockfileProblems(entries, bySpec, ranges) {
  const rows = [];
  const block = (name, kind, detail) =>
    rows.push({ name, flags: [['blocking', kind, detail]] });

  // Each spec a dependency names, with who asked for it.
  const wanted = new Map();
  const want = (spec, by) => wanted.set(spec, [...(wanted.get(spec) ?? []), by]);
  for (const [name, range] of ranges) want(`${name}@${range}`, 'package.json');
  for (const entry of entries) {
    // An entry with no version cannot be looked up in the registry.
    if (!entry.version) block(entry.name, 'lockfile source', 'no version');
    for (const line of entry.unparsed) {
      block(entry.name, 'lockfile line not understood', line.trim());
    }
    // An alias counts as the package it points to, so `a@npm:b@^1` and `b@^1` may share
    // an entry, but `a@^1` and `b@^1` may not.
    if (new Set(entry.specs.map(specName)).size > 1) {
      const detail = `one entry is listed as ${entry.specs.join(', ')}`;
      block(entry.name, 'lockfile entry for several packages', detail);
    }
    for (const spec of entry.deps) want(spec, `${entry.name}@${entry.version}`);
  }
  for (const [spec, askedBy] of wanted) {
    if (bySpec.has(spec)) continue;
    const detail = `${spec} is asked for by ${askedBy.slice(0, 5).join(', ')}`;
    block(specName(spec), 'dependency without a lockfile entry', detail);
  }
  return rows;
}

/**
 * Returns `name@version` for a lockfile entry.
 * @param {{ name: string, version: string }} entry
 */
function versionKey(entry) {
  return `${entry.name}@${entry.version}`;
}

/**
 * Returns the download URL and hash of a lockfile entry as one string, so two entries can
 * be compared for where their package comes from.
 * @param {{ resolved?: string, integrity?: string }} entry
 */
function sourceKey(entry) {
  return `${entry.resolved}|${entry.integrity}`;
}

/**
 * Compares two versions by major, minor, and patch. Prerelease tags are ignored, which is
 * close enough for picking the version an update replaced.
 * @param {string} a
 * @param {string} b
 */
function cmpSemver(a, b) {
  const pa = a.split(/[.+-]/).map(Number);
  const pb = b.split(/[.+-]/).map(Number);
  for (let i = 0; i < 3; i++) {
    const [x, y] = [pa[i] || 0, pb[i] || 0];
    if (x !== y) return x > y ? 1 : -1;
  }
  return 0;
}

/**
 * Picks the base version a new version most likely replaced: the highest lower version, or
 * the lowest version when every base version is higher, as in a downgrade.
 * @param {Set<string>} baseVersions the versions of the same package in the base lockfile
 * @param {string} version
 */
function previousVersion(baseVersions, version) {
  const sorted = [...baseVersions].sort(cmpSemver);
  const lower = sorted.filter(v => cmpSemver(v, version) < 0);
  return lower.length ? lower[lower.length - 1] : sorted[0];
}

/**
 * Whether moving from `prev` to `next` crosses a breaking boundary by semver's rules, in
 * either direction: another major, or below 1.0.0 another minor, or below 0.1.0 another
 * patch.
 * @param {string} prev
 * @param {string} next
 */
function isBreakingBump(prev, next) {
  const [a, b] = [prev, next].map(v => v.split(/[.+-]/).map(part => Number(part) || 0));
  if (b[0] !== a[0]) return true;
  if (b[0] > 0) return false;
  if (b[1] !== a[1]) return true;
  return b[1] === 0 && b[2] !== a[2];
}

/** Registry documents by package name, so each package is fetched once. */
const packuments = new Map();

/**
 * Fetches a package's full registry document, which holds every version's manifest and
 * publish time.
 * @param {string} name
 */
async function fetchPackument(name) {
  const res = await fetch(`${REGISTRY}/${name.replace('/', '%2F')}`);
  if (!res.ok) throw new Error(`registry returned ${res.status} for ${name}`);
  return res.json();
}

/**
 * Returns the pending or finished fetch of a package's registry document.
 * @param {string} name
 */
function packument(name) {
  if (!packuments.has(name)) packuments.set(name, fetchPackument(name));
  return packuments.get(name);
}

/**
 * Maps `items` through the async `fn`, running at most `limit` calls at a time so the
 * registry is not flooded.
 * @param {unknown[]} items
 * @param {number} limit
 * @param {(item: any) => Promise<any>} fn
 */
async function mapLimit(items, limit, fn) {
  const out = new Array(items.length);
  let next = 0;
  const worker = async () => {
    while (next < items.length) {
      const i = next++;
      out[i] = await fn(items[i]);
    }
  };
  await Promise.all(Array.from({ length: limit }, worker));
  return out;
}

/**
 * Returns the install scripts a version runs, by hook name.
 * @param {object | undefined} manifest the version's registry manifest
 */
function installHooks(manifest) {
  const hooks = {};
  for (const hook of INSTALL_HOOKS) {
    if (manifest?.scripts?.[hook]) hooks[hook] = manifest.scripts[hook];
  }
  // A package with a binding.gyp file runs node-gyp on install even without a script.
  if (manifest?.gypfile && !hooks.install) hooks.install = '(implicit node-gyp rebuild)';
  return hooks;
}

/**
 * Returns the sorted npm usernames of a version's maintainers.
 * @param {object | undefined} manifest
 */
function maintainerNames(manifest) {
  return (manifest?.maintainers ?? []).map(m => m.name ?? m).sort();
}

/**
 * Whether the version has an npm provenance attestation, which ties the tarball to the
 * public CI run that built it.
 * @param {object | undefined} manifest
 */
function hasProvenance(manifest) {
  return Boolean(manifest?.dist?.attestations);
}

/**
 * Whether the version was published from CI. npm records a trusted (OIDC) publish as
 * published by "GitHub Actions".
 * @param {object | undefined} manifest
 */
function trustedPublish(manifest) {
  return manifest?._npmUser?.name === 'GitHub Actions' || hasProvenance(manifest);
}

/**
 * Returns the problems with where a lockfile entry is downloaded from.
 * @param {{ name: string, version: string, resolved?: string, integrity?: string }} entry
 */
function checkSource(entry) {
  const problems = [];
  if (!entry.integrity) problems.push('no integrity hash');
  if (!entry.resolved) {
    problems.push('no resolved URL (git, file or link dependency)');
    return problems;
  }
  let url;
  try {
    url = new URL(entry.resolved);
  } catch {
    problems.push(`unparseable resolved URL ${entry.resolved}`);
    return problems;
  }
  // `host` includes a port when the URL names one, so a registry host on another port is
  // not taken for the registry.
  if (url.protocol !== 'https:' || !ALLOWED_HOSTS.has(url.host)) {
    problems.push(`resolved from ${url.protocol}//${url.host}, not the npm registry`);
  }
  // The registry serves each version at one path. Matching only the file name would
  // accept another package's tarball that happens to share it.
  const tarball = `${entry.name.split('/').pop()}-${entry.version}.tgz`;
  if (url.pathname !== `/${entry.name}/-/${tarball}`) {
    problems.push(`resolved tarball does not match ${entry.name}@${entry.version}`);
  }
  return problems;
}

/**
 * Compares a lockfile entry's integrity hash with the registry's hashes for that version,
 * and returns the problem if they differ or share no algorithm.
 * @param {string} integrity the entry's integrity field
 * @param {{ integrity?: string, shasum?: string } | undefined} dist the registry's record
 *   of the version's tarball
 */
function integrityProblem(integrity, dist) {
  let compared = false;
  for (const hash of integrity.split(/\s+/).filter(Boolean)) {
    let matches;
    if (hash.startsWith('sha512-') && dist?.integrity?.startsWith('sha512-')) {
      matches = hash === dist.integrity;
    } else if (hash.startsWith('sha1-') && dist?.shasum) {
      // The registry lists the sha1 hash in hex, the lockfile in base64.
      matches = Buffer.from(hash.slice(5), 'base64').toString('hex') === dist.shasum;
    } else {
      continue;
    }
    if (!matches) return 'lockfile integrity does not match the registry';
    compared = true;
  }
  return compared ? undefined : 'lockfile integrity cannot be compared with the registry';
}

/**
 * Looks one new lockfile entry up in the registry and returns what changed and every flag
 * it raises, each as `[severity, kind, detail]`.
 * @param {object} entry the lockfile entry
 * @param {string | undefined} prev the base version it replaced, which is its own version
 *   when only its source changed
 * @param {{ isNewName: boolean, isNewDirect: boolean, isDirect: boolean,
 *   parents: string[], sourceChanged: boolean }} ctx
 * @param {object} opts the command-line options
 * @param {number} now the time release ages are measured from
 */
async function analyze(entry, prev, ctx, opts, now) {
  const flags = [];
  const blocking = checkSource(entry);
  const info = {
    name: entry.name,
    from: prev,
    to: entry.version,
    direct: ctx.isDirect,
    sourceChanged: ctx.sourceChanged,
  };

  if (ctx.isNewDirect) {
    flags.push(['high', 'new direct dependency', 'added to package.json']);
  } else if (ctx.isNewName) {
    const via = ctx.parents.length
      ? `pulled in by ${ctx.parents.join(', ')}`
      : 'no parent found in the lockfile';
    flags.push(['high', 'new transitive package', via]);
  }

  let doc;
  try {
    doc = await packument(entry.name);
  } catch (error) {
    blocking.push(error.message);
  }
  const manifest = doc?.versions?.[entry.version];
  const prevManifest = prev ? doc?.versions?.[prev] : undefined;
  if (doc && !manifest) blocking.push('version not found in the npm registry');
  if (doc && prev && prev !== entry.version && !prevManifest) {
    // npm removes a release it finds to be malicious, so this is what replacing one looks
    // like. Nothing below can compare the new version with it, and a person should.
    const detail = `${prev} is not in the npm registry, so ${entry.version} was not compared with it`;
    flags.push(['blocking', 'replaced version missing from the registry', detail]);
  }

  // This needs only the two versions, so it does not depend on the registry lookup.
  if (prev) {
    const detail = `${prev} → ${entry.version}`;
    if (ctx.isDirect && isBreakingBump(prev, entry.version)) {
      flags.push(['high', 'major bump of a direct dependency', detail]);
    } else if (Number(entry.version.split('.')[0]) > Number(prev.split('.')[0])) {
      flags.push(['info', 'transitive major jump', detail]);
    }
  }

  if (manifest) {
    const problem = entry.integrity && integrityProblem(entry.integrity, manifest.dist);
    if (problem) blocking.push(problem);
    if (ctx.sourceChanged) {
      const detail = 'download URL or hash differs from the base lockfile';
      flags.push(['medium', 'lockfile source changed', detail]);
    }

    const published = doc.time?.[entry.version];
    info.published = published ? published.slice(0, 10) : 'unknown';
    if (published) {
      const ageDays = Math.floor((now - Date.parse(published)) / DAY);
      const detail = `published ${ageDays}d ago (${info.published})`;
      if (ageDays < opts.recentDays) flags.push(['high', 'very recent release', detail]);
      else if (ageDays < opts.watchDays) flags.push(['medium', 'recent release', detail]);
    }

    const hooks = installHooks(manifest);
    const prevHooks = installHooks(prevManifest);
    info.installScripts = Object.keys(hooks);
    for (const [hook, cmd] of Object.entries(hooks)) {
      if (!(hook in prevHooks)) {
        flags.push(['high', 'install script added', `${hook}: ${cmd}`]);
      } else if (prevHooks[hook] !== cmd) {
        const detail = `${hook}: ${prevHooks[hook]} → ${cmd}`;
        flags.push(['high', 'install script changed', detail]);
      }
    }

    if (prevManifest) {
      const pub = manifest._npmUser?.name;
      const prevPub = prevManifest._npmUser?.name;
      if (trustedPublish(prevManifest) && !trustedPublish(manifest)) {
        // A package that publishes from CI suddenly being published by hand is what a
        // stolen npm token looks like.
        const detail = `${prev} was published from CI, ${entry.version} by ${
          pub ?? 'unknown'
        }`;
        flags.push(['high', 'trusted publishing dropped', detail]);
      } else if (pub && prevPub && pub !== prevPub && !trustedPublish(manifest)) {
        flags.push(['medium', 'publisher changed', `${prevPub} → ${pub}`]);
      }
      const prevMaintainers = maintainerNames(prevManifest);
      const added = maintainerNames(manifest).filter(m => !prevMaintainers.includes(m));
      if (added.length) flags.push(['medium', 'maintainers added', added.join(', ')]);
      if (hasProvenance(prevManifest) && !hasProvenance(manifest)) {
        const detail = `${prev} had an npm provenance attestation, ${entry.version} does not`;
        flags.push(['high', 'provenance dropped', detail]);
      }
    }

    if (manifest.deprecated)
      flags.push(['info', 'deprecated', String(manifest.deprecated)]);
  }

  for (const problem of blocking) flags.unshift(['blocking', 'lockfile source', problem]);
  return { ...info, flags };
}

/**
 * Describes a row's version change for the report, such as `1.2.0 → 1.3.0`. A row from
 * `lockfileProblems` has no version change.
 * @param {object} result one report row
 */
function changeLabel(result) {
  if (!result.to) return 'lockfile';
  if (result.from && result.from !== result.to) return `${result.from} → ${result.to}`;
  return result.sourceChanged ? `${result.to} (source changed)` : `(new) ${result.to}`;
}

/**
 * Keeps a value from breaking the markdown table it goes into. Registry fields such as
 * script commands are written by package authors, so pipes and newlines are escaped and
 * long values cut short. Other markdown in the value still renders.
 * @param {unknown} value
 */
function cell(value) {
  return String(value ?? '')
    .replace(/\|/g, '\\|')
    .replace(/[\r\n]+/g, ' ')
    .slice(0, 200);
}

/**
 * Renders the report as markdown: the flags table, then every version change in a
 * collapsed table.
 * @param {object[]} results the rows returned by `analyze` and `lockfileProblems`
 * @param {number} removed how many package versions the change removed
 * @param {object} opts the command-line options
 */
function toMarkdown(results, removed, opts) {
  const changes = results.filter(r => r.to);
  const flagged = results
    .flatMap(r => r.flags.map(([sev, kind, detail]) => ({ sev, kind, detail, r })))
    .sort(
      (a, b) =>
        SEVERITY_ORDER[a.sev] - SEVERITY_ORDER[b.sev] || a.r.name.localeCompare(b.r.name),
    );
  const lines = [
    '### Risk flags',
    '',
    `Generated by \`dep-risk-report\` from the \`${opts.lockfile}\` diff against ` +
      `\`${opts.base}\`. ${changes.length} changed package versions, ${removed} removed, ` +
      `${flagged.length} flags. "Very recent" is under ${opts.recentDays} days old, ` +
      `"recent" is under ${opts.watchDays}.` +
      // A reviewer has to be able to see that the ages were not measured from today.
      (opts.now ? ` Ages are measured from ${new Date(opts.now).toISOString()}.` : ''),
    '',
  ];
  if (!flagged.length) {
    lines.push('No risk flags.');
  } else {
    lines.push('| Severity | Package | Change | Flag | Detail |');
    lines.push('| --- | --- | --- | --- | --- |');
    for (const f of flagged) {
      const row = [f.sev, `\`${cell(f.r.name)}\``, cell(changeLabel(f.r)), f.kind];
      lines.push(`| ${row.join(' | ')} | ${cell(f.detail)} |`);
    }
  }
  if (!changes.length) return lines.join('\n');
  lines.push('', '<details><summary>All package version changes</summary>', '');
  lines.push('| Package | Change | Direct | Published | Install scripts |');
  lines.push('| --- | --- | --- | --- | --- |');
  for (const r of changes.sort((a, b) => a.name.localeCompare(b.name))) {
    const scripts = r.installScripts?.length ? r.installScripts.join(', ') : 'none';
    const row = [`\`${cell(r.name)}\``, cell(changeLabel(r)), r.direct ? 'yes' : 'no'];
    lines.push(`| ${row.join(' | ')} | ${r.published ?? 'unknown'} | ${scripts} |`);
  }
  lines.push('', '</details>');
  return lines.join('\n');
}

/** Builds the report and exits with status 1 when it found a blocking problem. */
async function main() {
  const opts = parseArgs(process.argv.slice(2));
  const show = (ref, path) =>
    execFileSync('git', ['show', `${ref}:${path}`], {
      encoding: 'utf8',
      maxBuffer: 256 * 1024 * 1024,
    });
  const read = path => (opts.head ? show(opts.head, path) : readFileSync(path, 'utf8'));
  const pkgPath = opts.lockfile.replace(/yarn\.lock$/, 'package.json');
  const parsed = parseLockfile(read(opts.lockfile));
  const head = parsed.filter(entry => entry.version);
  const base = parseLockfile(show(opts.base, opts.lockfile)).filter(e => e.version);
  const headBySpec = specIndex(head);
  const ranges = directRanges(read(pkgPath));
  const baseRanges = directRanges(show(opts.base, pkgPath));
  const headDirect = resolveDirect(headBySpec, ranges);
  const baseDirect = resolveDirect(specIndex(base), baseRanges);
  const directKeys = new Set([...headDirect.values()].map(versionKey));
  // A direct dependency with no matching lockfile entry is matched by its package name
  // instead, so that none of its versions is taken for a transitive one.
  const unresolved = new Set(
    [...ranges]
      .filter(([name]) => !headDirect.has(name))
      .map(([name, range]) => specName(`${name}@${range}`)),
  );
  // The packages that package.json did not ask for before, whatever the lockfile held.
  // They are compared by the real package name, so an alias that now points at another
  // package counts as new.
  const directNames = deps =>
    [...deps].map(([name, range]) => specName(`${name}@${range}`));
  const baseNames = new Set(directNames(baseRanges));
  const addedDirect = new Set(directNames(ranges).filter(name => !baseNames.has(name)));

  const baseVersions = new Map();
  for (const entry of base) {
    if (!baseVersions.has(entry.name)) baseVersions.set(entry.name, new Set());
    baseVersions.get(entry.name).add(entry.version);
  }
  const headKeys = new Set(head.map(versionKey));
  const removed = new Set(base.map(versionKey).filter(key => !headKeys.has(key))).size;

  // Check every new name@version, and every entry whose download URL or hash changed even
  // though its version did not, since that is how a tampered lockfile would look. The
  // base's sources are looked up by name@version, not by the entry's header line, because
  // the header changes whenever a parent asks for a different range.
  const baseSources = new Map();
  for (const entry of base) {
    const key = versionKey(entry);
    if (!baseSources.has(key)) baseSources.set(key, new Set());
    baseSources.get(key).add(sourceKey(entry));
  }
  // Two head entries can share a version and still download from different places, so
  // each distinct source is checked.
  const todo = new Map();
  for (const entry of head) {
    const source = sourceKey(entry);
    if (!baseSources.get(versionKey(entry))?.has(source)) {
      todo.set(`${versionKey(entry)}|${source}`, entry);
    }
  }

  // A direct dependency can be added at, or move to, a version that another package
  // already brought into the lockfile. That adds no new version, so it is added here,
  // with the version the project used before when there was one.
  const directFrom = new Map();
  for (const [name, entry] of headDirect) {
    const before = baseDirect.get(name);
    // An alias can keep its name and point at another package. That package has no
    // version from before, and is checked even when the lockfile already had it.
    const swapped = before && before.name !== entry.name;
    const moved = swapped || (before && before.version !== entry.version);
    if (baseRanges.has(name) && !moved) continue;
    if (before && !swapped) directFrom.set(versionKey(entry), before.version);
    const key = `${versionKey(entry)}|${sourceKey(entry)}`;
    if (!todo.has(key)) todo.set(key, entry);
  }

  // A parent names an aliased package by its alias, so each dependency is followed to
  // the entry it resolves to before the parent is recorded under the real name.
  const parentsOf = new Map();
  for (const entry of head) {
    for (const spec of entry.deps) {
      const child = headBySpec.get(spec);
      if (!child) continue;
      if (!parentsOf.has(child.name)) parentsOf.set(child.name, new Set());
      parentsOf.get(child.name).add(versionKey(entry));
    }
  }

  const now = opts.now ?? Date.now();
  const results = await mapLimit([...todo.values()], 8, entry => {
    const prevSet = baseVersions.get(entry.name);
    const key = versionKey(entry);
    const sourceChanged =
      baseSources.has(key) && !baseSources.get(key).has(sourceKey(entry));
    // A version the base already had is compared with itself, so that only a change of
    // its source is reported.
    let prev = directFrom.get(key);
    if (!prev && baseSources.has(key)) prev = entry.version;
    else if (!prev && prevSet) prev = previousVersion(prevSet, entry.version);
    const isDirect = directKeys.has(key) || unresolved.has(entry.name);
    const ctx = {
      isNewName: !prevSet,
      isNewDirect: isDirect && addedDirect.has(entry.name),
      isDirect,
      parents: [...(parentsOf.get(entry.name) ?? [])].slice(0, 5),
      sourceChanged,
    };
    return analyze(entry, prev, ctx, opts, now);
  });
  results.push(...lockfileProblems(parsed, specIndex(parsed), ranges));

  const output =
    opts.format === 'json'
      ? JSON.stringify(
          { base: opts.base, lockfile: opts.lockfile, removed, results },
          null,
          2,
        )
      : toMarkdown(results, removed, opts);
  process.stdout.write(`${output}\n`);
  const blocking = results.some(r => r.flags.some(([sev]) => sev === 'blocking'));
  process.exitCode = blocking ? 1 : 0;
}

try {
  await main();
} catch (error) {
  process.stderr.write(`dep-risk-report: ${error.message}\n`);
  process.exitCode = 2;
}
