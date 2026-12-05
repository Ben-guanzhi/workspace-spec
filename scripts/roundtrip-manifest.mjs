#!/usr/bin/env node
// Gate: extension manifest contract integrity (ADR-001 / roadmap P1 T1.5).
//
//   1. schema fixtures  — every valid/ sample passes, every invalid/ sample is
//                          rejected by schema/extension-manifest.schema.json;
//   2. structure        — schema and proto/extension/v1/extension.proto expose
//                          the same leaf fields and the same enum value sets
//                          (no hand-written pair table: both sides are read
//                          from the contract files by the same parser the
//                          generators use);
//   3. value round-trip — each valid sample goes schema-JSON -> proto-JSON ->
//                          schema-JSON and comes back byte-equal.
//
// Dependency-free on purpose: the schema validator below is a small
// draft-2020-12 subset covering exactly the keywords this schema uses.
//
// Usage: node scripts/roundtrip-manifest.mjs [--verbose]
import { readFileSync, readdirSync } from 'node:fs';
import { join, dirname, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseAll } from './proto-common.mjs';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..');
const SCHEMA = join(ROOT, 'schema', 'extension-manifest.schema.json');
const PROTO = join(ROOT, 'proto');
const FIXTURES = join(ROOT, 'schema', 'fixtures', 'extension-manifest');
const ROOT_MESSAGE = 'ExtensionManifest';
const verbose = process.argv.includes('--verbose');

// The one declared structural difference between the two contracts (see the
// header of extension.proto). Everything else must line up by name.
const RELOCATIONS = [
  { schema: 'spec.host', proto: 'spec.host.versionRange' },
  { schema: 'spec.protocol', proto: 'spec.host.protocol' },
];

let failed = 0;
const fail = (msg) => { console.error(`[manifest] FAIL ${msg}`); failed++; };

// ---------- 1. minimal JSON Schema (2020-12 subset) validator ----------
const schemaCache = new Map();
function loadSchema(file) {
  if (!schemaCache.has(file)) schemaCache.set(file, JSON.parse(readFileSync(file, 'utf8')));
  return schemaCache.get(file);
}
// Resolves "#/$defs/x" and "other.schema.json#/$defs/y"; sibling keywords of a
// $ref still apply (allowed in 2020-12).
function resolve(ref, baseFile) {
  const [file, ptr] = ref.split('#');
  const doc = file ? loadSchema(join(dirname(baseFile), file)) : loadSchema(baseFile);
  let node = doc;
  for (const seg of ptr.split('/').filter(Boolean)) node = node[seg];
  return { node, file: file ? join(dirname(baseFile), file) : baseFile };
}
const TYPE = {
  string: (v) => typeof v === 'string',
  boolean: (v) => typeof v === 'boolean',
  object: (v) => v !== null && typeof v === 'object' && !Array.isArray(v),
  array: (v) => Array.isArray(v),
  integer: (v) => Number.isInteger(v),
  number: (v) => typeof v === 'number',
  null: (v) => v === null,
};
function typeOf(v) {
  if (v === null) return 'null';
  if (Array.isArray(v)) return 'array';
  return typeof v;
}
const deepEqual = (a, b) => JSON.stringify(a) === JSON.stringify(b);

