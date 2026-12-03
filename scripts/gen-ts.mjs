#!/usr/bin/env node
// proto -> TypeScript bindings for workspace-spec. Real, tsc-verifiable output;
// the generated module has zero runtime deps and mirrors the Go binding's JSON
// tags, so a payload that round-trips in Go does so in TS unchanged.
import { writeFileSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { parseAll, specCommit, ROOT } from './proto-common.mjs';

const OUT = join(ROOT, 'gen', 'ts');
const commit = specCommit();

const TSPrim = {
  string: 'string', bytes: 'Uint8Array', bool: 'boolean',
  int32: 'number', int64: 'string',   // int64 crosses JSON as text to keep 64-bit exact
  uint32: 'number', uint64: 'string',
  double: 'number', float: 'number',
};

function tsType(f, all) {
  if (f.isMap) {
    const k = TSPrim[f.mapKey] || 'string';
    const v = TSPrim[f.mapValue] || f.mapValue;
    return `Record<${k}, ${v}>`;
  }
  let t = TSPrim[f.type] || f.type;
  if (f.repeated) t = `Array<${t}>`;
  return t;
}

mkdirSync(OUT, { recursive: true });
const all = parseAll(join(ROOT, 'proto'));
const lines = [
  `// Code generated from workspace-spec @ ${commit}. DO NOT EDIT.`,
  '',
];

// TS interface field names use lowerCamelCase (matching Go interface fields);
// the JSON wire spelling stays the proto name via f.json — JSON tags are the
// wire contract, interface names are ergonomic.
const camel = (s) => s.split('_').map((p, i) => (i === 0 ? p : p.charAt(0).toUpperCase() + p.slice(1))).join('');
const tsFieldName = (f) => camel(f.json);

for (const [name, vals] of Object.entries(all.enums)) {
  lines.push(`export enum ${name} {`);
  for (const v of vals) lines.push(`\t${v.pascal} = ${v.value},`);
  lines.push('}', '');
}

for (const [name, fields] of Object.entries(all.messages)) {
  lines.push(`export interface ${name} {`);
  for (const f of fields) {
    const opt = f.oneof ? '?' : '';
    const q = f.repeated || f.isMap ? '' : '?';
    lines.push(`\t${tsFieldName(f)}${opt || q}: ${tsType(f, all)};`);
  }
  lines.push('}', '');
}

writeFileSync(join(OUT, 'spec.ts'), lines.join('\n'));
// TS 包版本与 spec 发布 tag 对齐（WORKSPACE_SPEC_VERSION 由发布流程注入，
// 如 v0.3.0 → 0.3.0）；未注入时用 0.0.0-<commit8> 明确标记「未发布的快照」。
// private 由发布流程决定是否移除：进 registry 前必须去掉 private。
const publishedVersion = process.env.WORKSPACE_SPEC_VERSION?.replace(/^v/, '');
const pkgVersion = publishedVersion || `0.0.0-${commit.slice(0, 8)}`;
writeFileSync(join(OUT, 'package.json'), JSON.stringify({
  name: '@workspace/spec-bindings',
  version: pkgVersion,
  private: !publishedVersion,
  type: 'module',
  main: 'spec.ts',
  types: 'spec.ts',
  description: 'Generated TypeScript bindings for workspace-spec (L0 contract)',
}, null, 2));
writeFileSync(join(OUT, 'tsconfig.json'), JSON.stringify({
  compilerOptions: {
    target: 'ES2020', module: 'ESNext', moduleResolution: 'bundler',
    strict: true, noEmit: true, skipLibCheck: true,
  },
  include: ['spec.ts'],
}, null, 2));
console.log(`[gen-ts] spec.ts @ ${commit.slice(0, 8)}: ${Object.keys(all.messages).length} interfaces, ${Object.keys(all.enums).length} enums`);
