import test from 'node:test';
import assert from 'node:assert/strict';
import { avatarSource } from '../src/utils/accountAvatar.ts';

test('account views prefer the profile image, then a stored custom avatar, then QQ', () => {
  const account = { avatar_url: ' /profile.png ', avatar: '/old.png', qq: '123456' };
  assert.equal(avatarSource(account), '/profile.png');
  assert.equal(avatarSource({ ...account, avatar_url: ' ' }), '/old.png');
  assert.equal(avatarSource({ qq: 123456 }), 'https://q1.qlogo.cn/g?b=qq&nk=123456&s=100');
});

test('missing profiles and malformed QQ numbers use the text fallback', () => {
  for (const account of [undefined, null, {}, { qq: 'abc&x=1' }, { avatar_url: '  ' }]) {
    assert.equal(avatarSource(account), '');
  }
});
