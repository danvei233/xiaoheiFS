import test from 'node:test';
import assert from 'node:assert/strict';
import { mappingPayload, portProtocols, protocolLabel } from '../src/components/instances/portProtocols.js';

test('NAT options require explicit declaration, including combined mode', () => {
  assert.deepEqual(portProtocols(undefined), []);
  assert.deepEqual(portProtocols('tcp'), []);
  assert.deepEqual(portProtocols(['udp', 'tcp', 'udp', 'other']), ['tcp', 'udp']);
  assert.deepEqual(portProtocols(['tcp+udp']), ['tcp+udp']);
  assert.equal(protocolLabel('TCP+UDP'), 'TCP + UDP');
  assert.equal(protocolLabel(''), '未上报');
});

test('NAT keeps provider defaults and sends only a single protocol value', () => {
  const row = { name: 'DNS', sport: ' ', dport: '53' };
  const payload = { name: 'DNS', sport: '', dport: 53 };
  assert.deepEqual(mappingPayload(row), payload);
  for (const protocol of ['tcp', 'udp', 'tcp+udp']) {
    assert.deepEqual(mappingPayload({ ...row, protocol }), { ...payload, protocol });
  }
});
