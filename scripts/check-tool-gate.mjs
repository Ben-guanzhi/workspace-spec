#!/usr/bin/env node
// T4.3「只注册不内置」静态门禁（ADR-001 D5）。
//
// 规则由 host-sdk/tools/claims_test.go 断言，这个脚本只是 CI 的单一入口：
//   1. tools 子包不得 import 宿主任何包（宿主模块路径 `tablepro-go` 不含点，
//      所以"不含点即 stdlib"的判断对它无效，必须点名）；
//   2. TableProGo 不得 import host-sdk/tools；
//   3. host-sdk 的其它包不得 import tools（tools 是叶子）。
//
// 用法：node scripts/check-tool-gate.mjs [--skip-host]
//   --skip-host  没有宿主检出时跳过宿主侧断言（CI 只 checkout host-sdk 时用）。

import { spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = dirname(fileURLToPath(import.meta.url));
const WS = join(HERE, '..', '..');
const HOST_SDK = join(WS, 'host-sdk');

const skipHost = process.argv.includes('--skip-host');
if (!existsSync(HOST_SDK)) {
  console.error(`[tool-gate] 找不到 ${HOST_SDK}`);
  process.exit(1);
}

const pattern = [
  'TestToolsDoNotImportHostPackages',
  'TestHostSDKDoesNotImportTools',
  ...(skipHost ? [] : ['TestHostDoesNotImportTools']),
].join('|');

const args = ['test', './tools/', '-run', pattern];
if (skipHost) args.push('-skip', 'TestHostDoesNotImportTools');

const r = spawnSync('go', args, { cwd: HOST_SDK, stdio: 'inherit' });
if (r.error) {
  console.error(`[tool-gate] ${r.error.message}`);
  process.exit(1);
}
if (r.status !== 0) {
  console.error('[tool-gate] 红线：工具与宿主之间的 import 方向被破坏了');
  process.exit(r.status ?? 1);
}
console.log('[tool-gate] OK: 工具不依赖宿主，宿主不依赖工具（只经 manifest + 协议）');
