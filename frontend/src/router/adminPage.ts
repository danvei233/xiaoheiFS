// Admin URLs are resolved by the catch-all route, which has no named :id.
export function adminPage(path: string) {
  const key = path.split('/').filter(Boolean).slice(1).join('/');
  const detail = /^(tickets|probes)\/(\d+)$/.exec(key);
  return detail ? { key: detail[1] + '/:id', id: detail[2] } : { key, id: '' };
}
