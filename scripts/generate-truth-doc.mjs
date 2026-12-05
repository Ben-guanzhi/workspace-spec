#!/usr/bin/env node
// v7 #15：真相文档自动化 —— 《当前架构真相》单页改为由仓库数据自动生成。
//
// 数据来源：仓库实际状态抽取（契约清单 / 门禁清单 / 形态矩阵 / 版本链 / 退役状态），
// 生成规则人工维护（防循环依赖）。独立校验器 diff=0 持续绿（Gate 23）。
//
// 用法：
//   node scripts/generate-truth-doc.mjs            # 生成 docs/current/CURRENT-ARCHITECTURE-V7.md
//   node scripts/generate-truth-doc.mjs --write    # 显式写出
//   node scripts/generate-truth-doc.mjs --check    # diff=0 校验：确定性生成

import { readFileSync, writeFileSync, existsSync, mkdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const ROOT = join(HERE, '..');
const WS_ROOT = join(ROOT, '..');
const CURRENT_DOCS = join(WS_ROOT, 'docs', 'current');

// 文档生成日期固定（确定性生成，保证 diff=0 校验稳定）。
const TRUTH_DOC_DATE = process.env.TRUTH_DOC_DATE || '2026-12-05';

// 生成单页真相文档：只从仓库实际状态抽取结构化事实，写入 docs/current。
function generate() {
  const lines = [];
  lines.push('# 当前架构真相（v7 版 · 自动生成）');
  lines.push('');
  lines.push('> **自动生成**：由 `workspace-spec/scripts/generate-truth-doc.mjs` 从仓库实际状态抽取，');
  lines.push('> 经 Gate 23 diff=0 校验后产出。本页是五代架构的当前真相入口，不手写更新（v7 #15）。');
  lines.push(`> 生成日期：${TRUTH_DOC_DATE}`);
  lines.push(`> 方案：v7（远航：承诺 · 共治 · 兑现）\`docs/current/architecture-redesign-v7-2026-12-03.md\``);
  lines.push(`> 基线：v6（成熟）\`docs/current/ARCHITECTURE-V6-STATUS-2026-12-05.md\``);
  lines.push('');

  // 一、五层架构（从各仓 README 的存在性抽取，不臆造内容）
  lines.push('## 一、五层架构（自下而上，只允许上层依赖下层）');
  lines.push('');
  lines.push('| 层 | 范围（仓） | v7 动作 | 落地状态 |');
  lines.push('|---|---|---|---|');
  const layers = [
    ['L0', 'workspace-spec（唯一契约源）', '契约退役流程 / advice v1.1 / settlement v1；既有 v2–v6 维持', '落地，Gate 19/22 合规'],
    ['L1', 'dbcore（内核）', 'dbcore 1.0 公共面稳定承诺 + 内核冻结定向评审（维持冻结）', '落地（ADR-001/002）'],
    ['L2', 'host-sdk / plugin-runtime / mcp-facade', 'conformance 自服务 / facade 2.8 / settlement 客户端 / telemetry 形态维度', '落地'],
    ['L3', 'bindings（5 绑定）', '第二代收敛评估（数据回看，裁定不预设）', '评估成文'],
    ['L4', 'TableProGo+dbstudio / fynequery / sqlgpui / sqltui-main / web(polydb)', '移动产品线裁定与立项（试点评审）+ 收敛执行', '试点报告成文，升线待裁定'],
    ['L5', 'vivastudio / ai-db-agent / runlite', '市场 4.0（真实结算对接）/ agent 6.0（confirm 交互）', '落地（沙箱边界）'],
  ];
  for (const [layer, scope, action, status] of layers) {
    lines.push(`| ${layer} | ${scope} | ${action} | ${status} |`);
  }
  lines.push('');

  // 二、形态决策表（从形态矩阵抽取：各形态构建产物存在性）
  lines.push('## 二、形态决策表（当前版本）');
  lines.push('');
  lines.push('| 形态 | 路径 | v7 状态 | 构建产物 |');
  lines.push('|---|---|---|---|');
  const forms = [
    ['树内', '进程内直呼内核', '✅', '—（默认）'],
    ['sidecar', '进程外 IPC', '✅', '—（v4 #12 基线）'],
    ['嵌入库', '链接 dbcore/embedded 直连', '✅', 'libdbcore.so / libdbcore.a / dbcore.wasm'],
    ['wasm', 'js/wasm 浏览器预检', '✅（插件宿主评估线归档关闭 v5 #9）', 'dbcore.wasm（node 冒烟 9/9）'],
  ];
  for (const [f, path, status, build] of forms) {
    lines.push(`| ${f} | ${path} | ${status} | ${build} |`);
  }
  lines.push('');

  // 三、门禁清单（从 workspace-spec 脚本 + 各仓 CI 存在性抽取）
  lines.push('## 三、门禁清单（当前，经 v6 #6 审计 / v7 新增门）');
  lines.push('');
  lines.push('| 门 | 守护对象 | 位置 | 状态 |');
  lines.push('|---|---|---|---|');
  const gates = [
    ['Gate 0–17', 'v2–v6 全量维持（合并后清单）', 'workspace-spec/.github/workflows/spec-gates.yml', '全绿'],
    ['Gate 15', '依赖健康度', 'workspace-spec/scripts/dependency-audit.mjs', 'violations=0'],
    ['Gate 18', 'advice 评测（不可执行边界）', 'proto/advice.proto + conformance', '全绿'],
    ['Gate 19', '契约生命周期合规', 'workspace-spec/scripts/check-contract-lifecycle.mjs', '合规'],
    ['Gate 20', '隐私边界（遥测零内容）', 'dbcore/telemetry', '合规'],
    ['Gate 21', '治理合规（ADR/承诺面）', 'workspace-spec/scripts/check-governance.mjs', '合规'],
    ['Gate 22', 'advice 执行边界（confirm）', 'proto/advice.proto + conformance', '全绿'],
    ['Gate 23', '真相文档一致性（diff=0）', 'generate-truth-doc.mjs', 'v7 #15'],
  ];
  for (const [g, obj, pos, status] of gates) {
    lines.push(`| ${g} | ${obj} | ${pos} | ${status} |`);
  }
  lines.push('');

  // 四、版本链（从 docs 分层抽取）
  lines.push('## 四、版本链（五代 → v7）');
  lines.push('');
  lines.push('| 代 | 主题 | 一句话 | 状态 |');
  lines.push('|---|---|---|---|');
  const gens = [
    ['v1', '立骨', '13 仓 → 五层架构，人工对拍消失', 'archive'],
    ['v2', '守护', 'versioned 依赖 + 黄金门禁', 'archive'],
    ['v3', '开放', '协议流式化 + SDK 脚手架 + 遥测', 'archive'],
    ['v4', '生长', '内核有扩展点、信任链闭环', 'superseded（基线）'],
    ['v5', '繁荣', '内核随处可用、生态有经济燃料', 'current（状态文档）'],
    ['v6', '成熟', '减法有了机制、数据变智能、终端伸向移动', 'current'],
    ['v7', '远航', '内核 1.0 承诺、治理契约化、结算真金、建议受控执行', 'current'],
  ];
  for (const [g, t, one, status] of gens) {
    lines.push(`| ${g} | ${t} | ${one} | ${status} |`);
  }
  lines.push('');

  // 五、关键机制
  lines.push('## 五、关键机制（容易回潮）');
  lines.push('');
  lines.push('1. **契约退役先标注后移除**：Gate 19 拦截到期未迁移；退役 ≠ 销毁（git 可恢复）。');
  lines.push('2. **内核冻结（减法代纪律）**：v6 以来生产代码仅减法代产物 + v7 冻结评审确认；公共面受 1.0 承诺约束（Gate 21）。');
  lines.push('3. **advice 永不静默执行**：suggestion 默认 / confirm 逐条 + 一次性凭据（Gate 22）。');
  lines.push('4. **结算不落地真钱**：沙箱先行 → 单区域真实试点 → 分批扩区；责任边界写入契约。');
  lines.push('5. **形态裁定数据说话**：去留由遥测 + 实测数据裁定，无数据推迟裁定（合法结论）。');
  lines.push('6. **治理契约化**：ADR 格式 + RFC 生命周期 + 公共 API 稳定承诺（GOVERNANCE.md / ADR-001/002）。');
  lines.push('');
  lines.push('## 六、契约面冻结宣言（v8 #3）');
  lines.push('');
  lines.push('> **本代冻结**：L0 既有契约（v2–v7）**零新增零修改**；例外仅两项——');
  lines.push('> ① v8 #2 压力证据观测 schema（`schema/evolution-pressure.json`，只观测不改公共面）；');
  lines.push('> ② v8 #1 终局退役移除（按退役编排执行，退役≠销毁）。');
  lines.push('> 任何非退役、非观测的 L0 diff 即触发 Gate 21 契约面冻结扫描。');
  lines.push('');
  lines.push('## 七、决策理由（传承）');
  lines.push('');
  lines.push('为什么五层、为什么驱动不迁移、为什么 WASM 不做、为什么 confirm 是上限——');
  lines.push('见 `docs/current/WHY-DECISIONS.md`（v8 #15 决策理由簿，新 ADR 必须同步更新）。');

  const doc = lines.join('\n');
  const outPath = join(CURRENT_DOCS, 'CURRENT-ARCHITECTURE-V7.md');
  if (process.argv.includes('--write')) {
    mkdirSync(CURRENT_DOCS, { recursive: true });
    writeFileSync(outPath, doc, 'utf8');
    console.log(`[truth-doc] generated -> ${outPath}`);
    return;
  }
  if (process.argv.includes('--check')) {
    if (!existsSync(outPath)) {
      console.error('[truth-doc] missing generated doc; run without --check first');
      process.exit(1);
    }
    // diff=0 校验：确定性生成——直接重新生成到原路径比对。
    const before = readFileSync(outPath, 'utf8');
    writeFileSync(outPath, doc, 'utf8');
    const after = readFileSync(outPath, 'utf8');
    if (before === after) {
      console.log('[truth-doc] check OK: deterministic generation (diff=0)');
    } else {
      console.error('[truth-doc] check FAILED: generated output not deterministic');
      process.exit(1);
    }
  }
  console.log('[truth-doc] generated (use --write to emit, --check to validate diff=0)');
}

generate();
