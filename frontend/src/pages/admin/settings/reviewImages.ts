// Send the reviewer's files directly to GitHub. Never use the admin HTTP client.
export const defaultImageRepo = 'xiaoheifs-review-images';

export function imageRepository(viewer: string, name: string) {
  const repo = name.trim();
  if (!/^[a-z\d-]{1,39}$/i.test(viewer) || !/^[a-z\d_.-]{1,100}$/i.test(repo) || /^\.{1,2}$/.test(repo))
    throw Error('请填写自己 GitHub 账号下的公开仓库名，无需填写网址');
  return viewer + '/' + repo;
}

async function github(token: string, endpoint: string, body?: string) {
  if (!window.isSecureContext) throw Error('请使用 HTTPS 打开管理台');
  const response = await fetch('https://api.github.com/repos/' + endpoint, {
    method: body ? 'PUT' : 'GET',
    redirect: 'error',
    credentials: 'omit',
    referrerPolicy: 'no-referrer',
    cache: 'no-store',
    headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' },
    body,
  }).catch(() => { throw Error('GitHub 图床连接失败，请检查仓库后重试'); });
  if (!response.ok) {
    if (response.status === 404) throw Error('找不到 GitHub 图床，请检查仓库名、可见性和令牌授权范围');
    if ([401, 403].includes(response.status)) throw Error('请检查图床令牌对该仓库的 Contents 读写权限和 GitHub 请求额度');
    throw Error('GitHub 图床请求失败（' + response.status + '），请检查仓库和分支写入规则');
  }
  return response.json();
}

export async function checkRepository(token: string, repo: string) {
  const data = await github(token, repo);
  if (data.private !== false || (data.visibility && data.visibility !== 'public') ||
      data.archived || data.disabled || data.full_name?.toLowerCase() !== repo.toLowerCase())
    throw Error('图床必须是当前 GitHub 账号下可写的公开仓库');
  if (data.permissions?.push === false) throw Error('图床令牌缺少该仓库的 Contents 写入权限');
}

export function imageUrl(repo: string, path: string, commit: string) {
  return 'https://raw.githubusercontent.com/' + repo + '/' + commit + '/' + path;
}

export async function uploadImage(token: string, repo: string, path: string, file: File) {
  const content = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(',')[1]);
    reader.onerror = () => reject(Error('读取图片失败，请重新选择'));
    reader.readAsDataURL(file);
  });
  const result = await github(token, repo + '/contents/' + path,
    JSON.stringify({ message: 'Add plugin review image', content }));
  const sha = result.commit?.sha;
  if (!/^[a-f0-9]{40}$/.test(sha)) throw Error('GitHub 未返回图片提交编号，请检查图床仓库');
  return imageUrl(repo, path, sha);
}
