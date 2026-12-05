#!/usr/bin/env node
// Real (dependency-free) proto -> Go type generator for the workspace-spec
// proto subset used by this repo. Produces ONE compilable Go package so
// cross-proto references (e.g. capability.proto -> session.proto DatabaseKind)
// resolve without imports. Full protoc/protoc-gen-go wiring is a CI follow-up;
// this keeps the L0 contract-to-binding chain executable and verifiable offline.
import { readFileSync, writeFileSync, mkdirSync, readdirSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import { join, basename } from 'node:path';
import { listProtos, enumWireLiterals } from './proto-common.mjs';

const ROOT = new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const PROTO = join(ROOT, 'proto');
const OUT = join(ROOT, 'gen', 'go', 'spec');

let commit = 'unknown';
try {
  commit = execFileSync('git', ['rev-parse', 'HEAD'], { cwd: ROOT, encoding: 'utf8' }).trim();
} catch { /* not a git checkout */ }

const GOType = {
  string: 'string', bytes: '[]byte', bool: 'bool', int32: 'int32', int64: 'int64',
  uint32: 'uint32', uint64: 'uint64', double: 'float64', float: 'float32',
};
const goName = (s) => s.split('_').map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join('');
const enumName = (s) => s.split('_').map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join('_');

function parseProto(text) {
  const out = { messages: {}, enums: {} };
  const src = text.replace(/\/\/[^\n]*/g, '');
  let m;
  const enumRe = /enum\s+(\w+)\s*\{([^}]*)\}/g;
  while ((m = enumRe.exec(src))) {
    const vals = [];
    for (const line of m[2].split('\n')) {
      const v = line.trim().match(/^(\w+)\s*=\s*(\d+)\s*;?/);
      if (v) vals.push(`\t${enumName(v[1])} = ${v[2]}`);
    }
    out.enums[m[1]] = vals;
  }
  const msgRe = /message\s+(\w+)\s*\{/g;
  while ((m = msgRe.exec(src))) {
    const name = m[1];
    let depth = 1, i = msgRe.lastIndex;
    for (; i < src.length && depth > 0; i++) {
      if (src[i] === '{') depth++;
      else if (src[i] === '}') depth--;
    }
    const body = src.slice(msgRe.lastIndex, i - 1);
    const fields = [];
    const pushField = (prefix, type, fname, tag, oneof) => {
      let goType;
      const mapM = type.match(/^map<([\w.]+),\s*([\w.]+)>$/);
      if (mapM) goType = 'map[' + (GOType[mapM[1]] || mapM[1]) + ']' + (GOType[mapM[2]] || mapM[2]);
      else goType = GOType[type] || type;
      fields.push({ name: goName(fname), type: (prefix || '') + goType, json: fname, tag, oneof });
    };
    for (const raw of body.split('\n')) {
      const line = raw.trim();
      if (!line || line.startsWith('option') || line.startsWith('reserved') || line.startsWith('oneof')) continue;
      const mm = line.match(/^map<[^>]+>\s+(\w+)\s*=\s*(\d+)\s*;/);
      if (mm) { pushField('', line.match(/^(map<[^>]+>)/)[1], mm[1], mm[2]); continue; }
      const f = line.match(/^(repeated\s+)?([\w.]+)\s+(\w+)\s*=\s*(\d+)\s*;/);
      if (f) pushField(f[1] ? '[]' : '', f[2], f[3], f[4]);
    }
    const oneofRe = /oneof\s+(\w+)\s*\{([^}]*)\}/g;
    let o;
    while ((o = oneofRe.exec(body))) {
      for (const raw of o[2].split('\n')) {
        const f = raw.trim().match(/^([\w.]+)\s+(\w+)\s*=\s*(\d+)\s*;/);
        // Prefix with the enclosing message name so e.g. Value.null_value
        // becomes ValueNullValue and cannot collide with a nested message type.
        if (f) pushField('', f[1], `${name}_${f[2]}`, f[3], o[1]);
      }
    }
    out.messages[name] = fields;
  }
  return out;
}

