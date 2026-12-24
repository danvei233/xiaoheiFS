import test from 'node:test';
import assert from 'node:assert/strict';
import { validationRule, tablePage } from '../src/ui/contracts.ts';

test('TDesign receives explicit validation failures, including async user-facing messages', async () => {
  const valid = validationRule(async (_, value) => {
    if (value !== 'match') throw new Error('两次输入不一致');
  });
  assert.equal(await valid('match'), true);
  assert.deepEqual(await valid('wrong'), { result: false, message: '两次输入不一致' });
  assert.deepEqual(await validationRule(() => Promise.reject('格式错误'))(''), { result: false, message: '格式错误' });
});
test('only page local data, never slice already paged API responses again', () => {
  const rows = Array.from({ length: 25 }, (_, i) => i);
  assert.deepEqual(tablePage(rows, { pageSize: 10, current: 3 }), [20, 21, 22, 23, 24]);
  assert.deepEqual(tablePage([42, 43], { pageSize: 10, current: 4, total: 32 }), [42, 43]);
  assert.deepEqual(tablePage(rows, false), rows);
});
