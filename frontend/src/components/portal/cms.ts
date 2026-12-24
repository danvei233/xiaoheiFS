import { banners, products } from './content.js';
import type { CMSBlock } from '@/services/types';

export function parseJson<T>(raw: unknown, fallback: T): T {
  try {
    const value = typeof raw === 'string' ? JSON.parse(raw) : raw;
    if (value && typeof value === 'object' && Array.isArray(value) === Array.isArray(fallback)) return value;
  } catch {
    // Older blocks can contain an empty string or invalid JSON.
  }
  return fallback;
}

export const list = (value: unknown): Record<string, any>[] =>
  Array.isArray(value) ? value.filter((x) => x && typeof x === 'object' && !Array.isArray(x)) : [];

export const strings = (value: unknown): string[] =>
  Array.isArray(value) ? value.filter((x) => typeof x === 'string' && x.trim()) : [];

// Undefined means the service is unavailable. An empty response means the editor hid every block.
export function published(rows: CMSBlock[] | undefined, fallback: string[]) {
  const blocks: CMSBlock[] = rows ?? fallback.map((type) => ({ type }));
  return blocks
    .filter((b) => b?.visible !== false && b?.type)
    .sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0))
    .map((b) => ({
      id: b.id ?? b.type,
      type: b.type,
      content: {
        ...(b.custom_html ? { html: b.custom_html } : {}),
        ...parseJson<Record<string, any>>(b.content_json, {}),
      } as Record<string, any>,
    }));
}

export function siteLink(raw: unknown): string {
  if (typeof raw !== 'string') return '';
  const url = raw.trim();
  if (!url || /[\u0000-\u001f\\]/.test(url) || url.startsWith('//')) return '';
  if (url.startsWith('/')) return url.replace(/^\/auth\/(login|register|forgot-password)(?=[?#]|$)/, '/$1');
  if (/^#[\w-]+$/.test(url)) return url;
  if (!/^https?:\/\//i.test(url)) return '';
  try {
    const parsed = new URL(url);
    return parsed.username || parsed.password ? '' : parsed.href;
  } catch {
    return '';
  }
}

export function heroSlides(defaults: Record<string, any>[], content: Record<string, any>) {
  const [first, ...rest] = defaults;
  const [primary, secondary] = list(content.buttons);
  return [
    {
      ...first,
      title: content.title1 || content.title || first.title,
      text: content.subtitle || first.text,
      action: siteLink(content.primary_button_link || content.primary_cta_url || primary?.url) || first.action,
      cta: content.primary_button_text || content.primary_cta_text || primary?.text || first.cta,
      more: siteLink(content.secondary_button_link || content.secondary_cta_url || secondary?.url),
      moreLabel: content.secondary_button_text || content.secondary_cta_text || secondary?.text,
    },
    ...rest,
  ];
}

/** Fields are cloned for each editing session. Never merge one customer's draft into the next block. */
export function homeFields(type: string, raw: Record<string, any> = {}): Record<string, any> {
  const content = parseJson<Record<string, any>>(JSON.stringify(raw), {});
  switch (type) {
    case 'hero': {
      const [slide] = heroSlides(banners, content);
      return {
        ...content,
        badge: content.badge || content.kicker || '',
        title1: slide.title,
        subtitle: slide.text,
        primary_button_text: slide.cta,
        primary_button_link: slide.action,
        secondary_button_text: slide.moreLabel || '',
        secondary_button_link: slide.more || '',
        cards: list(content.cards),
        typewriter_words: strings(content.typewriter_words),
        stats: list(content.stats || content.items),
      };
    }
    case 'features':
      return { title: '', badge: '', desc: '', ...content, items: list(content.items) };
    case 'products':
      return {
        badge: '',
        title: '热门云产品',
        ...content,
        items: Array.isArray(content.items)
          ? list(content.items)
          : products
              .slice(0, 3)
              .map(({ name, text, points, tag, desc }) => ({
                title: name,
                description: text,
                points: [...points],
                tag,
                desc,
                price: '',
              })),
      };
    case 'cta':
      return {
        title: '开启你的第一台云服务器',
        desc: '',
        button_text: '',
        button_link: '',
        ...content,
        features: strings(content.features),
      };
    case 'stats':
      return { ...content, items: list(content.items || content.stats) };
    default:
      return content;
  }
}