function validate(schema, value, file, path, out) {
  if (schema.$ref) {
    const { node, file: f } = resolve(schema.$ref, file);
    const { $ref, ...rest } = schema;
    validate(node, value, f, path, out);
    validate(rest, value, file, path, out);
    return;
  }
  if (schema.type && !TYPE[schema.type](value)) { out.push(`${path}: expected ${schema.type}, got ${typeOf(value)}`); return; }
  if (schema.enum && !schema.enum.some((e) => deepEqual(e, value))) out.push(`${path}: ${JSON.stringify(value)} is not one of ${JSON.stringify(schema.enum)}`);
  if ('const' in schema && !deepEqual(schema.const, value)) out.push(`${path}: expected const ${JSON.stringify(schema.const)}, got ${JSON.stringify(value)}`);
  if (typeof value === 'string') {
    if (schema.pattern && !new RegExp(schema.pattern).test(value)) out.push(`${path}: ${JSON.stringify(value)} does not match /${schema.pattern}/`);
    if (schema.minLength != null && value.length < schema.minLength) out.push(`${path}: shorter than minLength ${schema.minLength}`);
    if (schema.maxLength != null && value.length > schema.maxLength) out.push(`${path}: longer than maxLength ${schema.maxLength}`);
  }
  if (TYPE.object(value)) {
    for (const r of schema.required ?? []) if (!(r in value)) out.push(`${path}: missing required property "${r}"`);
    for (const [k, v] of Object.entries(value)) {
      const p = `${path}.${k}`;
      if (schema.properties?.[k]) validate(schema.properties[k], v, file, p, out);
      else if (schema.additionalProperties === false) out.push(`${p}: unknown property`);
      else if (schema.additionalProperties) validate(schema.additionalProperties, v, file, p, out);
    }
    for (const [k, deps] of Object.entries(schema.dependentRequired ?? {})) {
      if (k in value) for (const d of deps) if (!(d in value)) out.push(`${path}: "${k}" requires "${d}"`);
    }
  }
  if (Array.isArray(value)) {
    if (schema.minItems != null && value.length < schema.minItems) out.push(`${path}: fewer than minItems ${schema.minItems}`);
    if (schema.maxItems != null && value.length > schema.maxItems) out.push(`${path}: more than maxItems ${schema.maxItems}`);
    if (schema.uniqueItems) {
      const seen = new Set(value.map((v) => JSON.stringify(v)));
      if (seen.size !== value.length) out.push(`${path}: items are not unique`);
    }
    if (schema.items) value.forEach((v, i) => validate(schema.items, v, file, `${path}[${i}]`, out));
  }
  for (const sub of schema.allOf ?? []) validate(sub, value, file, path, out);
  for (const key of ['anyOf', 'oneOf']) {
    if (!schema[key]) continue;
    const passes = schema[key].map((sub) => { const e = []; validate(sub, value, file, path, e); return e; }).filter((e) => e.length === 0).length;
    if (passes === 0 || (key === 'oneOf' && passes > 1)) out.push(`${path}: ${key} not satisfied (${passes} matching branch(es))`);
  }
  if (schema.not) { const e = []; validate(schema.not, value, file, path, e); if (e.length === 0) out.push(`${path}: must not match "not"`); }
  if (schema.if) {
    const e = [];
    validate(schema.if, value, file, path, e);
    validate(e.length === 0 ? schema.then ?? {} : schema.else ?? {}, value, file, path, out);
  }
}

// ---------- naming rules shared by structure + value round-trip ----------
const camel = (s) => s.replace(/_([a-z0-9])/g, (_, c) => c.toUpperCase());
const snake = (s) => s.replace(/([a-z0-9])([A-Z])/g, '$1_$2').toLowerCase();
// Enum literal <-> proto enum value: "fs:read-config" <-> PERMISSION_FS_READ_CONFIG.
const norm = (s) => String(s).toLowerCase().replace(/[^a-z0-9]+/g, '_');
const enumPrefix = (enumName) => enumName.replace(/([a-z0-9])([A-Z])/g, '$1_$2').toUpperCase() + '_';
const literalOf = (enumName, raw) => raw.slice(enumPrefix(enumName).length);
const normLiteral = (enumName, raw) => norm(literalOf(enumName, raw));

// ---------- 2. structure: schema leaves <-> proto leaves ----------
function schemaLeaves(schema, file, path, out, seen = new Set()) {
  if (schema.$ref) {
    const { node, file: f } = resolve(schema.$ref, file);
    if (seen.has(schema.$ref)) return;
    schemaLeaves(node, f, path, out, new Set([...seen, schema.$ref]));
    return;
  }
  if (schema.enum) out.set(path, { kind: 'enum', values: schema.enum });
  else if ('const' in schema) out.set(path, { kind: typeof schema.const });
  else if (schema.type === 'array') schemaLeaves(schema.items, file, `${path}[]`, out, seen);
  else if (schema.type === 'object') for (const [k, sub] of Object.entries(schema.properties ?? {})) schemaLeaves(sub, file, `${path}.${k}`, out, seen);
  else out.set(path, { kind: schema.type });
  return out;
}
function protoLeaves(all, typeName, path, out) {
  if (all.enums[typeName]) {
    out.set(path, { kind: 'enum', enum: typeName, values: all.enums[typeName].map((v) => v.raw) });
  } else if (all.messages[typeName]) {
    for (const f of all.messages[typeName]) protoLeaves(all, f.type, `${path}.${camel(f.json)}${f.repeated ? '[]' : ''}`, out);
  } else out.set(path, { kind: ftype(all, typeName) });
  return out;
}
const SCALARS = { string: 'string', bool: 'boolean' };
function ftype(all, typeName) { return SCALARS[typeName] ?? typeName; }

