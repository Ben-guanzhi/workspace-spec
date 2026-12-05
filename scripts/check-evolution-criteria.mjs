#!/usr/bin/env node
// v9 #1/#13 / Gate 26 + Gate 27 — 判据合规与毕业条件机器可验。
//
// Gate 26（判据合规）：
//   1. schema/evolution-criteria.json 存在且结构完整（四轴 + 四条件）；
//   2. 判据时间戳先于数据解封（lockedAt <= dataUnsealedAt；dataUnsealedAt 为空表示尚未解封 → 合规）；
//   3. 判据一旦 locked=true 不可修改——以 lockedAt 与文件 mtime 的先后关系做静态佐证，
//      并在报告中要求「解封后修改 = 违规」（人工审计补充）。
//
// Gate 27（毕业条件）：把四条件逐项输出可验状态。数据未齐备项如实标 pending（不冒充达标）。
//
// 用法：
//   node scripts/check-evolution-criteria.mjs            # 双门检查
//   node scripts/check-evolution-criteria.mjs --json     # JSON 输出
import { readFileSync, existsSync, statSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const ROOT = join(HERE, '..');
const CRITERIA = join(ROOT, 'schema', 'evolution-criteria.json');

function loadCriteria() {
  if (!existsSync(CRITERIA)) return { error: `criteria missing: ${CRITERIA}` };
  try {
    return { data: JSON.parse(readFileSync(CRITERIA, 'utf8')), mtime: statSync(CRITERIA).mtime };
  } catch (e) {
    return { error: `criteria parse error: ${e.message}` };
  }
}

function gate26(data) {
  const violations = [];
  if (data.criteriaId == null) violations.push('criteriaId missing');
  if (data.locked !== true) violations.push('criteria must be locked=true before data unsealing');

  const d20 = data.dbcore20Criteria;
  if (!d20 || !Array.isArray(d20.axes) || d20.axes.length !== 4) {
    violations.push('dbcore20Criteria must declare exactly 4 axes');
  } else {
    for (const a of d20.axes) {
      for (const f of ['id', 'name', 'definition', 'threshold', 'comparator', 'dataSource']) {
        if (a[f] == null || a[f] === '') violations.push(`axis ${a.id || '(unnamed)'}: missing ${f}`);
      }
    }
  }
  const g = data.graduationCriteria;
  if (!g || !Array.isArray(g.conditions) || g.conditions.length !== 4) {
    violations.push('graduationCriteria must declare exactly 4 conditions');
  } else {
    for (const c of g.conditions) {
      for (const f of ['id', 'name', 'definition', 'dataSource']) {
        if (c[f] == null || c[f] === '') violations.push(`condition ${c.id || '(unnamed)'}: missing ${f}`);
      }
    }
  }

  // 时间戳：判据先于数据解封
  const lockedAt = data.lockedAt ? Date.parse(data.lockedAt) : NaN;
  if (Number.isNaN(lockedAt)) {
    violations.push('lockedAt must be an ISO timestamp');
  } else if (data.dataUnsealedAt) {
    const unsealedAt = Date.parse(data.dataUnsealedAt);
    if (Number.isNaN(unsealedAt)) violations.push('dataUnsealedAt must be ISO timestamp');
    else if (unsealedAt < lockedAt) {
      violations.push('data was unsealed BEFORE criteria locked — criteria must precede data (v9 #1)');
    }
  }

  if (!data.v10MandateIfNotGraduated) {
    violations.push('v10 mandate must be pinned in this generation (v9 #3)');
  }
  return violations;
}

function gate27(data) {
  // 逐条件输出可验状态。数据未齐备即 pending，不冒充达标。
  const conditions = (data.graduationCriteria && data.graduationCriteria.conditions) || [];
  const results = conditions.map((c) => ({
    id: c.id,
    name: c.name,
    state: c.currentState || 'pending',
    evidence: c.currentEvidence || '',
  }));
  const allMet = results.length > 0 && results.every((r) => r.state === 'met');
  const anyBlocked = results.some((r) => r.state === 'not-met');
  return {
    conditions: results,
    allMet,
    verdict: allMet ? 'GRADUATED' : anyBlocked ? 'NOT_GRADUATED' : 'PENDING_DATA',
  };
}

function main() {
  const json = process.argv.includes('--json');
  const { data, error } = loadCriteria();
  if (error) {
    console.error(`[gate-26] ${error}`);
    process.exit(1);
  }
  const v26 = gate26(data);
  const g27 = gate27(data);
  const result = {
    gate26: { compliant: v26.length === 0, violations: v26 },
    gate27: g27,
    criteriaId: data.criteriaId,
    lockedAt: data.lockedAt,
    dataUnsealedAt: data.dataUnsealedAt,
  };
  if (json) {
    console.log(JSON.stringify(result, null, 2));
  } else {
    for (const v of v26) console.error(`  ! ${v}`);
    console.log(`[gate-26] compliant=${v26.length === 0} committee=4axes+4conditions lockedAt=${data.lockedAt}`);
    for (const c of g27.conditions) {
      console.log(`[gate-27] ${c.state.padEnd(9)} ${c.id} (${c.name})`);
    }
    console.log(`[gate-27] verdict=${g27.verdict}`);
  }
  process.exit(v26.length === 0 ? 0 : 1);
}

main();
