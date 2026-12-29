// An absent declaration means provider defaults. Never synthesize a list from the plugin ID.
const labels = new Map([['tcp', 'TCP'], ['udp', 'UDP'], ['tcp+udp', 'TCP + UDP']]);

export function portProtocols(values) {
  if (!Array.isArray(values)) return [];
  return [...labels.keys()].filter((protocol) => values.includes(protocol));
}

export function protocolLabel(value) {
  return labels.get(String(value || '').toLowerCase()) || '未上报';
}

export function mappingPayload(item) {
  return {
    name: item.name,
    sport: item.sport.trim(),
    dport: Number(item.dport),
    ...(item.protocol ? { protocol: item.protocol } : {}),
  };
}
