import DOMPurify from 'dompurify';
import { siteLink } from '../portal/cms';
export const validLink = (value) => !!siteLink(value);
export function imageURL(value) {
  return validLink(value) || /^data:image\/(?:jpeg|webp|png|gif);base64,[a-z0-9+/=]+$/i.test(value || '');
}
export function cleanArticle(html) {
  const fragment = DOMPurify.sanitize(html || '', {
    RETURN_DOM_FRAGMENT: true,
    ALLOWED_TAGS:
      'p div br span strong em b u i s del code pre blockquote h1 h2 h3 h4 h5 h6 ul ol li hr a img table thead tbody th tr td sub sup'.split(
        ' ',
      ),
    ALLOWED_ATTR: ['style', 'src', 'href', 'alt', 'title', 'start', 'colspan', 'rowspan'],
    ALLOW_DATA_ATTR: false,
  });
  for (const el of fragment.querySelectorAll('[style]')) {
    const align = el.style.textAlign;
    el.removeAttribute('style');
    if (['center', 'left', 'right', 'justify'].includes(align)) el.style.textAlign = align;
  }
  for (const el of fragment.querySelectorAll('a')) {
    const url = el.getAttribute('href');
    if (!validLink(url)) el.removeAttribute('href');
    else {
      el.rel = 'noopener noreferrer';
      el.target = '_blank';
    }
  }
  for (const img of fragment.querySelectorAll('img')) if (!imageURL(img.getAttribute('src'))) img.remove();
  const wrapper = document.createElement('div');
  wrapper.append(fragment);
  return wrapper.innerHTML;
}
