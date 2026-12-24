import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';
import ts from 'typescript';

const sha = 'b'.repeat(40);
const id = 'a00391e8-c943-4d12-8acd-6259789f9804';
const destination = 'alice/photos';
const path = 'reviews/' + id + '.png';
const raw = 'https://raw.githubusercontent.com/alice/photos/' + sha + '/' + path;
function load(name, context = {}) {
  const source = readFileSync('src/pages/admin/settings/' + name + '.ts', 'utf8');
  const { outputText } = ts.transpileModule(source, { compilerOptions: {
    module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022,
  }});
  const exports = {};
  runInNewContext(outputText, { exports, URL, ...context });
  return exports;
}
function client({ secure = true, repo = {}, status = 201 } = {}) {
  const calls = [];
  const api = load('reviewImages', {
    window: { isSecureContext: secure },
    fetch: async (url, options) => {
      calls.push({ url, ...options });
      if (options.method === 'PUT') return { ok: status === 201, status,
        json: async () => ({ commit: { sha }, content: { download_url: 'https://other.invalid' } }) };
      return { ok: true, json: async () => ({ private: false, full_name: destination, ...repo }) };
    },
    FileReader: class {
      readAsDataURL() { this.result = 'data:image/png;base64,QUJD'; this.onload(); }
    },
  });
  return { ...api, calls };
}
const file = { type: 'image/png', name: 'sensitive-name.png', size: 3 };

test('review image goes directly to a public GitHub repo and is pinned to the returned commit', async () => {
  const c = client();
  const dest = c.imageRepository('alice', 'photos');
  assert.equal(dest, destination);
  await c.checkRepository('test', dest);
  assert.equal(await c.uploadImage('test', dest, path, file), raw);
  assert.deepEqual(c.calls.map(x => x.url), ['https://api.github.com/repos/alice/photos',
    'https://api.github.com/repos/alice/photos/contents/' + path]);
  for (const call of c.calls) {
    assert.equal(call.headers.Authorization, 'Bearer test');
    assert.equal(call.redirect, 'error');
    assert.equal(call.credentials, 'omit');
    assert.equal(call.referrerPolicy, 'no-referrer');
  }
  assert.equal(JSON.parse(c.calls[1].body).content, 'QUJD');
  assert.ok(!c.calls[1].body.includes(file.name));
});

test('reject private repositories, mismatched owners, invalid paths and insecure origins', async () => {
  for (const repo of [{ private: true }, { full_name: 'bob/photos' }, { archived: true }]) {
    const c = client({ repo });
    await assert.rejects(c.checkRepository('test', destination));
    assert.equal(c.calls.length, 1);
  }
  const c = client({ secure: false });
  await assert.rejects(c.checkRepository('test', destination));
  for (const name of ['../other', 'a/b', 'a?token', '..', '', '.'])
    assert.throws(() => c.imageRepository('alice', name));
  assert.equal(c.calls.length, 0);
});

test('failed writes do not fall back to the site uploader', async () => {
  const c = client({ status: 403 });
  await assert.rejects(c.uploadImage('test', destination, path, file), /权限/);
  assert.equal(c.calls.length, 1);
  assert.equal(new URL(c.calls[0].url).origin, 'https://api.github.com');
  const component = readFileSync('src/pages/admin/settings/MarketReviews.vue', 'utf8');
  assert.doesNotMatch(component, /uploadFile|\/uploads\/|图片将上传本站|图片存放在本站/);
});

test('review cards only embed pinned GitHub gallery links and preserve attachment syntax', () => {
  const { fragments } = load('reviewMedia');
  const render = url => fragments('![图片](' + url + ')', 'https://example.invalid')[0].image;
  assert.equal(render(raw), raw);
  for (const value of [raw.replace(sha, 'main'), raw.replace('.com/', '.com.evil/'),
    raw + '?query', raw.replace('.png', '.svg'), raw.replace('/reviews/', '/other/')])
    assert.equal(render(value), undefined);
});

test('GitHub Add files HTML, Markdown and the bare attachment URL work without a gallery token', () => {
  const { attachmentUrl } = load('reviewMedia');
  const url = 'https://github.com/user-attachments/assets/6850428d-11c7-4247-b5f1-8420417b413a';
  for (const text of [url, '![photo](' + url + ')', '<img width="1080" height="2376" alt="test.png"\n src="' + url + '" />'])
    assert.equal(attachmentUrl(text), url);
  for (const text of [url + '?token=1', url.replace('github.com', 'github.com.evil'), '<img data-src="' + url + '"/>', 'notes ' + url, url + ' ' + url])
    assert.equal(attachmentUrl(text), '');
});
