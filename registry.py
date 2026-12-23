"""Never import code from a third party distribution."""
import argparse, base64, json, hashlib, datetime as dt, os, re, io, zipfile, sys
from pathlib import Path
import yaml, jsonschema
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey
from urllib.parse import urlsplit
from urllib.request import urlopen
from packaging.version import Version

def enc(o):
    return json.dumps(o,ensure_ascii=False,sort_keys=True,separators=(',',':')).encode()
def sha(b):
    return hashlib.sha256(b).hexdigest()
def b64(b):
    return base64.b64encode(b).decode()
def key(role):
    return base64.b64decode((Path(__file__).parent/'keys'/(role+'.pub')).read_text().strip(),validate=True)
def verify(pub,sig,data):
    Ed25519PublicKey.from_public_bytes(pub).verify(sig,data)
def signed(role,data):
    secret=os.environ[role.upper()+'_SIGNING_KEY']
    sig=Ed25519PrivateKey.from_private_bytes(base64.b64decode(secret.strip(),validate=True)).sign(data)
    verify(key(role),sig,data)
    return dict(payload=b64(data),signature=b64(sig))

def inspect(data,meta,version,target,pub):
    if len(data)>64<<20: raise ValueError('archive too large')
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        prefix='plugins/'+meta['category']+'/'+meta['plugin_id']+'/'
        paths=z.namelist()
        if len(paths)>512 or len(set(p.lower() for p in paths))!=len(paths) or sum(f.file_size for f in z.infolist())>128<<20: raise ValueError('archive limits')
        for f in z.infolist():
            n=f.filename
            if not n.startswith(prefix) or any(p in ('','.','..') for p in n.split('/')) or re.search(r'[\\:]',n) or (f.external_attr>>16)&0o170000 not in (0,0o100000):raise ValueError(n)
        files={p[len(prefix):]:z.read(p) for p in paths}
    checks=files.pop('checksums.json')
    verify(pub,files.pop('signature.sig'),checks)
    c=json.loads(checks)
    if c['files']!={k:sha(v) for k,v in files.items()} or c['identity']!=prefix[8:-1] or c['key_id']!=sha(pub)[:16] or c['algo']!='sha256':raise ValueError('coverage')
    m=json.loads(files['manifest.json'])
    binary='bin/'+target+'/plugin'+('.exe' if target.startswith('windows') else '')
    if m['binaries']!={target:binary} or m['plugin_id']!=meta['plugin_id'] or m['version']!=version or any(k.startswith('bin/') and k!=binary for k in files):raise ValueError('manifest')
    if any(k.endswith(('.exe','.sh','.bat','.dll','.so','.ps1','.cmd')) and k!=binary for k in files):raise ValueError('extra executable')
    exe=files[binary]
    arm=target.endswith('_arm64')
    if target.startswith('windows'):
        off=int.from_bytes(exe[60:64],'little')
        if exe[:2]!=b'MZ' or exe[off:off+4]!=b'PE\0\0' or int.from_bytes(exe[off+4:off+6],'little')!=(43620 if arm else 34404):raise ValueError('PE platform')
    elif exe[:6]!=b'\x7fELF\x02\x01' or int.from_bytes(exe[18:20],'little')!=(183 if arm else 62) or (exe[7]==9)!=target.startswith('freebsd'): raise ValueError('ELF platform')
    if not files.get('LICENSE') or not files.get('README.md'):raise ValueError('missing license or readme')
    if files.get('icon.png') and (len(files['icon.png'])>65536 or not files['icon.png'].startswith(b'\x89PNG')):raise ValueError('icon format')
    return files,m

