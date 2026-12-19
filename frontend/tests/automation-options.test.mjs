import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { needsCatalogOptions } from "../src/utils/automationOptions.ts";

function properties(plugin) {
  const schema = new URL(`../../backend/plugins/automation/${plugin}/schemas/config.schema.json`, import.meta.url);
  return JSON.parse(readFileSync(schema, "utf8")).properties;
}

test("Lightboat and manual upstream IDs don't need a live catalog", () => {
  assert.equal(needsCatalogOptions(properties("lightboat"), false), false);
  assert.equal(needsCatalogOptions(properties("xiaohei_proxy"), true), false);
});
test("Dynamic selectors retain their upstream catalog", () => {
  assert.equal(needsCatalogOptions(properties("mofang_openapi"), false), true);
  assert.equal(needsCatalogOptions({ goods_type_id: {} }, false), true);
  assert.equal(needsCatalogOptions({ package_id: {} }, true), true);
});
