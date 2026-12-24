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
