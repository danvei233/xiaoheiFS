import type { View, Review } from './market';
import type { PluginListItem } from '@/services/types';

// Memory only. Never reuse another login's installation or market state.
class PluginCache {
  view?: View;
  checked = 0;
  reviews: Record<string, Review[]> = {};
  installed?: PluginListItem[];
  listed = 0;
}
let key: string | undefined;
let cache = new PluginCache();
export function forSession(token: string) {
  if (!token || key !== token) {
    cache = new PluginCache();
    key = token;
  }
  return cache;
}
