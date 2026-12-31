import test from 'node:test';
import assert from 'node:assert/strict';
import { adminPage } from '../src/router/adminPage.ts';

test('custom admin prefix, list + detail pages and unknown paths', () => {
  assert.deepEqual(adminPage('/myPrivateRoot/tickets/73'), { key: 'tickets/:id', id: '73' });
  assert.deepEqual(adminPage('/admin/probes/12/'), { key: 'probes/:id', id: '12' });
  assert.deepEqual(adminPage('/newPath/cms/blocks'), { key: 'cms/blocks', id: '' });
  assert.equal(adminPage('/newPath/probes/abc').id, '');
  assert.equal(adminPage('/newPath/tickets/1/more').id, '');
  assert.equal(adminPage('/newPath/probes/13?').id, '');
  assert.equal(adminPage('/newPath/').key, '');
});

test('instance actions follow capabilities without printing administrator diagnostics to customers', async () => {
  const { readFile } = await import('node:fs/promises');
  const view = await readFile(new URL('../src/pages/console/VpsDetail.vue', import.meta.url), 'utf8');
  assert.equal(view.includes('not_supported_reasons'), false);
  assert.equal(view.includes('当前实例不支持的功能'), false);
  assert.ok(view.includes("supports(v.value, 'refund') && '申请退款'"));
  assert.ok(view.includes('allowResize(v.value, site.settings)'));
});
