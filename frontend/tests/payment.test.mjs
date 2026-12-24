import test from 'node:test';
import assert from 'node:assert/strict';
import { paymentAction, paymentPhase, paymentDeadline, timeLeft } from '../src/pages/console/payment.ts';

test('QR accepts existing WeChat and EZPay payloads plus the common QR field', () => {
  const code = 'weixin://wxpay/bizpayurl?pr=demo';
  assert.deepEqual(paymentAction({ extra: { pay_kind: 'qr', code_url: code } }), { kind: 'qr', code });
  assert.equal(paymentAction({ extra: { pay_type: 'qr', qr_code: code } }).code, code);
  assert.equal(paymentAction({ pay_url: 'https://qr.alipay.com/demo', extra: { pay_kind: 'qr' } }).kind, 'qr');
  assert.equal(paymentAction({ extra: { qr_code: 'https://checkout.example/demo' } }).kind, 'qr');
});

test('only explicit web and payment protocols are accepted', () => {
  const url = 'https://pay.example/submit?x=demo';
  assert.equal(paymentAction({ pay_url: url }).url, url);
  for (const scheme of ['weixin://dl/business/?ticket=demo', 'alipays://platformapi/startapp?appId=demo']) {
    assert.equal(paymentAction({ extra: { pay_kind: 'urlscheme', urlscheme: scheme } }).url, scheme);
  }
  for (const value of ['javascript:alert(1)', 'data:text/html,demo', 'js\tcript://a', '//evil.test', '/admin', 'https://site@evil.test', 'file:///etc', 'intent://anything', 'https://', 'http://gateway.example']) {
    assert.equal(paymentAction({ pay_url: value }), null);
    assert.equal(paymentAction({ extra: { pay_kind: 'urlscheme', urlscheme: value } }), null);
    assert.equal(paymentAction({ extra: { qr_code: value } }), null);
  }
  assert.equal(paymentAction({ extra: { pay_kind: 'jsapi' }, pay_url: url }), null);
});

test('structured forms only allow HTTPS POST with plain payment fields', () => {
  const form = { action: 'https://pay.example/submit.php', method: 'POST', fields: { name: '订单 & 套餐', sign: 'demo' } };
  const action = value => paymentAction({ extra: { pay_type: 'form', form: JSON.stringify(value) } });
  assert.deepEqual(action(form), { kind: 'form', url: form.action, fields: form.fields });
  for (const invalid of [{ action: 'http://gateway.test' }, { action: 'javascript:alert(1)' }, { method: 'GET' }, { fields: { submit: 'x' } }, { fields: { name: {} } }, { fields: {} }]) {
    assert.equal(action({ ...form, ...invalid }), null);
  }
});

test('JSAPI exposes only validated bridge parameters', () => {
  const params = { appId: 'wxapp', timeStamp: '1234567890', nonceStr: 'random', package: 'prepay_id=demo', signType: 'RSA', paySign: 'demo' };
  const result = paymentAction({ extra: { pay_kind: 'jsapi', jsapi_params_json: JSON.stringify({ ...params, unsafe: 'x' }) } });
  assert.deepEqual(result, { kind: 'jsapi', params });
  assert.equal(paymentAction({ extra: { pay_type: 'jsapi', jsapi: '{' } }), null);
  assert.equal(paymentAction({ extra: { pay_type: 'jsapi', jsapi: '{}' } }), null);
});

test('server state determines settlement and a fresh payment requires an eligible state', () => {
  assert.equal(paymentPhase({ paid: true, status: 'expired' }), 'paid');
  for (const status of ['paid', 'review', 'closed', 'expired', 'failed', 'unknown', 'creating', 'pending']) {
    assert.equal(paymentPhase({ status }), status);
  }
  assert.equal(paymentPhase({ status: 'pending_payment' }), 'pending');
  assert.equal(paymentPhase({ status: 'unexpected' }), 'unknown');
  assert.equal(paymentPhase({}), 'unknown');
});

test('absolute Unix deadline survives tab suspension and never goes negative', () => {
  assert.equal(paymentDeadline({ expires_at: 1700000100 }), 1700000100000);
  assert.equal(paymentDeadline({ extra: { expires_at: '1700000100' } }), 1700000100000);
  assert.equal(paymentDeadline({}), null);
  assert.equal(timeLeft(1700000100000, 1700000000001), '01:40');
  assert.equal(timeLeft(1700000100000, 1700000100500), '00:00');
});
