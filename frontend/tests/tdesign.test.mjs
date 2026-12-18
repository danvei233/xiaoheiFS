import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { parse } from '@vue/compiler-sfc';
test('all entry points, pages and shared controls use a single design system', () => {
  const files = readdirSync('src', { recursive: true }).filter((f) => /\.(vue|ts|css)$/.test(f));
  for (const file of files) {
    const source = readFileSync('src/' + file, 'utf8');
    assert.doesNotMatch(source, /<a-[a-z]|ant-design-vue|@ant-design\/|\.ant-[a-z]/, file);
    if (file.endsWith('.vue')) assert.deepEqual(parse(source).errors, [], file);
  }
  const lock = JSON.parse(readFileSync('package-lock.json'));
  assert.equal(lock.packages['node_modules/ant-design-vue'], undefined);
});

// Check the actual registry. A component's runtime name may differ from its
// template name (e.g. Table). Vite still builds an unresolved tag.
test('all TDesign tags resolve and form submissions respect the validation result', async () => {
  const ts = (await import('typescript')).default;
  const { runInNewContext } = await import('node:vm');
  const registry = readFileSync('src/ui/index.ts', 'utf8');
  const { outputText } = ts.transpileModule(registry, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  });
  const exports = {};
  const imports = new Proxy({}, { get: (_, key) => String(key) });
  runInNewContext(outputText, { exports, require: () => imports });
  const registered = new Map();
  exports.registerConsoleUI({ component: (tag, value) => registered.set(tag, value) });
  assert.equal(registered.get('TTable'), 'Table');
  for (const file of readdirSync('src', { recursive: true }).filter((f) => f.endsWith('.vue'))) {
    const { descriptor } = parse(readFileSync('src/' + file, 'utf8'));
    const template = descriptor.template?.content || '';
    assert.doesNotMatch(template, /<t-avatar\b[^>]*\s(?::|v-bind:)?src=/, file + " must use the TDesign Avatar image prop");
    for (const [, tag] of template.matchAll(/<(t-[a-z-]+)(?=[\s/>])/g)) {
      const name = tag.replace(/(^|-)([a-z])/g, (_, __, ch) => ch.toUpperCase());
      assert.ok(registered.has(name), file + ' uses unregistered ' + tag);
    }
    for (const [, attrs] of template.matchAll(/<t-form\s+((?:[^">]|"[^"]*")*)>/g)) {
      assert.match(attrs, /:data="/, file);
      if (attrs.includes('@submit=')) assert.match(attrs, /validateResult\s*===\s*true/, file);
    }
  }
});
