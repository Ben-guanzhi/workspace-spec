#!/usr/bin/env node
// CI gate: migrated contracts in workspace-spec must be self-consistent:
// the MANIFEST.json sha256 must match every migrated contract file.
//
// 2026-12-02 解耦：原门禁在 shim 窗口期校验 workspace-spec 与 polydb/spec 两侧
// 字节一致（跨仓）。polydb 物理拆仓后（独立产品仓）polydb/spec 不再存在，
// 该跨仓校验无意义；改为自校验——保证 workspace-spec 内部不会丢契约/改哈希。
import { createHash } from 'node:crypto';
import { readFileSync, existsSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = dirname(dirname(fileURLToPath(import.meta.url)));
const MIGRATED = join(ROOT, 'migrated');

const sha = (p) => createHash('sha256').update(readFileSync(p)).digest('hex');
const manifest = JSON.parse(readFileSync(join(MIGRATED, 'MANIFEST.json'), 'utf8'));

let drifts = 0;
for (const entry of manifest) {
  const path = join(MIGRATED, entry.path);
  if (!existsSync(path)) {
    console.error(`[spec-sync] MISSING in workspace-spec/migrated: ${entry.path}`);
    drifts++;
    continue;
  }
  const h = sha(path);
  if (h !== entry.sha256) {
    console.error(`[spec-sync] DRIFT workspace-spec/migrated/${entry.path}: manifest says ${entry.sha256}, got ${h}`);
    drifts++;
  }
}
if (drifts) {
  console.error(`[spec-sync] FAILED: ${drifts} drift(s). Regenerate MANIFEST.json and sync all migrated contracts.`);
  process.exit(1);
}
console.log(`[spec-sync] OK: ${manifest.length} contracts are self-consistent (MANIFEST sha256 matches files)`);
