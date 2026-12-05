#!/usr/bin/env node
// v6 #6 — Gate Orchestration：门禁清单审计 + 语义重叠分析 + 健康报告。
//
// 张力（v6 §二 6）：17+ 门禁全量跑，CI 时长随代际线性增长；部分门禁无人查看、
// 部分语义重叠。本脚本产出「门禁健康报告」并给出合并/退役提案（与 #1 流程同构）。
//
// 诚实边界：运行时长 / 失败率 / 最后人工查看时间**需要 CI 遥测数据**，本工作区
// 无该数据源——报告把这些列显式标为 "needs-ci-telemetry"，绝不编造数字。
// 静态可算的是：门禁清单、命令、跨仓语义重叠、脚本存在性。
//
// 用法：
//   node scripts/gate-orchestration.mjs            # 审计并打印摘要
//   node scripts/gate-orchestration.mjs --out reports/gate-health.json
//   node scripts/gate-orchestration.mjs --check    # 有「到期未处理」重叠即非零
import { readFileSync, writeFileSync, existsSync, readdirSync, statSync, mkdirSync } from 'node:fs';
import { join, dirname, basename } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const ROOT = join(HERE, '..');
const WS_ROOT = join(ROOT, '..');

const REPOS = (process.env.ARCH_REPOS || 'workspace-spec;dbcore;host-sdk;plugin-runtime;mcp-facade;dbstudio;TableProGo;vivastudio;ai-db-agent').split(/[;:]/).map(s => s.trim()).filter(Boolean);

