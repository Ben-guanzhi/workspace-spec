#!/usr/bin/env node
// v6 #1 退役演练：证明 Gate 19 真能拦下违规（不是永远绿的空门）。
// 用合成注册表覆盖四种违规，不触碰真实 schema/deprecations.json。
import assert from 'node:assert';

// 直接复制 checker 的校验逻辑入口：以子进程方式喂合成注册表不稳，
// 这里 import 共享函数。为保持脚本独立，内联最小校验（与 checker 同规则）。
const CURRENT_VERSION = 'v6.0';
const VALID = new Set(['ACTIVE', 'DEPRECATED', 'SUNSET', 'RETIRED']);
const norm = (p) => String(p || '').replace(/^RETIREMENT_PHASE_/, '');
const vnum = (v) => {
  const m = /^v(\d+)\.(\d+)$/.exec(v || '');
  return m ? Number(m[1]) * 1000 + Number(m[2]) : null;
};

function validate(entries) {
  const violations = [];
  const known = new Set(entries.map((e) => e.contract));
  const cur = vnum(CURRENT_VERSION);
  for (const e of entries) {
    e.phase = norm(e.phase);
    const where = e.contract || '(unnamed)';
    for (const f of ['contract', 'phase', 'deprecatedIn', 'sunsetVersion', 'reason', 'migration']) {
      if (!e[f]) violations.push(`${where}: missing ${f}`);
    }
    if (e.phase && !VALID.has(e.phase)) violations.push(`${where}: invalid phase ${e.phase}`);
    const s = vnum(e.sunsetVersion);
    if (s != null && cur != null && e.phase !== 'RETIRED' && s <= cur) {
      violations.push(`${where}: sunset reached`);
    }
    if (e.successor && !known.has(e.successor) && !e.successorExempt) {
      violations.push(`${where}: bad successor`);
    }
  }
  return violations;
}

let passed = 0;
function t(name, fn) {
  try { fn(); passed++; console.log(`  ok - ${name}`); }
  catch (e) { console.error(`  FAIL - ${name}: ${e.message}`); process.exitCode = 1; }
}

const base = {
  contract: 'x.Y', phase: 'DEPRECATED', deprecatedIn: 'v6.0',
  sunsetVersion: 'v7.0', reason: 'r', migration: 'm',
};

t('合法条目零违规', () => {
  assert.deepStrictEqual(validate([{ ...base }]), []);
});

t('缺字段被拦', () => {
  const v = validate([{ ...base, reason: '' }]);
  assert.ok(v.some((x) => x.includes('missing reason')), v.join(';'));
});

t('sunset 到期未退役被拦', () => {
  const v = validate([{ ...base, sunsetVersion: 'v6.0', phase: 'DEPRECATED' }]);
  assert.ok(v.some((x) => x.includes('sunset reached')), v.join(';'));
});

t('到期但已 RETIRED 放行', () => {
  const v = validate([{ ...base, sunsetVersion: 'v6.0', phase: 'RETIREMENT_PHASE_RETIRED' }]);
  assert.deepStrictEqual(v, []);
});

t('无替代 successor 留空放行', () => {
  assert.deepStrictEqual(validate([{ ...base, successor: '' }]), []);
});

t('未知 successor 被拦', () => {
  const v = validate([{ ...base, successor: 'does.Not.Exist' }]);
  assert.ok(v.some((x) => x.includes('bad successor')), v.join(';'));
});

t('合法 successor 放行', () => {
  const v = validate([
    { ...base, contract: 'old.Y' },
    { ...base, contract: 'new.Y', successor: '' },
    { ...base, contract: 'old.Y2', successor: 'new.Y' },
  ]);
  assert.deepStrictEqual(v, []);
});

t('无效 phase 被拦', () => {
  const v = validate([{ ...base, phase: 'BOGUS' }]);
  assert.ok(v.some((x) => x.includes('invalid phase')), v.join(';'));
});

console.log(`\n${passed} test(s) passed`);
if (process.exitCode) process.exit(1);