function checkStructure() {
  const schema = loadSchema(SCHEMA);
  const s = schemaLeaves(schema, SCHEMA, '', new Map());
  const all = parseAll(PROTO);
  const p = protoLeaves(all, ROOT_MESSAGE, '', new Map());
  const relocated = new Map(RELOCATIONS.map((r) => [r.proto, r.schema]));
  const enumLits = new Map();
  const protoPaths = new Set();
  for (const [path, leaf] of p) {
    const sp = relocated.get(path.slice(1)) ?? path.slice(1);
    protoPaths.add(sp);
    const sl = s.get(`.${sp}`);
    if (!sl) { fail(`proto field "${path.slice(1)}" has no schema counterpart`); continue; }
    if (sl.kind !== leaf.kind) { fail(`"${sp}": schema type ${sl.kind} vs proto type ${leaf.kind}`); continue; }
    if (sl.kind !== 'enum') continue;
    const viaSchema = sl.values.map((v) => norm(v)).sort();
    const viaProto = leaf.values.map((raw) => normLiteral(leaf.enum, raw)).filter((v) => v !== 'unspecified').sort();
    if (JSON.stringify(viaSchema) !== JSON.stringify(viaProto)) fail(`"${sp}": enum mismatch schema=${JSON.stringify(sl.values)} proto=${leaf.values.join(',')}`);
    // Spelling used on the schema side for each normalized enum value, so the
    // value round-trip can restore "fs:read-config" from PERMISSION_FS_READ_CONFIG.
    let lits = enumLits.get(leaf.enum);
    if (!lits) enumLits.set(leaf.enum, (lits = new Map()));
    for (const v of sl.values) {
      if (lits.has(norm(v)) && lits.get(norm(v)) !== v) fail(`"${sp}": literals ${lits.get(norm(v))} and ${v} normalize to the same value`);
      lits.set(norm(v), v);
    }
  }
  for (const path of s.keys()) {
    const sp = path.slice(1);
    if (!protoPaths.has(sp)) fail(`schema field "${sp}" has no proto counterpart`);
  }
  for (const r of RELOCATIONS) {
    if (!s.has(`.${r.schema}`) || !p.has(`.${r.proto}`)) fail(`relocation ${r.schema} <-> ${r.proto} no longer exists on both sides`);
  }
  return { all, enumLits };
}

// ---------- 3. value round-trip ----------
const isEnumField = (all, typeName) => !!all.enums[typeName];

function toProto(all, typeName, value) {
  if (!all.enums[typeName] && !all.messages[typeName]) return value; // scalar passthrough
  if (all.enums[typeName]) {
    const hit = all.enums[typeName].find((v) => normLiteral(typeName, v.raw) === norm(value));
    if (!hit) throw new Error(`no proto value for ${typeName}.${value}`);
    return hit.raw;
  }
  const fields = all.messages[typeName];
  const out = {};
  for (const f of fields) {
    const key = camel(f.json);
    if (!(key in value)) continue;
    const v = value[key];
    out[f.json] = Array.isArray(v) ? v.map((item) => toProto(all, f.type, item)) : toProto(all, f.type, v);
  }
  for (const k of Object.keys(value)) if (!fields.some((f) => camel(f.json) === k)) throw new Error(`unknown key ${k} for ${typeName}`);
  return out;
}
function fromProto(all, typeName, value) {
  if (!all.enums[typeName] && !all.messages[typeName]) return value; // scalar passthrough
  if (all.enums[typeName]) {
    const lit = enumLits.get(typeName)?.get(normLiteral(typeName, value));
    if (!lit) throw new Error(`no schema literal for ${typeName}.${value}`);
    return lit;
  }
  const out = {};
  for (const f of all.messages[typeName]) {
    if (!(f.json in value)) continue;
    const v = value[f.json];
    out[camel(f.json)] = Array.isArray(v) ? v.map((item) => fromProto(all, f.type, item)) : fromProto(all, f.type, v);
  }
  return out;
}
function relocateIn(doc) {
  const { host, protocol, ...rest } = doc.spec;
  return { ...doc, spec: { ...rest, host: { versionRange: host, ...(protocol ? { protocol } : {}) } } };
}
function relocateOut(doc) {
  const { host, ...rest } = doc.spec;
  const spec = { host: host.versionRange, ...rest };
  if ('protocol' in host) spec.protocol = host.protocol;
  // Restore the contract's field order so the comparison is order-insensitive by
  // construction (deepEqual on parsed JSON), not by luck.
  return { ...doc, spec };
}
const sorted = (v) => Array.isArray(v) ? v.map(sorted) : (v && typeof v === 'object') ? Object.fromEntries(Object.keys(v).sort().map((k) => [k, sorted(v[k])])) : v;

