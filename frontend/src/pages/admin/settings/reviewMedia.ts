// Do not render arbitrary GitHub HTML. Preserve text and allow only the
// attachment syntax and local uploads emitted by this editor.
export type Fragment = { text?: string; image?: string; external?: string };
const attachment = /^https:\/\/github\.com\/user-attachments\/assets\/[a-fA-F0-9-]{36}$/;
const uploadPath = /^\/uploads\/\d{8}\/\d{6}_[a-f0-9]{12}\.(?:jpe?g|gif|webp|png)$/;
export function fragments(body: string, origin: string) {
  const out: Fragment[] = [];
  const pattern =
    /<img\s+[^<>]*?\bsrc\s*=\s*["'](https:\/\/[^"'<>\s]+)["'][^<>]*>|!\[[^\]\n]*\]\((https?:\/\/[^\s()<>]+)\)/gi;
  let last = 0;
  for (const match of body.matchAll(pattern)) {
    const src = match[1] || match[2];
    let url: URL;
    try {
      url = new URL(src);
    } catch {
      continue;
    }
    const upload = uploadPath.test(url.pathname) && !url.search && !url.hash && !url.username && !url.password;
    if (!attachment.test(src) && !upload) continue;
    if (match.index > last) out.push({ text: body.slice(last, match.index) });
    if (upload && url.origin !== origin) out.push({ external: url.href });
    else out.push({ image: src });
    last = match.index + match[0].length;
  }
  if (last < body.length) out.push({ text: body.slice(last) });
  return out;
}
