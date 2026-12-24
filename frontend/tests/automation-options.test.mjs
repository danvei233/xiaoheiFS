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

import { connectorDefaults, parseConfigTemplates } from "../src/utils/automationOptions.ts";

test("new integrations show working defaults without switching existing v1 instances", () => {
  const props = properties("mofang_openapi");
  assert.equal(connectorDefaults("mofang_openapi", props, {}).api_mode, "zjmf");
  assert.equal(connectorDefaults("mofang_openapi", props, {}).enable_create_host, false);
  const legacy = connectorDefaults("mofang_openapi", props, {base_url: "https://old.example", enable_catalog_sync: false});
  assert.equal(legacy.api_mode, "v1");
  assert.equal(legacy.enable_catalog_sync, false);
  assert.equal(legacy.enable_create_host, true);
  assert.equal(legacy.catalog_namespace, 0);
  const ids = ["mofang_openapi", "mofang_cloud", "xiaohei_proxy"].map(id =>
    connectorDefaults(id, properties(id), {}).catalog_namespace);
  assert.equal(new Set(ids).size, 3);
  assert.equal(connectorDefaults("mofang_cloud", properties("mofang_cloud"), {}).api_mode, "dcims");
  assert.equal(needsCatalogOptions(properties("mofang_cloud"), false), false);
});
test("catalog editor validates JSON template objects before saving", () => {
 const props = properties("mofang_openapi");
 const values = {configoption_template: '{"101":"{{cpu}}"}',customfield_template: {a:"b"},os_template:""};
 const parsed = parseConfigTemplates(props, values);
 assert.deepEqual(parsed.configoption_template, {"101":"{{cpu}}"});
 assert.deepEqual(parsed.customfield_template, {a:"b"});
 assert.equal(parsed.os_template, undefined);
 for(const value of ["[1]", "true", "{oops", "null"]){
    assert.throws(() => parseConfigTemplates(props, {os_template:value}), /JSON/);
 }
});

test("keep old ZJMF hosts on DCIM and use module requests for new accounts", () => {
  const props = properties("mofang_openapi");
  const host = { base_url: "https://old.example", api_mode: "zjmf" };
  assert.equal(connectorDefaults("mofang_openapi", props, {}).zjmf_profile, "module");
  assert.equal(connectorDefaults("mofang_openapi", props, host).zjmf_profile, "dcim");
  assert.equal(connectorDefaults("mofang_openapi", props, { ...host, zjmf_profile: "module_v1" }).zjmf_profile, "module_v1");
});

import {confirmationPending, clearConfirmations} from "../src/utils/automationOptions.ts";
test("finance refunds require a fresh exact statement, other plugins keep their own policy", () => {
  const fields=properties("mofang_openapi");
  const text="我已确认魔方退款行为可能会带来资源和财产损失，我愿承担所有后果且此行为和小黑财务无关。";
  assert.equal(fields.force_enable_refund.default,false);
  assert.equal(confirmationPending(fields,{}),false);
  for (const value of ["", text.slice(0,-1),text+" ",text+"\n", " "+text]) {
    assert.equal(confirmationPending(fields,{force_enable_refund:true,refund_confirmation:value}),true);
  }
  const model={force_enable_refund:true,refund_confirmation:text};
  assert.equal(confirmationPending(fields,model),false);
  assert.equal(confirmationPending(fields,clearConfirmations(fields,model)),true);
  assert.equal(confirmationPending(properties("lightboat"),{force_enable_refund:true}),false);
});

import { productSelectorOptions } from "../src/utils/automationOptions.ts";
test("ZJMF lets operators select the full catalog or replace a filtered PID", () => {
  const products = [{ value: 35, label: "35 - Ubuntu" }];
  const options = productSelectorOptions("mofang_openapi", 0, products);
  assert.deepEqual(options.map(p => p.value), [0, 35]);
  // A filtered upstream result cannot tell us which other PIDs are valid.
  assert.deepEqual(productSelectorOptions("mofang_openapi", 35, products), []);
  assert.deepEqual(productSelectorOptions("mofang_openapi", 0, []), []);
  assert.deepEqual(productSelectorOptions("other", 35, products), products);
});
