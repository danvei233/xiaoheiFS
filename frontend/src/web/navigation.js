export const validLink = (value) => {
  if (typeof value !== 'string' || /[\\\s\u0000-\u001f]/.test(value)) return false;
  if (/^\/(?!\/)/.test(value)) return true;
  try {
    return /^https?:\/\//i.test(value) && !!new URL(value).host;
  } catch {
    return false;
  }
};
export const defaults = ['zh-CN', 'en-US'].flatMap((lang, i) =>
  ['/products', '/solutions', '/activities', '/docs'].map((url, n) => ({
    lang,
    url,
    label: [
      ['产品', '解决方案', '最新活动', '文档与支持'],
      ['Products', 'Solutions', 'Activities', 'Docs'],
    ][i][n],
    target: '_self',
    enabled: true,
  })),
);
export function menuFor(items, lang) {
  return items.filter((x) => x.enabled !== false && (!x.lang || x.lang === lang));
}
