"""Validate mutation history from the base branch before merge or publication."""
from registry import *
def history(base):
    for path in (base/'plugins').glob('*.yaml'):
        prev=yaml.safe_load(path.read_text())
        now=yaml.safe_load(Path('plugins',path.name).read_text())
        if not all(now[k]==prev[k] for k in ('id','category','plugin_id','publisher','repo_id')):raise ValueError('attempt to replace identity')
        for i,v in enumerate(prev['versions']):
            updated=now['versions'][i]
            for field in ('tag','version','commit','tree'):
                if v[field]!=updated[field]:raise ValueError('rewritten history')
            for platform,asset in v['platforms'].items():
                if asset['sha256']!=updated['platforms'][platform]['sha256']:raise ValueError('immutable artifact changed')
def resources():
    for p in plugins():
        dest=Path('v1/plugins',p['id']);dest.mkdir(exist_ok=True,parents=True)
        (dest/'versions.json').write_bytes(enc(p))
        (dest/'icon.png').write_bytes(base64.b64decode(p['icon'],validate=True))
        for v in p['versions']:
            (dest/(v['version']+'.md')).write_text(v['readme'])
    Path('v1/publishers.json').write_bytes(enc(yaml.safe_load(Path('publishers.yaml').read_text())))
if __name__=='__main__':
    if len(sys.argv)>1:
        old=Path(sys.argv[1]).resolve()
        history(old)
        changed=[p for p in plugins() if not (old/'plugins'/(p['id']+'.yaml')).exists() or (old/'plugins'/(p['id']+'.yaml')).read_bytes()!=Path('plugins',p['id']+'.yaml').read_bytes() or Path('publishers.yaml').read_bytes()!=(old/'publishers.yaml').read_bytes()]
        verify_assets(changed)
    else:resources()
