// A snapshot may contain only image or addon metadata. Fall back per field
// to the instance DTO so the list, details and resize dialog stay consistent.
export function vpsSpec(instance: Record<string, unknown> | null) {
  const row = instance ?? {};
  let raw = row.spec ?? row.Spec ?? row.spec_json ?? row.SpecJSON;
  if (typeof raw === "string") {
    try {
      raw = JSON.parse(raw);
    } catch {
      raw = null;
    }
  }
  const spec = (raw && typeof raw === "object" ? raw : {}) as Record<string, unknown>;
  return {
    cpu: spec.cpu ?? spec.cores ?? spec.CPU ?? spec.Cores ?? row.cpu ?? row.CPU ?? 0,
    memory_gb: spec.memory_gb ?? spec.mem_gb ?? spec.MemoryGB ?? row.memory_gb ?? row.MemoryGB ?? 0,
    disk_gb: spec.disk_gb ?? spec.DiskGB ?? row.disk_gb ?? row.DiskGB ?? 0,
    bandwidth_mbps: spec.bandwidth_mbps ?? spec.BandwidthMB ?? spec.bandwidth ?? row.bandwidth_mbps ?? row.BandwidthMB ?? null
  };
}