def plugins():
    schema=json.loads(Path(__file__).with_name('schema.json').read_text())
    owners=yaml.safe_load(Path('publishers.yaml').read_text())
    seen=set()
    for path in sorted(Path('plugins').glob('*.yaml')):
        p=yaml.safe_load(path.read_text())
        jsonschema.validate(p,schema)
        owner=owners[p['publisher']]
        if p['id']!=path.stem or p['id']!=p['publisher']+'.'+p['plugin_id'] or (p['category'],p['plugin_id']) in seen or p['repo_id']!=owner['repo_id'] or p['repo']!=owner['repo']:raise ValueError('identity conflict')
        pub=base64.b64decode(owner['public_key'],validate=True)
        if (pub==key('author'))!=(p['publisher']=='xiaohei'):raise ValueError('reserved key')
        seen.add((p['category'],p['plugin_id']))
        last=None
        for v in p['versions']:
            ver=Version(v['version'])
            if last and ver<=last:raise ValueError('version order')
            last=ver
            for platform,a in v['platforms'].items():
                if a['key_id']!=sha(pub)[:16] or a['filename']!=p['plugin_id']+'-v'+v['version']+'-'+platform+'.zip':raise ValueError('asset identity')
                for src in a['sources']:
                    u=urlsplit(src['url'])
                    if u.scheme!='https' or u.netloc not in ('cnb.cool','github.com') or not u.path.endswith('/'+a['filename']) or '/releases/download/' not in u.path:raise ValueError('unapproved URL')
        p['author_key']=owner['public_key']
        yield p

def verify_assets(items):
    for p in items:
        for v in p['versions']:
            for target,a in v['platforms'].items():
                for src in a['sources']:
                    with urlopen(src['url'],timeout=120) as r: data=r.read((64<<20)+1)
                    if sha(data)!=a['sha256'] or len(data)!=a['size']:raise ValueError('mirror mismatch')
                    files,m=inspect(data,p,v['version'],target,base64.b64decode(p['author_key']))
                    if v['tree'] .get(target)!=sha(files['bin/'+target+'/plugin'+('.exe' if target.startswith('windows') else '')]):raise ValueError('entry mismatch')
                    if m['capabilities']!=v['capabilities'] or files['README.md'].decode()!=v['readme']:raise ValueError('documentation mismatch')

def publish(role,items):
    if role=="revoke":
        rules=yaml.safe_load(Path("revocations.yaml").read_text())
        if not isinstance(rules,list):raise ValueError("array required")
        for rule in rules:
            if not any(rule.get(k) for k in ("id","key_id","publisher","repo_id","sha256")) or not all(rule.get(k) for k in ("reason","advice","time")):raise ValueError("incomplete revocation")
            if set(rule)-set("id key_id publisher repo_id sha256 reason advice time range".split()):raise ValueError("unknown field")
    now=dt.datetime.now(dt.timezone.utc)
    out=Path('v1/'+role+'.json')
    seq=int(now.timestamp())
    if out.exists():
        old=json.loads(out.read_bytes())
        raw=base64.b64decode(old['payload'])
        verify(key(role),base64.b64decode(old['signature']),raw)
        if seq<=json.loads(raw)['sequence']: raise ValueError('clock went backwards')
    body=dict(schema=1,sequence=seq,issued=seq,expires=seq+30*86400)
    if role=='index':
        body['plugins']=items
        body['min_security']=json.loads(base64.b64decode(json.loads(Path('v1/revoke.json').read_bytes())['payload']))['sequence']
    else:
        body['rules']=yaml.safe_load(Path('revocations.yaml').read_text())
    data=enc(signed(role,enc(body)))
    out.parent.mkdir(exist_ok=True)
    out.with_suffix('.tmp').write_bytes(data)
    out.with_suffix('.tmp').replace(out)
if __name__=='__main__':
    cmd=sys.argv[1]
    if cmd=='revoke':publish('revoke',[])
    else:
        catalog=list(plugins())
        if cmd=='verify':verify_assets(catalog)
        elif cmd=='publish':publish('index',catalog)
        elif cmd!='check':raise ValueError(cmd)
        print(len(catalog),'validated')
