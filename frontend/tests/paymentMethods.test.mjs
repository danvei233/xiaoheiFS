import test from 'node:test';
import assert from 'node:assert/strict';
import { paymentLabel, walletMethods } from '../src/utils/paymentMethod.ts';

test('payment labels localize historical keys while retaining custom channel names', () => {
  assert.equal(paymentLabel('approval', 'approval'), '人工审核');
  assert.equal(paymentLabel('balance', 'balance'), '余额支付');
  assert.equal(paymentLabel('ezpay.wxpay'), '微信支付（易支付）');
  assert.equal(paymentLabel('ezpay.qqpay'), 'QQ 钱包（易支付）');
  assert.equal(paymentLabel('example.pay', '其他渠道'), '其他渠道');
});

test('recharge options do not invent approval or allow balance or disabled methods', () => {
  assert.deepEqual(walletMethods([]), []);
  assert.deepEqual(walletMethods([
    { key: 'balance' }, { key: 'approval', enabled: false }, { key: 'ezpay.alipay' }
  ]), [{ key: 'ezpay.alipay', name: '支付宝（易支付）' }]);
  assert.deepEqual(walletMethods([{ key: 'approval' }]), [{ key: 'approval', name: '人工审核' }]);
});
