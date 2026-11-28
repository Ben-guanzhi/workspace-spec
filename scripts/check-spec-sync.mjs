#!/usr/bin/env node
// CI gate: migrated contracts in workspace-spec must byte-match polydb/spec
// during the two-release shim period. A one-sided edit is a red build.
import { createHash } from 'node:crypto';
import { readFileSync, existsSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = dirname(dirname(fileURLToPath(import.meta.url)));
const MIGRATED = join(ROOT, 'migrated');
const POLYDB_SPEC = join(ROOT, '..', 'polydb', 'spec');

const sha = (p) => createHash('sha256').update(readFileSync(p)).digest('hex');
const manifest = JSON.parse(readFileSync(join(MIGRATED, 'MANIFEST.json'), 'utf8'));

let drifts = 0;
for (const entry of manifest) {
  const migrated = join(MIGRATED, entry.path);
  const original = join(POLYDB_SPEC, entry.path);
  if (!existsSync(original)) {
    console.error(`[spec-sync] MISSING in polydb/spec: ${entry.path}`);
    drifts++;
    continue;
  }
  const hMig = sha(migrated);
  const hOrig = sha(original);
  if (hMig !== entry.sha256) {
    console.error(`[spec-sync] DRIFT workspace-spec/migrated/${entry.path}: manifest says ${entry.sha256}, got ${hMig}`);
    drifts++;
  }
  if (hOrig !== hMig) {
    console.error(`[spec-sync] DRIFT polydb/spec/${entry.path}: ${hOrig} != workspace-spec ${hMig}`);
    drifts++;
  }
}
if (drifts) {
  console.error(`[spec-sync] FAILED: ${drifts} drift(s). Sync both sides and regenerate MANIFEST.json.`);
  process.exit(1);
}
console.log(`[spec-sync] OK: ${manifest.length} contracts byte-identical across workspace-spec and polydb/spec`);