// 提取 yml 中 `jobs:` 下 `- name:` / `run:` 的近似门禁步骤。
// 记录所属 job，避免把不同 job 的同类步骤误判为重叠（矩阵 job vs 前端 job）。
function scanWorkflow(file, repo) {
  const gates = [];
  let text;
  try { text = readFileSync(file, 'utf8'); } catch { return gates; }
  const lines = text.split(/\r?\n/);
  let current = null;
  let job = '';
  for (const line of lines) {
    if (/^\s*jobs:\s*$/.test(line)) { continue; }
    const jobM = /^\s{2}([A-Za-z0-9_-]+):\s*$/.exec(line);
    if (jobM) {
      job = jobM[1];
      if (current) gates.push(current);
      current = null;
      continue;
    }
    const nameM = /^\s*-\s*name:\s*(.+)$/.exec(line);
    if (nameM) {
      if (current) gates.push(current);
      current = { repo, name: nameM[1].replace(/^["']|["']$/g, '').trim(), command: '', file: basename(file), job };
      continue;
    }
    const runM = /^\s*run:\s*(.+)$/.exec(line);
    if (runM && current) current.command += ' ' + runM[1].trim();
  }
  if (current) gates.push(current);
  return gates.filter(g => g.name);
}

// 从 go/npm 脚本里提取门禁（package.json scripts / 独立 check-*.mjs）。
function scanScripts(repo) {
  const out = [];
  const pkg = join(WS_ROOT, repo, 'package.json');
  if (existsSync(pkg)) {
    try {
      const p = JSON.parse(readFileSync(pkg, 'utf8'));
      for (const [name, cmd] of Object.entries(p.scripts || {})) {
        if (/^(gen|sync|roundtrip|verify|dep-audit|lifecycle|test:)/.test(name)) {
          out.push({ repo, name, command: cmd, file: 'package.json' });
        }
      }
    } catch { /* ignore */ }
  }
  const scriptsDir = join(WS_ROOT, repo, 'scripts');
  if (existsSync(scriptsDir)) {
    for (const f of readdirSync(scriptsDir)) {
      if (/^(check|test)-.*\.mjs$/.test(f) || /^eval-gate.*\.cjs$/.test(f)) {
        out.push({ repo, name: f, command: `node scripts/${f}`, file: `scripts/${f}` });
      }
    }
  }
  return out;
}

// 语义重叠：归一化命令，找出同语义在不同门禁里重复。
function normalize(cmd) {
  return String(cmd || '')
    .replace(/--?[a-z-]+(\s+\S+)?/gi, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

// 语义桶：把常见门禁归到稳定语义名。
function semanticBucket(g) {
  const c = (g.name + ' ' + g.command).toLowerCase();
  // fixture 生成（从真实内核产出测试数据）与 round-trip 验证是不同语义，
  // 先于 round-trip 判定，避免 TestWriteTSRoundTripFixture 被误归为验证。
  if (/fixture.*(from|real|kernel)|testwritetsroundtripfixture/.test(c)) return 'fixture-generation';
  if (/gofmt|go fmt/.test(c)) return 'gofmt';
  if (/go vet/.test(c)) return 'go-vet';
  if (/round-?trip|roundtrip/.test(c)) return 'roundtrip';
  if (/conformance/.test(c)) return 'conformance';
  if (/golden/.test(c)) return 'golden';
  if (/dependency-audit|dep-audit/.test(c)) return 'dependency-audit';
  if (/lifecycle/.test(c)) return 'lifecycle';
  if (/go test|go build/.test(c)) return 'go-test';
  if (/npm test|node scripts\/test-/.test(c)) return 'npm-test';
  if (/cargo|clippy/.test(c)) return 'rust';
  if (/tsc|typescript/.test(c)) return 'tsc';
  return 'other';
}

function audit() {
  const gates = [];
  for (const repo of REPOS) {
    const wfDir = join(WS_ROOT, repo, '.github', 'workflows');
    if (existsSync(wfDir)) {
      for (const f of readdirSync(wfDir)) {
        if (/\.ya?ml$/.test(f)) {
          for (const g of scanWorkflow(join(wfDir, f), repo)) { g.source = 'workflow'; gates.push(g); }
        }
      }
    }
    for (const g of scanScripts(repo)) { g.source = 'script'; gates.push(g); }
  }
  for (const g of gates) g.bucket = semanticBucket(g);

  // 重叠检测：只有**同一 workflow 文件 + 同一 job** 内重复的语义门禁才是合并
  // 候选。不同 job 的同类步骤是分工（矩阵 job vs 前端 job），不算重叠。
  const byFileBucket = new Map();
  for (const g of gates) {
    if (g.source !== 'workflow') continue;
    const key = g.repo + '::' + g.file + '::' + g.job + '::' + g.bucket;
    if (!byFileBucket.has(key)) byFileBucket.set(key, []);
    byFileBucket.get(key).push(g);
  }
  const overlaps = [];
  for (const [, list] of byFileBucket) {
    if (list.length <= 1 || list[0].bucket === 'other') continue;
    overlaps.push({
      repo: list[0].repo,
      job: list[0].job,
      bucket: list[0].bucket,
      count: list.length,
      gates: list.map(g => ({ name: g.name, file: g.file })),
      proposal: `merge ${list.length} ${list[0].bucket} gates in ${list[0].repo}/${list[0].file}[${list[0].job}] into one step`,
    });
  }

  return {
    version: 'v6.0',
    generatedAtNote: 'static audit; runtime/failure/last-viewed require CI telemetry (not available in workspace)',
    repos: REPOS.length,
    gateCount: gates.length,
    bySource: countBy(gates, g => g.source),
    buckets: countBy(gates, g => g.bucket),
    gates: gates.map(g => ({ repo: g.repo, name: g.name, bucket: g.bucket, source: g.source, file: g.file, job: g.job })),
    overlaps,
    telemetryNeeded: ['runtime_seconds', 'failure_rate', 'last_human_viewed_at'],
  };
}

function countBy(list, fn) {
  const out = {};
  for (const x of list) { const k = fn(x); out[k] = (out[k] || 0) + 1; }
  return out;
}

function main() {
  const result = audit();
  const outIdx = process.argv.indexOf('--out');
  if (outIdx >= 0 && process.argv[outIdx + 1]) {
    const p = process.argv[outIdx + 1];
    mkdirSync(dirname(p), { recursive: true });
    writeFileSync(p, JSON.stringify(result, null, 2) + '\n');
    console.log(`[gate-orchestration] report -> ${p}`);
  }
  console.log(`[gate-orchestration] repos=${result.repos} gates=${result.gateCount} overlaps=${result.overlaps.length}`);
  for (const [b, n] of Object.entries(result.buckets).sort((a, b) => b[1] - a[1])) {
    console.log(`  ${String(n).padStart(3)}  ${b}`);
  }
  for (const o of result.overlaps) {
    console.log(`  ! overlap ${o.repo}/${o.bucket} x${o.count}: ${o.proposal}`);
  }
  if (process.argv.includes('--check') && result.overlaps.length > 0) {
    console.error('[gate-orchestration] overlap(s) pending merge; see --out report');
    process.exit(1);
  }
}

main();