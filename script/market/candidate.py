"""Write a review proposal, never an automatically trusted registry entry."""
import sys,os,json,yaml,zipfile,base64,hashlib,datetime,re
from pathlib import Path
def digest(data):return hashlib.sha256(data).hexdigest()
repo=os.environ['GITHUB_REPOSITORY']
tag=os.environ['GITHUB_REF_NAME']
items=sorted(Path('out').glob('*.zip'))
if repo != 'XiaoheiCloud/xiaoheiFS-Plugins' or os.environ['GITHUB_REPOSITORY_ID'] != '1508962701':
    raise ValueError('Expected the official XiaoheiCloud plugin repository')
expected = {'linux_amd64', 'linux_arm64', 'windows_amd64', 'windows_arm64', 'freebsd_amd64'}
if {p.stem.rsplit('-',1)[1] for p in items} != expected or len(items) != len(expected):
    raise ValueError('A proposal must include all five signed platform packages')
v=dict(tag=tag,published=os.environ['RELEASE_DATE'],commit=os.environ['GITHUB_SHA'],platforms={},tree={},notes=os.getenv('RELEASE_NOTES') or '请在提交审核时填写变更与迁移说明')
for p in items:
    if p.name.rsplit('-',1)[0]!=tag:raise ValueError('tag mismatch')
    platform=p.stem.rsplit('-',1)[1]
    with zipfile.ZipFile(p) as z:
        prefix=next(x[:-len('manifest.json')] for x in z.namelist() if x.endswith('/manifest.json'))
        def read(name):return z.read(prefix+name)
        meta=json.loads(read('market.json'))
        m=json.loads(read('manifest.json'))
        meta.update(publisher=meta['id'].split('.')[0],author='小黑云财务',repo='https://github.com/'+repo,repo_id=int(os.environ['GITHUB_REPOSITORY_ID']),icon=base64.b64encode(read('icon.png')).decode())
        v.update(version=m['version'],capabilities=m['capabilities'],readme=read('README.md').decode())
        v['tree'][platform]=digest(read(m['binaries'][platform]))
        if tag != m['plugin_id']+'-v'+m['version'] or m['plugin_id'] != meta['plugin_id']:
            raise ValueError('Plugin version or identity mismatch')
        suffix = '/releases/download/' + tag + '/' + p.name
        v['platforms'][platform] = dict(
            filename=p.name, size=p.stat().st_size, sha256=digest(p.read_bytes()),
            key_id=json.loads(read('checksums.json'))['key_id'],
            sources=[
                dict(source_id='cnb', url='https://cnb.cool/XiaoheiCloud/Plugins/-'+suffix, enabled=True, priority=1),
                dict(source_id='github', url=meta['repo']+suffix, enabled=True, priority=10)
            ])
meta['versions']=[v]
Path('out',meta['id']+'.yaml').write_text(yaml.safe_dump(meta,allow_unicode=True,sort_keys=False))
