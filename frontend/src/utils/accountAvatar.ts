type AvatarAccount = { avatar_url?: string; avatar?: string; qq?: string | number };

export function avatarSource(account?: AvatarAccount | null) {
  const image = account?.avatar_url?.trim() || account?.avatar?.trim();
  if (image) return image;
  const qq = String(account?.qq ?? '').trim();
  return /^\d+$/.test(qq) ? `https://q1.qlogo.cn/g?b=qq&nk=${qq}&s=100` : '';
}
