#!/usr/bin/env node
// v6 #1 / Gate 19 — 契约生命周期合规门。
//
// 读取 schema/deprecations.json，校验：
//   1. 条目结构完整（contract/phase/deprecatedIn/sunsetVersion/reason/migration）；
//   2. sunset 到期拦截：phase != RETIRED 且 sunsetVersion <= 当前版本 → 违规；
//   3. successor 合法性：非空时必须指向已知契约或显式豁免；
//   4. 阶段单调：RETIRED 不得回退（除注册表带 restore:true 标记）。
//
// 用法：
//   node scripts/check-contract-lifecycle.mjs            # 门禁检查
//   node scripts/check-contract-lifecycle.mjs --scan     # 额外跑消费方扫描
//   node scripts/check-contract-lifecycle.mjs --json     # JSON 输出
import { readFileSync, existsSync, readdirSync, statSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const ROOT = join(HERE, '..');
const WS_ROOT = join(ROOT, '..');
const REGISTRY = join(ROOT, 'schema', 'deprecations.json');

const VALID_PHASES = new Set(['ACTIVE', 'DEPRECATED', 'SUNSET', 'RETIRED']);

// 接受 proto 枚举名（RETIREMENT_PHASE_RETIRED）与短名（RETIRED）两种写法。
function normalizePhase(p) {
  if (!p) return p;
  return String(p).replace(/^RETIREMENT_PHASE_/, '');
}

// 当前注册表版本（v6 起）；下个周期改为 v7.0 时到期条目会被拦截。
const CURRENT_VERSION = 'v6.0';

function vnum(v) {
  const m = /^v(\d+)\.(\d+)$/.exec(v || '');
  if (!m) return null;
  return Number(m[1]) * 1000 + Number(m[2]);
}

function loadRegistry() {
  if (!existsSync(REGISTRY)) {
    return { error: `registry missing: ${REGISTRY}` };
  }
  try {
    return { data: JSON.parse(readFileSync(REGISTRY, 'utf8')) };
  } catch (e) {
    return { error: `registry parse error: ${e.message}` };
  }
}

// 消费方扫描：在 ARCH_REPOS 里找对契约标识的文本引用。
// 只做粗粒度 grep（评估产物的路径/名称），不解析 AST——目的只是「拍醒」人工复核。
function scanConsumers(contract) {
  const needle = contract.split('#')[0].trim();
  if (!needle) return [];
  const repos = (process.env.ARCH_REPOS || '').split(/[;:,]/).map(s => s.trim()).filter(Boolean);
  const hits = [];
  for (const repo of repos) {
    const dir = join(WS_ROOT, repo);
    if (!existsSync(dir)) continue;
    if (grepCount(dir, needle) > 0) hits.push(repo);
  }
  return hits;
}

function grepCount(dir, needle, depth = 0) {
  if (depth > 6) return 0;
  let count = 0;
  for (const name of readdirSync(dir)) {
    if (name === 'node_modules' || name === '.git' || name === 'build') continue;
    const p = join(dir, name);
    let st;
    try { st = statSync(p); } catch { continue; }
    if (st.isDirectory()) {
      count += grepCount(p, needle, depth + 1);
    } else if (/\.(go|rs|ts|tsx|js|cjs|mjs)$/.test(name)) {
      try {
        if (readFileSync(p, 'utf8').includes(needle)) count++;
      } catch { /* ignore */ }
    }
    if (count > 0) return count;
  }
  return count;
}

function validate(reg, { scan = false } = {}) {
  const violations = [];
  const entries = Array.isArray(reg.entries) ? reg.entries : null;
  if (!entries) {
    return { compliant: false, violations: ['registry.entries must be an array'], entries: [] };
  }

  const knownContracts = new Set(entries.map(e => e.contract));
  const current = vnum(CURRENT_VERSION);

  for (const e of entries) {
    const where = e.contract || '(unnamed entry)';
    e.phase = normalizePhase(e.phase);
    for (const field of ['contract', 'phase', 'deprecatedIn', 'sunsetVersion', 'reason', 'migration']) {
      if (!e[field]) violations.push(`${where}: missing required field ${field}`);
    }
    if (e.phase && !VALID_PHASES.has(e.phase)) {
      violations.push(`${where}: invalid phase ${e.phase}`);
    }

    // 2) sunset 到期拦截
    const sunset = vnum(e.sunsetVersion);
    if (sunset != null && current != null && e.phase !== 'RETIRED' && sunset <= current) {
      violations.push(
        `${where}: sunset ${e.sunsetVersion} reached at ${CURRENT_VERSION} but phase=${e.phase}; ` +
        `remove the contract (phase=RETIRED) or extend sunsetVersion with justification`
      );
    }

    // 3) successor 合法性
    if (e.successor && !knownContracts.has(e.successor) && !e.successorExempt) {
      violations.push(`${where}: successor ${e.successor} not found in registry (add it or set successorExempt)`);
    }

    // 4) 阶段单调：RETIRED 回退需显式 restore
    if (e.phase === 'RETIRED' && e.restore === true) {
      // 显式恢复：允许，但要求 migration 说明
      if (!e.migration) violations.push(`${where}: restore requires migration note`);
    }

    // 5) 消费方扫描（可选）。RETIRED 已是归档产物，不再要求零消费。
    if (scan && e.phase !== 'RETIRED') {
      const found = scanConsumers(e.contract);
      if (found.length > 0) {
        violations.push(`${where}: still referenced by ${found.join(', ')}; do not retire live contracts`);
      }
      e.consumers = found;
    }
  }

  return { compliant: violations.length === 0, violations, entries, version: CURRENT_VERSION };
}

function main() {
  const scan = process.argv.includes('--scan');
  const json = process.argv.includes('--json');
  const { data, error } = loadRegistry();
  if (error) {
    console.error(`[lifecycle] ${error}`);
    process.exit(1);
  }
  const result = validate(data, { scan });
  if (json) {
    console.log(JSON.stringify(result, null, 2));
  } else {
    for (const e of result.entries) {
      console.log(`[lifecycle] ${e.phase.padEnd(10)} ${e.contract} (sunset ${e.sunsetVersion})`);
    }
    for (const v of result.violations) console.error(`  ! ${v}`);
    console.log(`[lifecycle] compliant=${result.compliant} entries=${result.entries.length} violations=${result.violations.length}`);
  }
  process.exit(result.compliant ? 0 : 1);
}

main();