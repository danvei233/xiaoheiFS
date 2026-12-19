// The options API resolves a saved goods type, never the unsaved picker value.
export function needsCatalogOptions(properties: Record<string, unknown>, manualGoodsType: boolean) {
  return [
    "line_id", "product_type_id", "upstream_goods_type_id",
    "package_id", "product_id", "billing_cycle", "cancel_type",
    ...(manualGoodsType ? [] : ["goods_type_id"]),
  ].some(field => !!properties[field]);
}
