#!/usr/bin/env node
// The frozen G1 evidence verifies historical bytes. This check verifies the
// current v5 public schemas and SDK against the one approved UI extension.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));
const frozen = 'docs/项目计划书v1/项目计划v1.2/evidence/g1-frozen-inputs';
const read = (file) => readFileSync(resolve(root, file), 'utf8');
for (const name of ['plugin-v5-package-shape-v1.schema.json', 'plugin-v5-manifest-v1.schema.json']) {
  const current = JSON.parse(read('docs/api/' + name));
  const old = JSON.parse(read(frozen + '/' + name));
  assert.deepEqual(current.definitions.ui.properties.isolation, { const: 'opaque' }, name);
  delete current.definitions.ui.properties.isolation;
  assert.deepEqual(current, old, name + ' must preserve the frozen v1 contract apart from optional opaque isolation');
}

const ts = createRequire(resolve(root, 'sdk/typescript/package.json'))('typescript');
const freezeDTO = read(frozen + '/plugin-v5-package-shape.ts');
const currentDTO = read('sdk/typescript/src/plugin-v5-package-shape.ts');
function publicShapeTypes(source, dropIsolation) {
  const file = ts.createSourceFile('shape.ts', source, ts.ScriptTarget.ESNext, true);
  assert.equal(file.parseDiagnostics.length, 0);
  const scanner = ts.createScanner(ts.ScriptTarget.ESNext, true, ts.LanguageVariant.Standard, source);
  const tokens = [];
  for (let token = scanner.scan(); token !== ts.SyntaxKind.EndOfFileToken; token = scanner.scan()) {
    tokens.push(scanner.getTokenText());
  }
  if (dropIsolation) {
    const index = tokens.indexOf('isolation');
    assert.notEqual(index, -1, 'missing opaque UI isolation in SDK');
    assert.deepEqual(tokens.splice(index, 5), ['isolation', '?', ':', '"opaque"', ';']);
  }
  // Formatting may add a final separator to members in a multiline type.
  return tokens.filter((token, index) => token !== ';' || tokens[index + 1] !== '}');
}
assert.deepEqual(publicShapeTypes(currentDTO, true), publicShapeTypes(freezeDTO, false),
  'current SDK shape adds only the optional opaque UI isolation field');
console.log('G1 current compatibility: 2 schemas and the TypeScript package shape preserve the v1 contract');
