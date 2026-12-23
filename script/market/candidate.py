"""Write a review proposal, never an automatically trusted registry entry."""
import sys,os,json,yaml,zipfile,base64,hashlib,datetime,re
from pathlib import Path
def digest(data):return hashlib.sha256(data).hexdigest()
repo=os.environ['GITHUB_REPOSITORY']
tag=os.environ['GITHUB_REF_NAME']
items=sorted(Path('out').glob('*.zip'))
if not items:raise ValueError('no packages')
v=dict(tag=tag,published=os.environ['RELEASE_DATE'],commit=os.environ['GITHUB_SHA'],platforms={},tree={},notes=os.getenv('RELEASE_NOTES') or '请在提交审核时填写变更与迁移说明')
for p in items:
    if p.name.rsplit('-',1)[0]!=tag:raise ValueError('tag mismatch')
    platform=p.stem.rsplit('-',1)[1]
    with zipfile.ZipFile(p) as z:
        prefix=next(x[:-len('manifest.json')] for x in z.namelist() if x.endswith('/manifest.json'))
        def read(name):return z.read(prefix+name)
        meta=json.loads(read('market.json'))
        m=json.loads(read('manifest.json'))
        meta.update(publisher=meta['id'].split('.')[0],author=repo.split('/')[0],repo='https://github.com/'+repo,repo_id=int(os.environ['GITHUB_REPOSITORY_ID']),icon=base64.b64encode(read('icon.png')).decode())
        v.update(version=m['version'],capabilities=m['capabilities'],readme=read('README.md').decode())
        v['tree'][platform]=digest(read(m['binaries'][platform]))
        v['platforms'][platform]=dict(filename=p.name,size=p.stat().st_size,sha256=digest(p.read_bytes()),key_id=json.loads(read('checksums.json'))['key_id'],sources=[dict(source_id='github',url=meta['repo']+'/releases/download/'+tag+'/'+p.name,enabled=True,priority=10)])
meta['versions']=[v]
Path('out',meta['id']+'.yaml').write_text(yaml.safe_dump(meta,allow_unicode=True,sort_keys=False))
