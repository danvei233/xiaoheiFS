"""Publish one immutable plugin release; verify each public mirror before indexing."""
import hashlib, os, re, sys, time
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
from urllib.parse import urlsplit

import requests
sys.path.insert(0, str(Path(__file__).resolve().parents[1]/'release'))
import cnb

cnb.API='https://api.cnb.cool/XiaoheiCloud/Plugins/-/releases'
PUBLIC=cnb.API.replace('api.cnb.cool','cnb.cool')
def check(path, tag):
    with requests.get(PUBLIC+'/download/'+tag+'/'+path.name,timeout=120,stream=True) as r:
        if r.status_code!=200:
            raise RuntimeError(f'{path.name} public GET {r.status_code}')
        h=hashlib.sha256()
        for b in r.iter_content(1024*1024):
            h.update(b)
    if h.digest()!=hashlib.sha256(path.read_bytes()).digest():
        raise RuntimeError('immutable asset mismatch '+path.name)
    print('verified',path.name,flush=True)

def publish(files, commit):
    tag=files[0].name.rsplit('-',1)[0]
    if not re.fullmatch(r'[a-z0-9_]+-v[0-9.]+(-beta[.][0-9]+)?',tag) or any(p.name.rsplit('-',1)[0]!=tag for p in files):
        raise ValueError('plugin tag required')
    info=cnb.request('GET',cnb.API+'/tags/'+tag,allow_missing=True)
    meta=dict(name=tag,body='小黑云财务独立插件 · GPL-3.0-only\n\n每个文件仅含一个架构。请在管理台通过已签名目录安装。安装默认停用，外部服务可能收费。\n\n源码 '+commit,
              prerelease='-beta.' in tag,make_latest='false')
    if info is None:
        info=cnb.request('POST',cnb.API,dict(meta,tag_name=tag,target_commitish=commit,draft=True))
    endpoint=cnb.API+'/'+str(int(info['id']))
    def upload(p):
        if any((x.get('name') or x.get('asset_name'))==p.name for x in info.get('assets',[]) or []):
            return
        ticket=cnb.request('POST',endpoint+'/asset-upload-url',dict(asset_name=p.name,size=p.stat().st_size,overwrite=False))
        u=urlsplit(ticket['upload_url'])
        if (u.scheme,u.netloc)!=('https','asset.cnb.cool'):
            raise ValueError('upload origin')
        with p.open('rb') as f:
            r=requests.put(ticket['upload_url'],data=f,timeout=180,allow_redirects=False)
        if not 200<=r.status_code<300:
            raise RuntimeError('upload status '+str(r.status_code))
        cnb.request('POST',ticket['verify_url'])
        print('uploaded',p.name,flush=True)
    with ThreadPoolExecutor(3) as pool:
        list(pool.map(upload,files))
        cnb.request('PATCH',endpoint,dict(meta,draft=False))
        list(pool.map(lambda p:check(p,tag),files))

if __name__=='__main__':
    try:
        publish([Path(x) for x in sys.argv[2:]],sys.argv[1])
    except requests.RequestException as e:
        raise SystemExit(type(e).__name__) from None