// ---------- run ----------
const { all, enumLits } = checkStructure();

const schema = loadSchema(SCHEMA);
// Cases of conformance/extension-lifecycle.json whose runner is "schema" are
// executed here, so the declarative file and this gate cannot drift apart.
const CASES = join(ROOT, 'conformance', 'extension-lifecycle.json');
let schemaCases = 0;
for (const g of JSON.parse(readFileSync(CASES, 'utf8')).groups) {
  for (const c of g.cases) {
    if (c.runner !== 'schema') continue;
    const doc = JSON.parse(readFileSync(join(ROOT, c.input.fixture.replaceAll('/', sep)), 'utf8'));
    const errs = [];
    validate(schema, doc, SCHEMA, c.name, errs);
    const rejected = errs.length > 0;
    if ((c.expect === 'accept') === rejected) fail(`conformance case "${c.name}": expected ${c.expect}, got ${rejected ? 'reject' : 'accept'}`);
    else schemaCases++;
  }
}
let validOk = 0, invalidOk = 0;
// --extra-dir <dir>: validate real manifests from a product (e.g. the built-in
// extensions of TableProGo) against the schema and through the value
// round-trip, so shipped manifests cannot drift from the contract either.
let extraOk = 0;
const extraIdx = process.argv.indexOf('--extra-dir');
if (extraIdx !== -1) {
  const dir = process.argv[extraIdx + 1];
  for (const f of readdirSync(dir).filter((x) => x.endsWith('.json')).sort()) {
    const doc = JSON.parse(readFileSync(join(dir, f), 'utf8'));
    const errs = [];
    validate(schema, doc, SCHEMA, f, errs);
    if (errs.length) { fail(`extra/${f} rejected: ${errs[0]}`); continue; }
    try {
      const back = relocateOut(fromProto(all, ROOT_MESSAGE, toProto(all, ROOT_MESSAGE, relocateIn(doc))));
      if (JSON.stringify(sorted(back)) !== JSON.stringify(sorted(doc))) fail(`extra/${f} round-trip mismatch`);
      else extraOk++;
    } catch (e) { fail(`extra/${f} round-trip: ${e.message}`); }
  }
}
for (const f of readdirSync(join(FIXTURES, 'valid')).filter((x) => x.endsWith('.json')).sort()) {
  const doc = JSON.parse(readFileSync(join(FIXTURES, 'valid', f), 'utf8'));
  const errs = [];
  validate(schema, doc, SCHEMA, f, errs);
  if (errs.length) { fail(`valid/${f} rejected: ${errs[0]}`); continue; }
  validOk++;
  try {
    const back = relocateOut(fromProto(all, ROOT_MESSAGE, toProto(all, ROOT_MESSAGE, relocateIn(doc))));
    if (JSON.stringify(sorted(back)) !== JSON.stringify(sorted(doc))) fail(`valid/${f} round-trip mismatch`);
    else if (verbose) console.log(`[manifest] round-trip ok: valid/${f}`);
  } catch (e) { fail(`valid/${f} round-trip: ${e.message}`); }
}
for (const f of readdirSync(join(FIXTURES, 'invalid')).filter((x) => x.endsWith('.json')).sort()) {
  const doc = JSON.parse(readFileSync(join(FIXTURES, 'invalid', f), 'utf8'));
  const errs = [];
  validate(schema, doc, SCHEMA, f, errs);
  if (errs.length === 0) fail(`invalid/${f} was ACCEPTED`);
  else { invalidOk++; if (verbose) console.log(`[manifest] rejected invalid/${f}: ${errs[0]}`); }
}

const leaves = protoLeaves(all, ROOT_MESSAGE, '', new Map()).size;
if (failed) {
  console.error(`[manifest] FAILED: ${failed} problem(s)`);
  process.exit(1);
}
console.log(`[manifest] OK: structure aligned (${leaves} proto leaves, ${RELOCATIONS.length} declared relocations), ${validOk} valid accepted, ${invalidOk} invalid rejected, ${schemaCases} schema-runner conformance cases, ${extraOk} extra manifests`);
