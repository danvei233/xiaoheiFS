// README lives alongside manifest.json. Resolve assets against the selected release,
// not the admin origin or a mutable default branch.
export function readmeImage(src: string, repo: string, commit: string, category: string, id: string): string {
  if (!src || /[\x00-\x1f\\]/.test(src) || src.startsWith('//')) return '';
  if (/^https:\/\/github\.com\/user-attachments\/assets\/[0-9a-f-]{36}$/i.test(src)) return src;
  const project = /^https:\/\/github\.com\/([\w.-]+\/[\w.-]+)$/.exec(repo)?.[1];
  if (!project || !/^[a-f0-9]{40}$/i.test(commit) || !/^[\w-]+$/.test(category) || !/^[\w-]+$/.test(id))
    return '';
  const root = 'https://raw.githubusercontent.com/' + project + '/' + commit + '/';
  const blob = repo + '/blob/';
  if (src.startsWith(blob)) src = 'https://raw.githubusercontent.com/' + project + '/' + src.slice(blob.length);
  const base = src.startsWith('/') ? root : root + 'plugins/' + category + '/' + id + '/';
  try {
    const url = new URL(src.replace(/^\//, ''), base);
    if (url.origin !== 'https://raw.githubusercontent.com' || url.username || url.password) return '';
    if (!url.href.startsWith(root) && !src.startsWith('https://raw.githubusercontent.com/' + project + '/')) return '';
    if (!url.pathname.startsWith('/' + project + '/') || !/\.(png|jpe?g|webp|gif|avif)$/i.test(url.pathname)) return '';
    url.search = '';
    url.hash = '';
    return url.href;
  } catch {
    return '';
  }
}
