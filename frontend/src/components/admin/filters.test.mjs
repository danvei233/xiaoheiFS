import assert from 'node:assert/strict';
import test from 'node:test';
import dayjs from 'dayjs';
import { matchesRecord } from './filters.ts';

test('record search accepts numeric IDs and case-insensitive text, skipping missing fields', () => {
  const fields = [234, undefined, 'Instance-SH'];
  assert.ok(matchesRecord({ keyword: '234' }, fields));
  assert.ok(matchesRecord({ keyword: '  instance-sh  ' }, fields));
  assert.ok(!matchesRecord({ keyword: 'undefined' }, fields));
  assert.ok(!matchesRecord({ keyword: 'instance-hk' }, fields));
});

test('a date range includes both endpoints and combines with the keyword', () => {
  const filters = { keyword: 'order', range: [dayjs('2026-01-01'), dayjs('2026-01-02')] };
  assert.ok(matchesRecord(filters, ['order'], '2026-01-01T00:00:00'));
  assert.ok(matchesRecord(filters, ['order'], '2026-01-02T23:59:59'));
  assert.ok(!matchesRecord(filters, ['order'], '2026-01-03T00:00:00'));
  assert.ok(!matchesRecord(filters, ['order'], 'invalid'));
  assert.ok(!matchesRecord(filters, ['user'], '2026-01-01T12:00:00'));
  assert.ok(matchesRecord({ keyword: '', range: [] }, []));
});
