"""Build reproducible single-platform plugins. No credentials passed to Go."""
import argparse, base64, hashlib, json, os, re, shutil, subprocess, zipfile
from pathlib import Path
import io, tarfile
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey

ROOT = Path(__file__).resolve().parents[2]
BASE = ROOT/'backend' if (ROOT/'backend/go.mod').exists() else ROOT
TRUST = BASE/'internal/pkg/plugintrust'
TARGETS = 'linux_amd64 linux_arm64 windows_amd64 windows_arm64 freebsd_amd64'.split()
ALIASES = dict(openidc_default='openidc', alisms='alisms_mock', tencent_sms='tencent_mock',
               aliyun_kyc='aliyun_mock', tencent_kyc='tencent_mock')

def encode(value):
    return json.dumps(value, sort_keys=True, ensure_ascii=False, separators=(',', ':')).encode()

def digest(data):
    return hashlib.sha256(data).hexdigest()

def b64(data):
    return base64.b64encode(data).decode()

def public(name):
    return base64.b64decode((TRUST/(name+'.pub')).read_text().strip(), validate=True)

def sign(data, key, name):
    if not key:
        raise ValueError('Missing signing key for '+name)
    raw = base64.b64decode(key.strip(), validate=True)
    sig = Ed25519PrivateKey.from_private_bytes(raw).sign(data)
    Ed25519PublicKey.from_public_bytes(public(name)).verify(sig, data)
    return sig

# These immutable plugin releases import internal host packages. Even unrelated
# additions in those packages change Go build IDs. Pin their original inputs;
# never re-sign changed bytes under an already published version.
HOST_SDK = '0c7f1c512643c8910ba020e85323e93f7b29b895'
PINNED = {('lightboat', '0.1.1'), ('mofang_openapi', '0.2.1'), ('xiaohei_proxy', '0.2.1')}


# Changing generated protobuf descriptors changes every Go binary that imports
# them. Rebuild previously signed releases with their original SDK only.
PRE_NAT_SDK = {
    ('alipay_open', '1.1.1'),
    ('alisms', '1.0.1'),
    ('aliyun_kyc', '1.0.1'),
    ('duanxinbao', '1.0.1'),
    ('ezpay', '1.1.1'),
    ('lightboat', '0.1.1'),
    ('mangzhu_realname', '1.0.1'),
    ('mockpay', '1.0.1'),
    ('mofang_openapi', '0.2.1'),
    ('openidc_default', '0.1.3'),
    ('tencent_kyc', '1.0.1'),
    ('tencent_sms', '1.0.1'),
    ('wechatpay_v3', '1.1.1'),
    ('xiaohei_proxy', '0.2.1'),
}

def sdk_overlay(tmp, env, packages):
    prefix = 'backend/' if BASE != ROOT else ''
    source = subprocess.run(['git', '--no-replace-objects', 'archive', '--format=tar', HOST_SDK,
                             *[prefix+p for p in packages]], cwd=ROOT, env=env, capture_output=True)
    if source.returncode:
        raise RuntimeError(f'Missing pinned plugin SDK. Use a full checkout or git fetch origin {HOST_SDK}')
    # Exclude later files, and overlay only regular Go sources from pinned packages.
    files = {str(f): '' for folder in packages for f in (BASE/folder).glob('*.go')}
    with tarfile.open(fileobj=io.BytesIO(source.stdout)) as tar:
        for entry in tar:
            path = Path(entry.name)
            if not entry.isfile() or path.suffix != '.go' or path.parent.as_posix() not in [prefix+p for p in packages]:
                continue
            dest = tmp / path
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_bytes(tar.extractfile(entry).read())
            files[str(ROOT/path)] = str(dest)
    overlay = tmp/'overlay.json'
    overlay.write_bytes(encode({'Replace': files}))
    return '-overlay='+str(overlay)


