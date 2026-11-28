#!/usr/bin/env node
// Language-neutral conformance case loader. Go/Rust conformance runners read
// the same files and must produce byte-identical output for every case.
import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';

const DIR = new URL('../conformance', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const files = readdirSync(DIR).filter(f => f.endsWith('.json'));
let total = 0;
for (const f of files) {
  const cases = JSON.parse(readFileSync(join(DIR, f), 'utf8'));
  total += cases.length;
  for (const c of cases) {
    if (!c.id && !('sql' in c)) throw new Error(`${f}: case missing id/sql`);
  }
  console.log(`[conformance] ${f}: ${cases.length} case(s)`);
}
console.log(`[conformance] ${total} total case(s) ready for Go/Rust cross-check`);
