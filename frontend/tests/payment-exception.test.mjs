import test from 'node:test';
import assert from 'node:assert/strict';
import { refundAllowed } from '../src/pages/admin/settings/paymentException.ts';

const receipt = { id: 1, amount_cents: 8500, can_refund: true, reason: 'late_payment', trade_no: 'TRADE-0005', status: 'manual' };

test('exception refunds require server eligibility and the exact transaction number', () => {
  assert.equal(refundAllowed(receipt, receipt.trade_no), true);
  for (const text of ['', 'TRADE-0005 ', 'trade-0005', '0005', undefined]) {
    assert.equal(refundAllowed(receipt, text), false);
  }
  for (const changed of [{ can_refund: false }, { reason: 'amount_mismatch' }, { reason: 'approval_unknown' }, { amount_cents: 0 }, { trade_no: '' },
    { status: 'refunding' }, { status: 'refund_unknown' }, { status: 'refunded' }]) {
    const data = { ...receipt, ...changed };
    assert.equal(refundAllowed(data, data.trade_no), false);
  }
});
