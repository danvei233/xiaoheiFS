import assert from 'node:assert/strict';
import test from 'node:test';
import {
  catalogTypes,
  addonRange,
  cartTotal,
  preferredCycle,
  preferredPackage,
  purchaseTotal,
} from './purchase.ts';

test('tier links respect the current line and skip unavailable packages', () => {
  const basic = { id: 8, name: '基础型', capacity_remaining: -1 };
  const standard = { id: 1, name: '香港标准型', capacity_remaining: 2 };
  assert.equal(preferredPackage([standard, basic], 'standard'), standard);
  assert.equal(preferredPackage([basic, standard], '1'), standard);
  assert.equal(preferredPackage([basic, { ...standard, capacity_remaining: 0 }], 'standard'), basic);
});

test('month links prefer an exact billing cycle and respect permitted quantities', () => {
  const monthly = { id: 1, months: 1, min_qty: 2, max_qty: 6 };
  const quarter = { id: 3, months: 3, max_qty: 2 };
  assert.deepEqual(preferredCycle([monthly, quarter], 3), { cycle: quarter, qty: 1 });
  assert.deepEqual(preferredCycle([monthly, quarter], 6), { cycle: quarter, qty: 2 });
  assert.deepEqual(preferredCycle([monthly], 6), { cycle: monthly, qty: 6 });
  assert.deepEqual(preferredCycle([monthly], 12), { cycle: monthly, qty: 2 });
  assert.deepEqual(preferredCycle([], 1), { cycle: undefined, qty: 1 });
});

test('optional add-ons support zero, step alignment, upper bounds and disabled lines', () => {
  const range = addonRange(5, 17, 4, 64);
  assert.deepEqual(
    Array.from({ length: range.steps + 1 }, (_, i) => range.amount(i)),
    [0, 8, 12, 16],
  );
  assert.equal(addonRange(-1, 0, 0, 64).steps, 0);
  assert.equal(addonRange(0, 0, 0, 64).steps, 64);
});

test('round per instance before multiplying quantity, never multiply cart subtotals again', () => {
  assert.equal(purchaseTotal(29.99, 2.5, 2), 149.96);
  assert.equal(
    cartTotal([
      { qty: 2, amount: 149.96 },
      { qty: 3, amount: 12.03 },
    ]),
    161.99,
  );
});

test('editing a cart row keeps valid quantities and flags incompatible old rules', () => {
  const rule = addonRange(5, 17, 4, 64);
  assert.equal(rule.position(0), 0);
  for (const amount of [8, 12, 16]) assert.equal(rule.amount(rule.position(amount)), amount);
  for (const amount of [1, 4, 10, 18, 20]) assert.equal(rule.position(amount), null);
  assert.equal(addonRange(-1, 0, 0, 64).position(8), null);
});

test('legacy catalog can use type zero without reactivating disabled types', () => {
  const legacy = { goods_type_id: 0, active: true };
  assert.equal(catalogTypes([], [legacy])[0].id, 0);
  assert.deepEqual(catalogTypes([], [{ ...legacy, active: false }]), []);
  assert.deepEqual(catalogTypes([], [{ goods_type_id: 9 }]), []);
  assert.deepEqual(catalogTypes([{ id: 2, active: false }], [legacy]), []);
  assert.deepEqual(catalogTypes([{ id: 9, active: true }], [legacy]), [{ id: 9, active: true }]);
});
