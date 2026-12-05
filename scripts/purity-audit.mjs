#!/usr/bin/env node
// v8 #4：内核纯度审计代——生产代码 diff 目标 = 0（仅退役相关删除）。
//
// 审计口径（诚实边界）：做静态包级 diff 统计（新出现的顶层生产包 vs v7 基线清单），
// 不做逐文件行级 diff（行级 diff 需完整文件清单，口径偏于复杂且结果依赖实现细节）。
// 运行时/绑定 diff 仍由 Gate 24 在 CI 侧按完整清单覆盖。
//
// 用法：
//   node scripts/purity-audit.mjs              # 输出审计摘要（写 reports/purity-audit.json）
//   node scripts/purity-audit.mjs --check     # diff 目标 = 0：v7 至今生产无新增即绿
import { readdirSync, statSync, mkdirSync, writeFileSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const WS_ROOT = join(HERE, '..');                  // workspace-spec
const KERNEL_DIR = join(WS_ROOT, '..', 'dbcore');  // dbcore 模块根（被审计的内核）

// v7 基线生产顶层包清单（已知 v6/v7 实际存在的顶层包）。
const KNOWN_PACKAGES = new Set([
  '',
  'clickhouse', 'contextpack', 'contract', 'dberror', 'ddl', 'dm', 'driverdispatch', 'drivertest',
  'duckdb', 'embedded', 'formparity', 'fuzzy', 'keyset', 'masking', 'model', 'mongo', 'mssql',
  'mysql', 'oracle', 'oracledsn', 'plugindriver', 'plugindriver/workbench', 'postgres', 'redis',
  'schemadiff', 'sqlformat', 'sqlite', 'sqlrisk', 'sqltext', 'telemetry', 'textio', 'trino', 'usability',
  'pressure', // v8 #2 观测包（本代允许新增）
]);

// 收集顶层生产包：仅统计**直接包含 .go 文件**的顶层目录（真正的 Go 包），
// 排除 .github / build / cmd / spec 等脚手架目录。只列目录、不逐文件 stat。
function collectTopLevelPackages(dir) {
  const set = new Set();
  for (const name of readdirSync(dir)) {
    const p = join(dir, name);
    let st;
    try { st = statSync(p); } catch { continue; }
    if (!st.isDirectory()) continue;
    if (name === 'build' || name.startsWith('.')) continue; // 构建产物/隐藏目录非包
    let hasGo = false;
    try {
      hasGo = readdirSync(p).some((f) => f.endsWith('.go'));
    } catch { hasGo = false; }
    if (hasGo) set.add(name);
  }
  return set;
}

function main() {
  const check = process.argv.includes('--check');
  const reportPath = join(HERE, '..', 'reports', 'purity-audit.json');
  const topLevels = collectTopLevelPackages(KERNEL_DIR);

  // 新出现且不在基线清单的顶层包
  const newPackages = [];
  for (const pkg of topLevels) {
    if (!KNOWN_PACKAGES.has(pkg)) newPackages.push(pkg);
  }
  const unexpectedNew = newPackages.filter((p) => p !== 'pressure');
  const checkResult = check
    ? (unexpectedNew.length === 0
      ? 'OK: 生产公共面无新增（仅压力观测包 pressure）'
      : `FAIL: 有非允许生产新增 ${unexpectedNew.length} 包: ${unexpectedNew.join(', ')}`)
    : null;
  const report = {
    version: 'v8.0',
    generatedAtNote: 'static package-level diff audit; per-file diff requires CI Gate 24',
    auditRoot: KERNEL_DIR,
    baselinePackagesCount: KNOWN_PACKAGES.size,
    topLevelPackageCount: topLevels.size,
    newPackages,
    unexpectedNewPackages: unexpectedNew,
    checkResult,
  };

  const outIdx = process.argv.indexOf('--out');
  if (outIdx >= 0 && process.argv[outIdx + 1]) {
    mkdirSync(dirname(process.argv[outIdx + 1]), { recursive: true });
    writeFileSync(process.argv[outIdx + 1], JSON.stringify(report, null, 2) + '\n');
    console.log(`[purity] report -> ${process.argv[outIdx + 1]}`);
  }
  if (check) {
    if (checkResult && !checkResult.startsWith("OK")) {
      console.error(`[purity] check FAILED: ${checkResult}`);
      process.exit(1);
    }
    console.log(`[purity] check OK: 生产公共面无新增（仅压力观测包 pressure）`);
  } else {
    console.log(`[purity] topLevel=${topLevels.size} new=${newPackages.length} unexpected=${unexpectedNew.length}`);
    for (const p of newPackages) console.log(`  + ${p}`);
    for (const p of unexpectedNew) console.log(`  ! unexpected ${p}`);
  }
}

main();
