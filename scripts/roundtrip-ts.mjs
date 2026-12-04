// Cross-language round-trip: a payload produced by the Go kernel must parse
// identically into the generated TS bindings. The Go side (conformance/go)
// writes the fixture; this script consumes it with the generated types.
// Usage: node roundtrip.mjs <fixture.json>
import { readFileSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = dirname(dirname(fileURLToPath(import.meta.url)));

// The generated module is TypeScript; strip types so plain node can import it.
// (tsc type-checks the source; this runtime check only needs the shapes as
// documented by the same file, so a tiny structural assertion set is enough.)
function checkRiskPayload(p) {
  const errors = [];
  const need = (cond, msg) => { if (!cond) errors.push(msg); };
  need(typeof p.level === 'string', 'risk.level must be string');
  need(typeof p.summary === 'string', 'risk.summary must be string');
  if (p.reasons !== undefined) need(Array.isArray(p.reasons), 'risk.reasons must be array');
  // omitempty: the kernel omits unboundedScan when false, so its absence is
  // meaningful (false), not drift.
  if (p.unboundedScan !== undefined) need(typeof p.unboundedScan === 'boolean', 'risk.unboundedScan must be boolean');
  // The kernel spells the wire fields exactly as dbcore's json tags do; the
  // generated TS interface (Risk in gen/ts/spec.ts) mirrors those tags.
  need(Object.keys(p).every(k => ['level', 'summary', 'reasons', 'unboundedScan'].includes(k)),
    'risk has unexpected fields — the TS binding and the kernel JSON drifted');
  return errors;
}

function checkPagePayload(p) {
  const errors = [];
  const need = (cond, msg) => { if (!cond) errors.push(msg); };
  need(Array.isArray(p.columns), 'page.columns must be array');
  for (const c of p.columns) {
    need(typeof c.name === 'string', 'column.name must be string');
    need(typeof c.type === 'string', 'column.type must be string');
    // JSON 键两种拼写（snake/proto 或 camel）由生成器保持；这里只要求字段存在。
    need(typeof c.is_primary_key === 'boolean' || typeof c.isPrimaryKey === 'boolean', 'column.is_primary_key must be boolean');
  }
  need(Array.isArray(p.rows), 'page.rows must be array');
  for (const row of p.rows) need(Array.isArray(row), 'row must be an array of values');
  need(p.hasMore === undefined || typeof p.hasMore === 'boolean', 'page.hasMore must be boolean');
  return errors;
}

// ContextPack：v3 #2 的上下文包形状。核心不是「字段齐不齐」，而是**裁断必须
// 可观测**——truncations 非空时，包就是明确不完整的；静默截断会让 agent 对
// 残缺结构产生错误确信，这是契约里最不能含糊的一条。
function checkContextPayload(p) {
  const errors = [];
  const need = (cond, msg) => { if (!cond) errors.push(msg); };
  need(Array.isArray(p.tables), 'context.tables must be array');
  for (const t of p.tables) {
    need(typeof t.name === 'string', 'context table.name must be string');
    need(Array.isArray(t.columns), 'context table.columns must be array');
    for (const c of t.columns) {
      need(typeof c.name === 'string', 'context column.name must be string');
      need(typeof c.type_name === 'string' || typeof c.typeName === 'string', 'context column.type_name must be string');
    }
    if (t.truncated_columns !== undefined) {
      need(typeof t.truncated_columns === 'number' && t.truncated_columns >= 0,
        'context table.truncated_columns must be a non-negative number');
    }
  }
  need(typeof p.estimated_tokens === 'number', 'context.estimated_tokens must be a number');
  need(p.estimated_tokens >= 0, 'context.estimated_tokens must be non-negative');
  // 裁断可观测：数组必须存在（空数组 = 完整，缺字段 = 契约违约）。
  need(Array.isArray(p.truncations), 'context.truncations must always be an array (empty = complete)');
  for (const tr of p.truncations ?? []) {
    need(typeof tr.reason === 'string', 'truncation.reason must be string');
    need(Array.isArray(tr.affected), 'truncation.affected must be array');
  }
  if (p.schema_fingerprint !== undefined) {
    need(typeof p.schema_fingerprint === 'string', 'context.schema_fingerprint must be string');
  }
  return errors;
}

const fixturePath = process.argv[2];
if (!fixturePath) {
  console.error('usage: node roundtrip.mjs <fixture.json>');
  process.exit(2);
}
const fixture = JSON.parse(readFileSync(fixturePath, 'utf8'));

// Cross-check the fixture against the generated TS source: every JSON key the
// kernel emits must appear as a field of the generated interface. The wire key
// is the proto spelling (snake_case); the interface field is lowerCamelCase.
const ts = readFileSync(join(ROOT, 'gen', 'ts', 'spec.ts'), 'utf8');
const camel = (s) => s.split('_').map((p, i) => (i === 0 ? p : p.charAt(0).toUpperCase() + p.slice(1))).join('');
function assertInterfaceHas(iface, keys) {
  const m = ts.match(new RegExp(`export interface ${iface} \\{([\\s\\S]*?)\\n\\}`));
  if (!m) return [`gen/ts/spec.ts has no interface ${iface}`];
  const errs = [];
  for (const k of keys) {
    const field = camel(k);
    if (!m[1].includes(field)) errs.push(`interface ${iface} lacks field ${field} (wire ${k})`);
  }
  return errs;
}

let errors = [];
for (const risk of fixture.risks ?? []) {
  errors.push(...checkRiskPayload(risk));
  errors.push(...assertInterfaceHas('Risk', Object.keys(risk)));
}
for (const page of fixture.pages ?? []) {
  errors.push(...checkPagePayload(page));
  const colKeys = page.columns.length ? Object.keys(page.columns[0]) : [];
  errors.push(...assertInterfaceHas('Column', colKeys));
}
for (const ctx of fixture.contexts ?? []) {
  errors.push(...checkContextPayload(ctx));
  // 表/列的 wire 键必须能在生成接口里找到（防生成器与契约漂移）。
  const tableKeys = ctx.tables?.length ? Object.keys(ctx.tables[0]) : [];
  errors.push(...assertInterfaceHas('TableSummary', tableKeys));
  const colKeys = ctx.tables?.[0]?.columns?.length ? Object.keys(ctx.tables[0].columns[0]) : [];
  errors.push(...assertInterfaceHas('ColumnSummary', colKeys));
}

if (errors.length) {
  console.error('[roundtrip] FAILED:');
  for (const e of errors) console.error('  -', e);
  process.exit(1);
}
const ctxCount = fixture.contexts?.length ?? 0;
console.log(`[roundtrip] OK: ${fixture.risks?.length ?? 0} risk + ${fixture.pages?.length ?? 0} page + ${ctxCount} context payloads match gen/ts shapes`);
