import test from 'node:test';
import assert from 'node:assert/strict';
import { homeFields } from '../src/components/portal/cms.ts';
import { heroSlides } from '../src/components/portal/cms.ts';
import { banners } from '../src/components/portal/content.js';

test('edit an existing homepage without adding sample customers, stats or prices', () => {
  const legacy = { buttons: [{ text: '开通', url: '/register' }], label: '留存字段' };
  const hero = homeFields('hero', legacy);
  assert.deepEqual(hero.stats, []);
  assert.deepEqual(hero.cards, []);
  assert.equal(hero.label, '留存字段');
  assert.equal(hero.primary_button_text, '开通');
  assert.deepEqual(heroSlides(banners, legacy), heroSlides(banners, hero));
  assert.equal(
    homeFields('products', {}).items.some((item) => item.price),
    false,
  );
  assert.deepEqual(homeFields('products', { items: [] }).items, []);
  assert.deepEqual(homeFields('features', {}).items, []);
});
test('independent drafts, preservation of explicit custom fields', () => {
  const one = homeFields('products', {});
  one.items[0].title = '自定义产品';
  assert.notEqual(homeFields('products', {}).items[0].title, '自定义产品');
  const edited = homeFields('hero', { primary_cta_url: '/docs', primary_cta_text: '文档', title: '自定义站点' });
  assert.equal(edited.title1, '自定义站点');
  assert.equal(edited.primary_button_link, '/docs');
  assert.equal(edited.primary_button_text, '文档');
});
