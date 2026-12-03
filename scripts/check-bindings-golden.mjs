#!/usr/bin/env node
// Gate 0: pin generator output by proto CONTENT, not by the changing HEAD commit.
// Check (default): generate, normalize volatile stamps, compare with golden.
// Update: `node scripts/check-bindings-golden.mjs --update` after human review.
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import { ROOT } from './proto-common.mjs';

const update = process.argv.includes('--update');
const protoDir = join(ROOT, 'proto');
const files = readdirSync(protoDir).filter((f) => f.endsWith('.proto')).sort();
if (files.length === 0) throw new Error('no .proto files found');

const lf = (s) => s.replace(/\r\n?/g, '\n').replace(/^\uFEFF/, '');
const hash = createHash('sha256');
for (const file of files) {
  hash.update(file, 'utf8');
  hash.update('\0', 'utf8');
  hash.update(lf(readFileSync(join(protoDir, file), 'utf8')), 'utf8');
}
const inputDigest = hash.digest('hex').slice(0, 16);
const goldenRoot = join(ROOT, 'golden', 'bindings', inputDigest);

// A fixed version prevents a local release-version injection from changing snapshots.
const env = { ...process.env, WORKSPACE_SPEC_VERSION: '0.0.0-golden' };
execFileSync(process.execPath, [join(ROOT, 'scripts', 'gen-bindings.mjs')], { cwd: ROOT, env, stdio: 'inherit' });

function normalize(path, text) {
  let s = lf(text).replace(/@ [0-9a-f]{40}|@ unknown/g, '@ <COMMIT>');
  if (path.endsWith('package.json')) {
    const pkg = JSON.parse(s);
    if (/^0\.0\.0-[0-9a-f]{8}$/.test(pkg.version)) pkg.version = '0.0.0-<COMMIT>';
    if (pkg.version === '0.0.0-golden') pkg.version = '0.0.0-<FIXED>';
    return JSON.stringify(pkg, null, 2) + '\n';
  }
  if (path.endsWith('.json')) {
    const doc = JSON.parse(s);
    if (doc && typeof doc === 'object' && 'specCommit' in doc) {
      doc.specCommit = '<COMMIT>';
      delete doc.generatedAt;
    }
    return JSON.stringify(doc, null, 2) + '\n';
  }
  // Exactly one trailing LF makes snapshots independent of JSON.stringify's no-LF output.
  return s.replace(/\n*$/, '\n');
}

const generated = [
  'gen/go/spec/spec.go', 'gen/go/spec/go.mod',
  'gen/rust/src/lib.rs', 'gen/rust/Cargo.toml',
  'gen/ts/spec.ts', 'gen/ts/package.json', 'gen/ts/tsconfig.json',
  'gen/go/spec/mcp_tools.go', 'gen/ts/mcp-tools.ts', 'gen/rust/src/mcp_tools.rs',
  'gen/go/GENERATED.manifest.json', 'gen/rust/GENERATED.manifest.json', 'gen/ts/GENERATED.manifest.json',
];
let failed = 0;
for (const file of generated) {
  const src = join(ROOT, file);
  const dst = join(goldenRoot, file);
  const actual = normalize(file, readFileSync(src, 'utf8'));
  if (update) {
    mkdirSync(dirname(dst), { recursive: true });
    writeFileSync(dst, actual);
    console.log(`[golden] update ${file}`);
    continue;
  }
  let expected;
  try { expected = readFileSync(dst, 'utf8'); } catch {
    console.error(`[golden] MISSING ${relative(ROOT, dst)} (run with --update after review)`);
    failed++;
    continue;
  }
  if (normalize(file, expected) !== actual) {
    console.error(`[golden] DRIFT ${file}`);
    failed++;
  }
}
if (update) {
  console.log(`[golden] updated proto digest ${inputDigest}`);
} else if (failed) {
  console.error(`[golden] FAILED: ${failed} mismatch(es), proto=${inputDigest}`);
  process.exit(1);
} else {
  console.log(`[golden] OK: ${generated.length} files, proto=${inputDigest}`);
}
