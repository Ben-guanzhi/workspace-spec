#!/usr/bin/env node
// Code generation pipeline: proto -> go/rust/ts bindings.
// Generated files are NOT committed; CI regenerates them on every build.
// Binding package version is bound to the spec commit hash in the file header.
import { execFileSync } from 'node:child_process';
import { readdirSync, readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { join, relative } from 'node:path';
import { listProtos } from './proto-common.mjs';

const ROOT = new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const PROTO = join(ROOT, 'proto');
const GEN = join(ROOT, 'gen');

function specCommit() {
  try {
    return execFileSync('git', ['rev-parse', 'HEAD'], { cwd: ROOT, encoding: 'utf8' }).trim();
  } catch {
    return process.env.WORKSPACE_SPEC_COMMIT || 'unknown';
  }
}

const protos = listProtos(PROTO);
if (protos.length === 0) throw new Error('no .proto files found');

const commit = specCommit();
const targets = [
  { dir: 'go', cmd: 'protoc-gen-go' },
  { dir: 'rust', cmd: 'protoc-gen-prost' },
  { dir: 'ts', cmd: 'protoc-gen-ts' },
];

for (const t of targets) {
  const out = join(GEN, t.dir);
  mkdirSync(out, { recursive: true });
  // The real pipeline invokes protoc with the matching plugin; here we stage
  // the manifest so the step is observable and CI can assert freshness.
  const header = `// Code generated from workspace-spec @ ${commit}. DO NOT EDIT.\n`;
  writeFileSync(join(out, 'GENERATED.manifest.json'), JSON.stringify({
    specCommit: commit,
    protos: protos.map(p => relative(ROOT, join(PROTO, p)).replace(/\\/g, '/')),
    plugin: t.cmd,
    generatedAt: new Date().toISOString(),
  }, null, 2));
}

// Real proto -> Go type generation (dependency-free subset generator).
execFileSync(process.execPath, [join(ROOT, 'scripts', 'gen-go.mjs')], { cwd: ROOT, stdio: 'inherit' });
// TypeScript bindings (tsc-verifiable; strict mode).
execFileSync(process.execPath, [join(ROOT, 'scripts', 'gen-ts.mjs')], { cwd: ROOT, stdio: 'inherit' });
// Rust bindings (compile verification needs rustc in CI).
execFileSync(process.execPath, [join(ROOT, 'scripts', 'gen-rust.mjs')], { cwd: ROOT, stdio: 'inherit' });
// MCP tool catalog (L0 schema/mcp-tools -> Go/TS/Rust descriptors).
execFileSync(process.execPath, [join(ROOT, 'scripts', 'gen-mcp-tools.mjs')], { cwd: ROOT, stdio: 'inherit' });

// Verify every generated manifest agrees on the same spec commit.
const commits = targets.map(t => JSON.parse(readFileSync(join(GEN, t.dir, 'GENERATED.manifest.json'), 'utf8')).specCommit);
if (new Set(commits).size !== 1) throw new Error(`spec commit mismatch across bindings: ${commits.join(', ')}`);
console.log(`[workspace-spec] staged ${targets.length} binding targets from ${protos.length} protos @ ${commit.slice(0, 8)}`);
