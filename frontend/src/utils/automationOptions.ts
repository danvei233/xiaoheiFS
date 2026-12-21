// The options API resolves a saved goods type, never the unsaved picker value.
export function needsCatalogOptions(properties: Record<string, unknown>, manualGoodsType: boolean) {
  return [
    "line_id", "product_type_id", "upstream_goods_type_id",
    "package_id", "product_id", "billing_cycle", "cancel_type",
    ...(manualGoodsType ? [] : ["goods_type_id"]),
  ].some(field => !!properties[field]);
}

type Config = Record<string, any>;

export function connectorDefaults(plugin: string, properties: Config, config: Config): Config {
  if (!["mofang_openapi", "mofang_cloud", "xiaohei_proxy"].includes(plugin)) return config;
  const draft = { ...config };
  for (const [key, field] of Object.entries(properties)) {
    if (draft[key] == null && field.default !== undefined) draft[key] = field.default;
  }
  if (!config.base_url && config.catalog_namespace == null) {
    draft.catalog_namespace = ["mofang_cloud", "mofang_openapi", "xiaohei_proxy"].indexOf(plugin) + 1;
  }
  // Missing mode on previously configured instances means the original v1 API.
  if (plugin === "mofang_openapi" && !config.api_mode) draft.api_mode = config.base_url ? "v1" : "zjmf";
  if (plugin === "mofang_openapi" && !config.base_url && !config.zjmf_profile) {
    draft.zjmf_profile = "module";
  }
  if (plugin === "mofang_openapi" && draft.api_mode === "v1" && config.base_url && config.enable_create_host == null) {
    draft.enable_create_host = true;
  }
  return draft;
}

export function parseConfigTemplates(properties: Config, config: Config): Config {
  const draft = { ...config };
  for (const [key, field] of Object.entries(properties)) {
    if (field.type !== "object" || field.properties || typeof draft[key] !== "string") continue;
    const text = draft[key].trim();
    if (!text) {
      delete draft[key];
      continue;
    }
    try {
      const parsed = JSON.parse(text);
      if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) throw new Error();
      draft[key] = parsed;
    } catch {
      throw new Error((field.title || key) + " 需要填写有效的 JSON 对象");
    }
  }
  return draft;
}

// Never use a stored acknowledgement as input to a new editing session.
export function clearConfirmations(properties: Config, model: Config): Config {
  const draft = { ...model };
  for (const [key, field] of Object.entries(properties || {})) {
    if (field["x-confirm-for"]) delete draft[key];
  }
  return draft;
}

export function confirmationPending(properties: Config, model: Config): boolean {
  return Object.entries(properties || {}).some(([key, field]) => {
    const toggle = field["x-confirm-for"];
    if (!toggle || model?.[toggle] !== true) return false;
    const expected = field["x-confirm-text"];
    return typeof expected !== "string" || !expected || model[key] !== expected;
  });
}

// A saved PID restricts the catalog API itself. Keep a numeric field in that
// case, so operators can switch PID without publishing the whole catalog.
export function productSelectorOptions(plugin: string, savedPID: unknown, options: Array<{value: any; label: string}>) {
  if (plugin !== "mofang_openapi") return options;
  if (Number(savedPID) > 0 || options.length === 0) return [];
  return [{ value: 0, label: "0 - 全部可见商品" }, ...options.filter(p => Number(p.value) > 0)];
}