mkdirSync(OUT, { recursive: true });
const all = { messages: {}, enums: {} };
for (const file of listProtos(PROTO)) {
  const parsed = parseProto(readFileSync(join(PROTO, file), 'utf8'));
  Object.assign(all.messages, parsed.messages);
  Object.assign(all.enums, parsed.enums);
}
const lines = [
  `// Code generated from workspace-spec @ ${commit}. DO NOT EDIT.`,
  'package spec',
  '',
  'import "strconv"',
  '',
];
// Enum name tables and String methods: a consumer that meets an enum as a
// wire literal ("net:db") needs the value<->name mapping at runtime.
const wire = enumWireLiterals(PROTO, join(ROOT, 'schema'));
const stringers = [];
const wireMaps = [];
for (const [name, vals] of Object.entries(all.enums)) {
  lines.push(`type ${name} int32`, 'const (', ...vals, ')', '');
  const names = vals.map((v) => v.trim().match(/^(\w+) = (\d+)$/)).filter(Boolean);
  lines.push(`// ${name}_name maps an enum value to its contract name.`, `var ${name}_name = map[int32]string{`);
  for (const [, nm, n] of names) lines.push(`\t${n}: ${JSON.stringify(nm)},`);
  lines.push('}', '');
  stringers.push(
    `// String returns the contract name of the value, or "Name(n)" when unknown.`,
    `func (v ${name}) String() string {`,
    `\tif n, ok := ${name}_name[int32(v)]; ok {`,
    '\t\treturn n',
    '\t}',
    `\treturn ${JSON.stringify(name + '(')} + strconv.Itoa(int(v)) + ")"`,
    '}', '',
  );
}
lines.push(...stringers);
// Wire literals for the enums a schema enumerates, in both directions, so a
// loader converts a manifest ("net:db") to the typed value without a hand map.
for (const [name, lits] of Object.entries(wire)) {
  const entries = Object.entries(lits);
  const header = (comment, decl) => [`// ${comment}`, `var ${decl}{`];
  wireMaps.push(
    ...header(`${name}_wire_name maps an enum value to its wire literal.`, `${name}_wire_name = map[${name}]string`),
    ...entries.map(([n, lit]) => `	${n}: ${JSON.stringify(lit)},`),
    '}', '',
    ...header(`${name}_value maps a wire literal to its enum value.`, `${name}_value = map[string]${name}`),
    ...entries.map(([n, lit]) => `	${JSON.stringify(lit)}: ${n},`),
    '}', '',
  );
}
lines.push(...wireMaps);
for (const [name, fields] of Object.entries(all.messages)) {
  lines.push(`type ${name} struct {`);
  for (const f of fields) {
    const omit = f.oneof ? ',omitempty' : '';
    lines.push(`\t${f.name} ${f.type} \`json:"${f.json}${omit}"\``);
  }
  lines.push('}', '');
}
writeFileSync(join(OUT, 'spec.go'), lines.join('\n'));
// The JSON Schema documents travel with the Go bindings so a consumer (the
// manifest loader in host-sdk) validates against the contract itself instead
// of a copy it would have to keep in sync.
const SCHEMA = join(ROOT, 'schema');
const schemaFiles = readdirSync(SCHEMA).filter((f) => f.endsWith('.json')).sort();
const schemaLines = [
  `// Code generated from workspace-spec @ ${commit}. DO NOT EDIT.`,
  'package spec',
  '',
  '// EmbeddedSchemas holds the JSON Schema documents of workspace-spec/schema,',
  '// keyed by file name.',
  'var EmbeddedSchemas = map[string]string{',
];
for (const f of schemaFiles) {
  schemaLines.push(`\t${JSON.stringify(f)}: ${JSON.stringify(readFileSync(join(SCHEMA, f), 'utf8'))},`);
}
schemaLines.push('}', '', '// EmbeddedSchema returns one embedded schema document, or "" when there is none.', 'func EmbeddedSchema(name string) string { return EmbeddedSchemas[name] }', '');
writeFileSync(join(OUT, 'schemas.go'), schemaLines.join('\n'));
writeFileSync(join(OUT, 'go.mod'), `module github.com/Ben-guanzhi/workspace-spec/gen/go/spec\n\ngo 1.26.0\n`);
// Keep generated Go canonical so `gofmt -l` is clean in CI.
try {
  execFileSync('gofmt', ['-w', join(OUT, 'spec.go'), join(OUT, 'schemas.go')], { stdio: 'ignore' });
} catch { /* gofmt not on PATH: generated code is still valid Go */ }
console.log(`[gen-go] spec.go @ ${commit.slice(0, 8)}: ${Object.keys(all.messages).length} messages, ${Object.keys(all.enums).length} enums`);
