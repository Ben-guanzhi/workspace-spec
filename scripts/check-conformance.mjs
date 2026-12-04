#!/usr/bin/env node
// Language-neutral conformance case loader. Go/Rust conformance runners read
// the same files and must produce byte-identical output for every case.
//
// Two shapes are supported:
//   - a top-level array of cases (the original shape: keyset/sqlrisk/roundtrip);
//   - an object with a `groups` array (used by plugin-protocol-v2.json, where
//     grouping keeps the negotiation / chunk / binary / backpressure rules
//     readable instead of one flat list of 30+ cases).
// The loader counts cases in both, so a new file cannot be silently ignored.
import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';

const DIR = new URL('../conformance', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const files = readdirSync(DIR).filter(f => f.endsWith('.json'));
let total = 0;
for (const f of files) {
  const doc = JSON.parse(readFileSync(join(DIR, f), 'utf8'));
  const cases = Array.isArray(doc) ? doc : doc.groups?.flatMap(g => g.cases ?? []) ?? null;
  if (!Array.isArray(cases)) {
    throw new Error(`${f}: expected a top-level array or {groups:[{cases:[]}]}`);
  }
  total += cases.length;
  for (const c of cases) {
    if (!c.id && !('sql' in c) && !c.name) throw new Error(`${f}: case missing id/sql/name`);
  }
  console.log(`[conformance] ${f}: ${cases.length} case(s)`);
}
console.log(`[conformance] ${total} total case(s) ready for Go/Rust cross-check`);
