import test from "node:test";
import assert from "node:assert/strict";
import { vpsSpec } from "../src/utils/vpsSpec.ts";

const machine = { cpu: 2, memory_gb: 4, disk_gb: 50, bandwidth_mbps: 5 };
test("VPS list, detail and resize share instance columns if spec is missing or incomplete", () => {
  for (const spec of [undefined, null, {}, "{}", "null", "invalid"]) {
    assert.deepEqual(vpsSpec({ ...machine, spec }), machine);
  }
  assert.deepEqual(vpsSpec({ ...machine, spec: { cores: 4, bandwidth: 0 } }),
    { ...machine, cpu: 4, bandwidth_mbps: 0 });
});
test("VPS supports legacy column names and string snapshots", () => {
  assert.deepEqual(vpsSpec({ CPU: 2, MemoryGB: 4, DiskGB: 50, SpecJSON: '{"BandwidthMB":5}' }), machine);
});
