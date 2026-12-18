import test from 'node:test';
import assert from 'node:assert/strict';
import { published, siteLink, list, strings, parseJson } from '../src/components/portal/cms.ts';

test('CMS ordering, visibility and content isolation', () => {
  const rows = [
    { type: 'products', sort_order: 3, content_json: '{"items":[null,{"price":0}]}' },
    { type: 'features', sort_order: 2, visible: false },
    { type: 'hero', sort_order: 1, content_json: 'invalid' },
  ];
  const result = published(rows, ['hero', 'features', 'products', 'cta']);
  assert.deepEqual(
    result.map((b) => b.type),
    ['hero', 'products'],
  );
  assert.deepEqual(result[0].content, {});
  assert.equal(list(result[1].content.items)[0].price, 0);
  assert.deepEqual(published([], ['hero']), []);
  assert.equal(published(undefined, ['hero'])[0].type, 'hero');
  assert.equal(rows[0].type, 'products');
  assert.deepEqual(strings([{}, 'GPU', null]), ['GPU']);
  assert.deepEqual(parseJson('{"foo":"bar"}', []), []);
});
test('CMS links keep history routes and disallow unsafe schemes and protocol-relative URLs', () => {
  assert.equal(siteLink('/auth/register?invite=1'), '/register?invite=1');
  assert.equal(siteLink('/console/buy'), '/console/buy');
  assert.equal(siteLink('https://example.org/docs'), 'https://example.org/docs');
  for (const input of [
    'javascript:alert(1)',
    'data:text/html,test',
    '//host',
    '/\\host',
    ' https://user:pass@x.test',
    {},
    null,
  ])
    assert.equal(siteLink(input), '');
});
import { heroSlides } from '../src/components/portal/cms.ts';
test('CMS hero covers both stored formats and keeps subsequent scenes', () => {
  const defaults = [
    { title: '初始', text: '原文', cta: '选购', action: '/console/buy' },
    { title: '芯片' },
    { title: '地球' },
  ];
  const seeded = heroSlides(defaults, { buttons: [{ text: '开始', url: '/auth/register' }] });
  assert.equal(seeded[0].action, '/register');
  assert.equal(seeded[1].title, '芯片');
  const edited = heroSlides(defaults, {
    title1: '自定义',
    primary_button_link: 'javascript:bad',
    secondary_button_link: '/help',
  });
  assert.equal(edited[0].title, '自定义');
  assert.equal(edited[0].action, '/console/buy');
  assert.equal(edited[0].more, '/help');
  assert.equal(defaults[0].title, '初始');
});
