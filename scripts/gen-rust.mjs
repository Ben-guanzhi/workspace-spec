#!/usr/bin/env node
// proto -> Rust bindings for workspace-spec. Emits a struct/enum crate that
// mirrors the Go binding's serde representation (camelCase JSON, int64 as
// string) so a payload byte-identical in Go is byte-identical here. Compile
// verification needs rustc, which this machine does not have: CI compiles
// gen/rust as part of the conformance matrix.
import { writeFileSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { parseAll, specCommit, ROOT } from './proto-common.mjs';

const OUT = join(ROOT, 'gen', 'rust');
const commit = specCommit();

const RustPrim = {
  string: 'String', bytes: 'Vec<u8>', bool: 'bool',
  int32: 'i32', int64: 'String',    // int64 crosses JSON as text (64-bit exact)
  uint32: 'u32', uint64: 'String',
  double: 'f64', float: 'f32',
};

function rustType(f, all) {
  if (f.isMap) {
    const k = RustPrim[f.mapKey] || 'String';
    const v = RustPrim[f.mapValue] || f.mapValue;
    return `std::collections::HashMap<${k}, ${v}>`;
  }
  let t = RustPrim[f.type] || f.type;
  if (f.repeated) t = `Vec<${t}>`;
  return t;
}

// camelCase in snake_case for Rust field names, escaping Rust keywords with
// the raw identifier syntax (type -> r#type) — the CI compile gate caught this.
const RUST_KEYWORDS = new Set([
  'type', 'fn', 'let', 'match', 'mod', 'move', 'mut', 'pub', 'ref', 'self',
  'static', 'struct', 'super', 'trait', 'true', 'false', 'unsafe', 'use',
  'where', 'while', 'async', 'await', 'box', 'dyn', 'impl', 'in', 'as',
  'break', 'const', 'continue', 'crate', 'do', 'else', 'enum', 'extern',
  'for', 'if', 'loop', 'try',
]);
const snake = (s) => s.replace(/([a-z0-9])([A-Z])/g, '$1_$2').toLowerCase();
const rustField = (s) => {
  const n = snake(s);
  return RUST_KEYWORDS.has(n) ? `r#${n}` : n;
};

mkdirSync(join(OUT, 'src'), { recursive: true });
const all = parseAll(join(ROOT, 'proto'));
const lines = [
  `// Code generated from workspace-spec @ ${commit}. DO NOT EDIT.`,
  '//! Language-neutral contract types shared by every Rust host.',
  '#![allow(clippy::derivable_impls)]',
  'use serde::{Deserialize, Serialize};',
  '',
];

for (const [name, vals] of Object.entries(all.enums)) {
  // Default: struct fields of enum type derive Default, so the enum must too;
  // the zero value (proto field 0) is the default variant.
  lines.push('#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]');
  lines.push(`pub enum ${name} {`);
  let first = true;
  for (const v of vals) {
    const dflt = first ? '\t#[default]\n' : '';
    first = false;
    // JSON mirrors the Go binding's SCREAMING spelling so bytes stay identical.
    lines.push(`${dflt}\t#[serde(rename = "${v.raw}")]\n\t${v.pascal} = ${v.value},`);
  }
  lines.push('}', '');
}

for (const [name, fields] of Object.entries(all.messages)) {
  lines.push('#[derive(Debug, Clone, Default, Serialize, Deserialize)]');
  lines.push(`pub struct ${name} {`);
  for (const f of fields) {
    const attr = f.oneof ? '    #[serde(default, skip_serializing_if = "Option::is_none")]\n' : '';
    const t = f.oneof ? `Option<${rustType(f, all)}>` : rustType(f, all);
    lines.push(`${attr}    #[serde(rename = "${f.json}")]\n    pub ${rustField(f.name)}: ${t},`);
  }
  lines.push('}', '');
}

writeFileSync(join(OUT, 'src', 'lib.rs'), lines.join('\n'));
writeFileSync(join(OUT, 'Cargo.toml'), [
  '[package]',
  `name = "workspace-spec"`,
  'version = "0.1.0"',
  'edition = "2021"',
  '',
  '[dependencies]',
  'serde = { version = "1", features = ["derive"] }',
  '',
  // The integration tests under tests/ consume the cross-language conformance
  // fixture, so serde_json belongs to dev-dependencies only (it must not leak
  // into the crate's public dependency surface).
  '[dev-dependencies]',
  'serde_json = "1"',
  '',
].join('\n'));
console.log(`[gen-rust] lib.rs @ ${commit.slice(0, 8)}: ${Object.keys(all.messages).length} structs, ${Object.keys(all.enums).length} enums`);
