#!/usr/bin/env node
// v7 #1 / Gate 21 — 治理合规门。
//
// 守护 ADR 格式完整性、RFC 生命周期规范、dbcore 1.0 承诺面声明。
// 诚实边界：这是静态契约合规检查（结构完整/格式规范），不做动态破坏扫描
// （破坏扫描由公共 API diff 完成，见 v7 风险 6：生成器独立校验器 + 人工规则双保险）。
//
// 用法：
//   node scripts/check-governance.mjs              # 门禁检查
//   node scripts/check-governance.mjs --json       # JSON 输出
import { readFileSync, existsSync, readdirSync } from 'node:fs';
import { join, dirname, basename } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const ROOT = join(HERE, '..');
const WS_ROOT = join(ROOT, '..');
const CURRENT_DOCS = join(WS_ROOT, 'docs', 'current');
const ADR_DIR = join(WS_ROOT, 'docs', 'adr');

const CURRENT_VERSION = 'v7.0';

function load(path) {
  if (!existsSync(path)) return null;
  return { ok: true, text: readFileSync(path, 'utf8') };
}

// ADR 格式校验：必备字段结构存在。
function validateADR(adrs) {
  const violations = [];
  for (const adr of adrs) {
    const text = adr.text || '';
    const markers = [
      /状态：/, /日期：/, /涉及层级：/, /决策：/, /背景：/,
      /选项与权衡：/, /结论：/, /影响：/, /关联：/,
    ];
    for (const m of markers) {
      if (!m.test(text)) {
        violations.push(`${adr.basename || adr.file}: ADR missing field 「${m.source.slice(0, 8)}」`);
      }
    }
    if (adr.status && !['proposed', 'accepted', 'deprecated'].includes(adr.status)) {
      violations.push(`${adr.basename}: invalid status ${adr.status}`);
    }
  }
  return violations;
}

// 治理章程存在性 + dbcore 1.0 承诺声明存在性。
function validateGovernance() {
  const violations = [];
  const gov = load(join(CURRENT_DOCS, 'GOVERNANCE.md'));
  if (!gov) violations.push(`GOVERNANCE.md missing in docs/current`);
  else {
    const t = gov.text;
    if (!/公共 API 稳定性承诺/.test(t)) violations.push('GOVERNANCE.md missing 公共 API 稳定性承诺 section');
    if (!/dbcore 1\.0/.test(t)) violations.push('GOVERNANCE.md missing dbcore 1.0 promise reference');
  }
  const adr001 = load(join(ADR_DIR, 'ADR-001-dbcore-1.0-stability.md'));
  if (!adr001) violations.push(`ADR-001 (dbcore 1.0 stability) missing in docs/adr`);
  else {
    const t = adr001.text;
    if (!/决策：/.test(t)) violations.push('ADR-001 missing 决策 field');
    if (!/影响：/.test(t)) violations.push('ADR-001 missing 影响 field (must record gate/version impact)');
  }
  return violations;
}

// 现状文档分层：current 必须含各代状态文档。
function validateDocLayout() {
  const violations = [];
  const required = ['ARCHITECTURE-V5-STATUS-2026-12-05.md', 'ARCHITECTURE-V6-STATUS-2026-12-05.md', 'ARCHITECTURE-V7-STATUS-2026-12-05.md', 'GOVERNANCE.md', 'WHY-DECISIONS.md'];
  for (const r of required) {
    const p = join(CURRENT_DOCS, r);
    if (!existsSync(p)) violations.push(`docs/current missing ${r}`);
  }
  const adrDir = readdirSync(ADR_DIR);
  if (!adrDir.includes('ADR-001-dbcore-1.0-stability.md')) {
    violations.push('docs/adr missing ADR-001 (dbcore 1.0)');
  }
  return violations;
}

// v8 #3：契约面冻结宣言检查——真相文档必须声明「v2–v7 既有契约零新增零修改」。
function validateContractFreeze() {
  const violations = [];
  const cands = ['CURRENT-ARCHITECTURE-V7.md', 'CURRENT-ARCHITECTURE-V6-2026-12-05.md'];
  let found = false;
  for (const f of cands) {
    const p = join(CURRENT_DOCS, f);
    if (!existsSync(p)) continue;
    const t = readFileSync(p, 'utf8');
    if (/契约面冻结|零新增零修改/.test(t)) { found = true; break; }
  }
  if (!found) violations.push('contract freeze declaration missing in current truth docs');
  return violations;
}

function main() {
  const json = process.argv.includes('--json');
  const violations = [];
  violations.push(...validateADR(readADRs()));
  violations.push(...validateGovernance());
  violations.push(...validateDocLayout());
  violations.push(...validateContractFreeze());

  if (json) {
    console.log(JSON.stringify({ compliant: violations.length === 0, violations }, null, 2));
  } else {
    for (const v of violations) console.error(`  ! ${v}`);
    console.log(`[gate-21] compliant=${violations.length === 0} adrs=${readADRs().length} violations=${violations.length}`);
  }
  process.exit(violations.length === 0 ? 0 : 1);
}

function readADRs() {
  const dir = join(WS_ROOT, 'docs', 'adr');
  if (!existsSync(dir)) return [];
  const out = [];
  for (const f of readdirSync(dir)) {
    // 匹配 ADR 文件（ADR-001 前缀的 md，允许带描述后缀）
    if (!/^ADR-\d+/.test(f) || !f.endsWith('.md')) continue;
    const p = join(dir, f);
    out.push({ basename: f, file: p, text: readFileSync(p, 'utf8'), status: extractStatus(readFileSync(p, 'utf8')) });
  }
  return out;
}

function extractStatus(text) {
  const m = /状态：(.+)/.exec(text);
  return m ? m[1].trim() : '';
}

main();
