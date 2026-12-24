// Use actual routes when pre-filling the CMS editor.
import { banners as slides } from '../../web/content.js';
export { products } from '../../web/content.js';
export const banners = slides.map(slide => ({
  ...slide, action: slide.action === 'buy' ? '/console/buy' : slide.action === '#products' ? '/products' : slide.action,
}));
