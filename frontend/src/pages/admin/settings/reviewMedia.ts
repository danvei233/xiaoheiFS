// Do not render arbitrary GitHub HTML. Preserve text and allow only the
// GitHub attachments, immutable gallery images and legacy uploads.
export type Fragment = { text?: string; image?: string; external?: string };
const attachment = /^https:\/\/github\.com\/user-attachments\/assets\/[a-fA-F0-9]{8}(?:-[a-fA-F0-9]{4}){3}-[a-fA-F0-9]{12}$/;
const gallery = /^https:\/\/raw\.githubusercontent\.com\/[a-z\d-]{1,39}\/[a-z\d_.-]{1,100}\/[a-f\d]{40}\/reviews\/[a-f\d]{8}-(?:[a-f\d]{4}-){3}[a-f\d]{12}\.(?:jpeg|png|webp|gif)$/i;
// GitHub's Add files editor copies HTML on mobile and Markdown on some clients.
// Extract just the attachment, never insert the copied HTML into the DOM.
export function attachmentUrl(text: string) {
  const value = text.trim();
  const src = /^<img(?:\s[^<>]*?)?\s+src\s*=\s*["']([^"'<>\s]+)["'][^<>]*>$/i.exec(value)?.[1]
    || /^!\[[^\]\n]*\]\(([^\s()<>]+)\)$/.exec(value)?.[1]
    || value;
  return attachment.test(src) ? src : '';
}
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
    if (!attachment.test(src) && !gallery.test(src) && !upload) continue;
    if (match.index > last) out.push({ text: body.slice(last, match.index) });
    if (upload && url.origin !== origin) out.push({ external: url.href });
    else out.push({ image: src });
    last = match.index + match[0].length;
  }
  if (last < body.length) out.push({ text: body.slice(last) });
  return out;
}
