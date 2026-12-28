// The instance address can already contain the default SSH/RDP port.
export function mappedAddress(address, login, port) {
  const source = String(address || login || '').trim();
  if (!source || source === '-') return '-';
  if (source.includes('://')) return address || '-';
  const host = source.replace(/^(\[[^\]]+\]|[^:]+):\d+(?:-\d+)?$/, '$1');
  const value = String(port ?? '').trim();
  if (!/^\d+(?:-\d+)?$/.test(value)) return address || host;
  return (host.includes(':') && !host.startsWith('[') ? '[' + host + ']' : host) + ':' + value;
}

export function sampleValues(data) {
  const metric = (raw) => raw != null && raw !== '' && Number.isFinite(+raw) && +raw >= 0 ? +raw : null;
  const mbps = (bytes) => metric(bytes) == null ? null : Number(((Number(bytes) * 8) / 1000000).toFixed(3));
  return [
    metric(data.cpu), metric(data.memory),
    mbps(data.bytes_in ?? data.in_bytes ?? data.rx_bytes ?? data.in),
    mbps(data.bytes_out ?? data.out_bytes ?? data.tx_bytes ?? data.out),
    metric(data.storage),
  ];
}
