// Shared proto-subset parser for the workspace-spec generators (go/ts/rust).
// Single source so all three bindings see the same message/enum shape.
import { execFileSync } from 'node:child_process';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const ROOT = new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');

export function specCommit() {
  try {
    return execFileSync('git', ['rev-parse', 'HEAD'], { cwd: ROOT, encoding: 'utf8' }).trim();
  } catch {
    return process.env.WORKSPACE_SPEC_COMMIT || 'unknown';
  }
}

const camel = (s) => s.split('_').map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join('');
const pascal = (s) => camel(s.toLowerCase());
const scream = (s) => s.split('_').map((p) => p.toUpperCase()).join('_');

// jsonName converts a proto field name to the lowerCamelCase JSON spelling the
// kernel's own json tags use (e.g. is_primary_key -> isPrimaryKey).
const jsonName = (s) => {
  const parts = s.split('_');
  return parts[0] + parts.slice(1).map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join('');
};

// parseProto understands the subset used by proto/: messages, enums, fields
// (repeated/map/oneof). Returns {messages: {Name: [{name, type, json, oneof}]},
// enums: {Name: [{name, value}]}} in a language-neutral shape.
export function parseProto(text) {
  const out = { messages: {}, enums: {} };
  const src = text.replace(/\/\/[^\n]*/g, '');
  let m;
  const enumRe = /enum\s+(\w+)\s*\{([^}]*)\}/g;
  while ((m = enumRe.exec(src))) {
    const vals = [];
    for (const line of m[2].split('\n')) {
      const v = line.trim().match(/^(\w+)\s*=\s*(\d+)\s*;?/);
      // Go keeps the proto SCREAMING name; TS/Rust use the PascalCase form.
      if (v) vals.push({ name: camel(v[1]), pascal: pascal(v[1]), value: Number(v[2]), raw: v[1] });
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
    const pushField = (repeated, type, fname, oneof) => {
      const mapM = type.match(/^map<([\w.]+),\s*([\w.]+)>$/);
      fields.push({
        name: camel(fname),
        // JSON wire spelling follows the kernel's own tags and the proto field
        // names (lowerCamelCase only for field access names; JSON tags use the
        // proto spelling, matching dbcore). The round-trip conformance case pins
        // this against real kernel bytes across all three bindings.
        json: fname,
        rawJson: fname,
        repeated: !!repeated,
        isMap: !!mapM,
        mapKey: mapM ? mapM[1] : null,
        mapValue: mapM ? mapM[2] : null,
        type,
        oneof,
      });
    };
    for (const raw of body.split('\n')) {
      const line = raw.trim();
      if (!line || line.startsWith('option') || line.startsWith('reserved') || line.startsWith('oneof')) continue;
      const mm = line.match(/^map<[^>]+>\s+(\w+)\s*=\s*(\d+)\s*;/);
      if (mm) { pushField(false, line.match(/^(map<[^>]+>)/)[1], mm[1]); continue; }
      const f = line.match(/^(repeated\s+)?([\w.]+)\s+(\w+)\s*=\s*(\d+)\s*;/);
      if (f) pushField(f[1], f[2], f[3]);
    }
    const oneofRe = /oneof\s+(\w+)\s*\{([^}]*)\}/g;
    let o;
    while ((o = oneofRe.exec(body))) {
      for (const raw of o[2].split('\n')) {
        const f = raw.trim().match(/^([\w.]+)\s+(\w+)\s*=\s*(\d+)\s*;/);
        if (f) pushField(false, f[1], `${name}_${f[2]}`, o[1]);
      }
    }
    out.messages[name] = fields;
  }
  return out;
}

// listProtos returns every .proto under dir (including versioned subdirs such
// as proto/extension/v1/), as sorted forward-slash paths relative to dir.
// Flat files keep their bare names, so their relative order is unchanged.
export function listProtos(protoDir, prefix = '') {
  const out = [];
  for (const entry of readdirSync(protoDir, { withFileTypes: true })) {
    const rel = prefix ? `${prefix}/${entry.name}` : entry.name;
    if (entry.isDirectory()) out.push(...listProtos(join(protoDir, entry.name), rel));
    else if (entry.name.endsWith('.proto')) out.push(rel);
  }
  return out.sort();
}

// parseAll reads every .proto in dir (recursively) and merges into one shape.
export function parseAll(protoDir) {
  const all = { messages: {}, enums: {} };
  for (const file of listProtos(protoDir)) {
    const parsed = parseProto(readFileSync(join(protoDir, file), 'utf8'));
    Object.assign(all.messages, parsed.messages);
    Object.assign(all.enums, parsed.enums);
  }
  return all;
}

export { camel, jsonName, pascal, scream, ROOT };
// Proto value name <-> wire literal ("net:db" <-> PERMISSION_NET_DB). Keys are the
// SCREAMING proto names (the Go constants); out[name][raw] = literal. for every proto
// enum that a JSON Schema enumerates. The schema is the single source of the
// literal spelling (same matching rule as roundtrip-manifest.mjs); no pair
// table is written by hand anywhere.
export function enumWireLiterals(protoDir = join(ROOT, 'proto'), schemaDir = join(ROOT, 'schema')) {
  const norm = (s) => String(s).toLowerCase().replace(/[^a-z0-9]+/g, '_');
  const prefix = (enumName) => enumName.replace(/([a-z0-9])([A-Z])/g, '$1_$2').toUpperCase() + '_';
  const schemaEnums = new Map();
  const walk = (node) => {
    if (!node || typeof node !== 'object') return;
    if (Array.isArray(node.enum) && node.enum.every((e) => typeof e === 'string')) {
      schemaEnums.set(JSON.stringify(node.enum.map(norm).sort()), node.enum);
      return;
    }
    for (const v of Object.values(node)) walk(v);
  };
  const visit = (dir) => readdirSync(dir, { withFileTypes: true }).forEach((e) => {
    if (e.isDirectory()) visit(join(dir, e.name));
    else if (e.name.endsWith('.json')) walk(JSON.parse(readFileSync(join(dir, e.name), 'utf8')));
  });
  visit(schemaDir);
  const out = {};
  for (const [name, vals] of Object.entries(parseAll(protoDir).enums)) {
    const p = prefix(name);
    // The proto *_UNSPECIFIED = 0 value has no literal: a schema never lists it.
    const key = JSON.stringify(vals.map((v) => norm(v.raw.slice(p.length))).filter((v) => v !== 'unspecified').sort());
    const lits = schemaEnums.get(key);
    if (!lits) continue;
    const byNorm = new Map(lits.map((lit) => [norm(lit), lit]));
    const pairs = vals.map((v) => [v.raw, byNorm.get(norm(v.raw.slice(p.length)))]).filter(([, lit]) => lit);
    if (pairs.length) out[name] = Object.fromEntries(pairs);
  }
  return out;
}