def build(path, target, binary=None):
    if target not in TARGETS:
        raise ValueError('unsupported target')
    category, plugin = path.parts[-2:]
    pkg = category+'_'+ALIASES.get(plugin,plugin)
    manifest = json.loads((path/'manifest.json').read_bytes())
    if manifest['plugin_id'] != plugin or not re.fullmatch(r'[a-z0-9_]+',plugin):
        raise ValueError('plugin identity mismatch')
    goos, arch = target.split('_')
    entry = f'bin/{target}/plugin'+('.exe' if goos=='windows' else '')
    manifest['binaries'] = {target:entry}
    if binary is None:
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            dest = Path(tmp)/'bin'
            env = {k:v for k,v in os.environ.items() if not re.search('TOKEN|SECRET|SIGNING|PASSWORD|CREDENTIAL',k)}
            env.update(GOOS=goos,GOARCH=arch,CGO_ENABLED='0')
            flags = []
            release = (plugin, manifest['version'])
            packages = ['plugin/v1'] if release in PRE_NAT_SDK else []
            if BASE != ROOT and release in PINNED:
                packages.extend(['internal/domain', 'internal/app/shared'])
            if packages:
                flags.append(sdk_overlay(Path(tmp), env, packages))
            subprocess.run(['go','build',*flags,'-buildvcs=false','-trimpath','-ldflags=-s -w','-o',dest,
                            './plugin-demo/pluginv1/'+pkg],cwd=BASE,env=env,check=True)
            exe = dest.read_bytes()
    else:
        exe = (binary/target/pkg).read_bytes()
    files = {entry:exe,'manifest.json':encode(manifest),'LICENSE':(BASE/'plugins/LICENSE').read_bytes()}
    for f in ['market.json','README.md','icon.png']:
        files[f]=(path/f).read_bytes()
    for f in sorted((path/'schemas').glob('*.json')):
        files['schemas/'+f.name]=f.read_bytes()
    return files

def seal(files, path, target, key=None, proofs=None):
    identity = '/'.join(path.parts[-2:])
    label = identity+'/'+target
    checks = encode(dict(algo='sha256',identity=identity,key_id=digest(public('author'))[:16],
                         files={k:digest(v) for k,v in files.items()}))
    if key:
        sig = sign(checks,key,'author')
    else:
        if proofs is None:
            proofs = json.loads((ROOT/'script/market/proofs.json').read_text())
        sig=base64.b64decode(proofs[label])
        Ed25519PublicKey.from_public_bytes(public('author')).verify(sig,checks)
    return {**files,'checksums.json':checks,'signature.sig':sig}

def archive(files, path, target, output):
    version=json.loads(files['manifest.json'])['version']
    if not re.fullmatch(r'[0-9]+[.][0-9]+[.][0-9]+(-beta[.][0-9]+)?',version):
        raise ValueError('invalid version')
    name=f'{path.name}-v{version}-{target}.zip'
    dest=output/name
    prefix='plugins/'+'/'.join(path.parts[-2:])+'/'
    with zipfile.ZipFile(dest.with_suffix('.tmp'),'w') as archive:
        for name,data in sorted(files.items()):
            info=zipfile.ZipInfo(prefix+name)
            info.create_system=3
            info.external_attr=(0o100755 if name.startswith('bin/') else 0o100644)<<16
            archive.writestr(info,data,compress_type=zipfile.ZIP_DEFLATED,compresslevel=6)
    tmp=dest.with_suffix('.tmp')
    if dest.exists() and digest(dest.read_bytes())!=digest(tmp.read_bytes()):
        raise ValueError('immutable package differs: '+dest.name)
    tmp.replace(dest)
    return dest

def main():
    p=argparse.ArgumentParser()
    p.add_argument('output',type=Path)
    p.add_argument('--plugin',default='all')
    p.add_argument('--target',choices=TARGETS)
    p.add_argument('--binaries',type=Path,help='trusted matrix output path')
    p.add_argument('--sign',action='store_true')
    args=p.parse_args()
    key=os.environ.pop('PLUGIN_SIGNING_KEY',None) if args.sign else None
    if args.sign and not key:
        p.error('PLUGIN_SIGNING_KEY required')
    args.output.mkdir(exist_ok=True,parents=True)
    proofs={}
    for manifest in sorted((BASE/'plugins').glob('*/*/manifest.json')):
        path=manifest.parent
        if args.plugin not in ('all',path.name):
            continue
        for target in [args.target] if args.target else TARGETS:
            files=seal(build(path,target,args.binaries),path,target,key)
            dest=archive(files,path,target,args.output)
            proofs['/'.join((*path.parts[-2:],target))]=b64(files['signature.sig'])
            print(digest(dest.read_bytes()),dest.name,flush=True)
    if not proofs:
        p.error('unknown plugin')
    (args.output/'proofs.json').write_bytes(encode(proofs))
if __name__=='__main__':
    main()
