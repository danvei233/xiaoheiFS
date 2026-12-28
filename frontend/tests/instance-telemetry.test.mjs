import test from 'node:test';
import assert from 'node:assert/strict';
import { mappedAddress, sampleValues } from '../src/components/instances/telemetry.js';

test('NAT endpoint uses the row port, never the default login port', () => {
  assert.equal(mappedAddress('', '192.0.2.7:43643', '47000'), '192.0.2.7:47000');
  assert.equal(mappedAddress('', '192.0.2.7:43643', '43643'), '192.0.2.7:43643');
  assert.equal(mappedAddress('', '192.0.2.7:43643', ''), '192.0.2.7');
  assert.equal(mappedAddress('', '2001:db8::1', '80'), '[2001:db8::1]:80');
  assert.equal(mappedAddress('', '[2001:db8::1]:22', '8080'), '[2001:db8::1]:8080');
  assert.equal(mappedAddress('proxy.example.com:88', '192.0.2.2', '88'), 'proxy.example.com:88');
  assert.equal(mappedAddress('', 'example.com', '100-102'), 'example.com:100-102');
});
test('absent data stays distinct from zero', () => {
  assert.deepEqual(sampleValues({cpu: 11, memory: 16, bytes_in: 125000, bytes_out: 0, storage: -1}),
    [11, 16, 1, 0, null]);
  assert.deepEqual(sampleValues({cpu: 0, memory: -1, bytes_in: -1, bytes_out: -1}),
    [0, null, null, null, null]);
});
