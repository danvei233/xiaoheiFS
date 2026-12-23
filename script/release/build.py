"""Build a verified local release or stage a single CI matrix artifact."""
import argparse
import base64
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import zipfile

root = Path(__file__).resolve().parents[2]
backend = root / 'backend'
bundle = backend / 'internal/adapter/http/bundle'
pinned = Path(__file__).with_name('publisher.pub').read_text().strip()
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('tag', nargs='?', default=os.getenv('RELEASE_TAG'))
parser.add_argument('--ci-stage', action='store_true', help='CI build job only, signed in publish job')
args = parser.parse_args()
tag = args.tag
target = os.getenv('TARGET', '')
if not tag or not re.fullmatch(r'v[0-9A-Za-z.+-]+', tag) or len(tag) > 110:
    parser.error('Specify vX.Y.Z or vX.Y.Z-beta.N')
if target not in ('linux_amd64', 'linux_arm64', 'windows_amd64', 'windows_arm64', 'freebsd_amd64'):
    parser.error('Invalid TARGET')
system, arch = target.split('_')
suffix = '.exe' if system == 'windows' else ''
ci = args.ci_stage
if ci and (os.getenv('GITHUB_ACTIONS') != 'true' or os.getenv('GITHUB_JOB') != 'build'):
    parser.error('Unsigned staging is restricted to the Actions matrix')
public = os.getenv('UPDATE_PUBLIC_KEY') or pinned
if public != pinned and not (ci and os.getenv('GITHUB_EVENT_NAME') == 'push'):
    parser.error('UPDATE_PUBLIC_KEY does not match publisher.pub')
if len(base64.b64decode(public, validate=True)) != 32:
    parser.error('Invalid publisher key')
# Only the signing subprocess receives the secret. Never pass it through argv.
secret = os.environ.pop('UPDATE_SIGNING_KEY', None)
os.environ.pop('CNB_TOKEN', None)
native = dict(os.environ, RELEASE_TAG=tag, UPDATE_PUBLIC_KEY=public)
for name in ('GOOS', 'GOARCH', 'GOARM', 'GOAMD64', 'GOARM64'):
    native.pop(name, None)
env = dict(native, GOOS=system, GOARCH=arch, CGO_ENABLED='0')
flags = f'-s -w -X xiaoheiplay/internal/app/sysupdate.Version={tag} -X xiaoheiplay/internal/pkg/release.PublicKey={public}'


def build(pkg, dest, ldflags='-s -w'):
    subprocess.run(['go','build','-tags=xh_bundle','-trimpath','-ldflags',ldflags,'-o',str(dest),pkg],
                   env=env,cwd=backend,check=True)


def package_tree(stage, package):
    build('./cmd/server',stage/('server'+suffix),flags)
    for manifest in sorted((backend/'plugins').glob('*/*/manifest.json')):
        rel = manifest.parent.relative_to(backend)
        category, plugin = rel.parts[-2:]
        pkg = {'openidc_default':'openidc','alisms':'alisms_mock','tencent_sms':'tencent_mock',
               'aliyun_kyc':'aliyun_mock','tencent_kyc':'tencent_mock'}.get(plugin,plugin)
        dest = stage/rel
        dest.mkdir(parents=True, exist_ok=True)
        if (manifest.parent/'schemas').is_dir():
            shutil.copytree(manifest.parent/'schemas',dest/'schemas')
        binary = f'bin/{system}_{arch}/plugin{suffix}'
        meta = json.loads(manifest.read_text())
        meta['binaries'] = {system+'_'+arch:binary}
        (dest/'manifest.json').write_text(json.dumps(meta,ensure_ascii=False))
        build(f'./plugin-demo/pluginv1/{category}_{pkg}',dest/binary)
    for file in ['LICENSE','README.md']:
        shutil.copy(root/file,stage/file)
    with zipfile.ZipFile(package,'w',zipfile.ZIP_DEFLATED,compresslevel=5) as z:
        for path in sorted(stage.rglob('*')):
            if path.is_file():
                z.write(path,path.relative_to(stage).as_posix())


def local_release():
    seed = Path(os.getenv('UPDATE_SIGNING_KEY_FILE') or backend / 'xh-signing-seed')
    if secret is None:
        if not seed.is_file() or seed.is_symlink():
            parser.error('Supply UPDATE_SIGNING_KEY_FILE or UPDATE_SIGNING_KEY')
        if os.name != 'nt' and seed.stat().st_mode & 0o077:
            parser.error('Restrict signing key permissions to the owner (chmod 600)')
    signing = dict(native, UPDATE_SIGNING_KEY=secret if secret is not None else seed.read_text().strip())
    dest = root / 'dist' / tag / target
    if dest.exists():
        parser.error(f'Output already exists: {dest}')
    dest.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=dest.parent) as temp:
        tmp = Path(temp)
        signer = tmp / ('sign.exe' if os.name == 'nt' else 'sign')
        subprocess.run(['go','build','-o',str(signer),'./cmd/release-sign'],cwd=backend,env=native,check=True)
        subprocess.run([signer,'check'],env=signing,check=True)
        # Avoid stale frontend assets. A concurrent build must not replace the embedded tree.
        if bundle.exists():
            parser.error(f'Bundle directory already exists: {bundle}')
        npm = shutil.which('npm.cmd' if os.name == 'nt' else 'npm')
        if not npm:
            parser.error('npm is required')
        ui = tmp / 'frontend'
        shutil.copytree(root / 'frontend',ui,ignore=shutil.ignore_patterns('dist','node_modules','.env*'))
        subprocess.run([npm,'ci','--prefer-offline','--no-audit','--no-fund'],cwd=ui,env=native,check=True)
        subprocess.run([npm,'run','build'],cwd=ui,env=native,check=True)
        result = tmp / 'verified'
        result.mkdir()
        package = result / filename
        stage = tmp / 'stage'
        stage.mkdir()
        bundle.mkdir()
        try:
            shutil.copytree(ui / 'dist',bundle,dirs_exist_ok=True)
            if not (bundle / 'index.html').is_file():
                parser.error('Compiled Vue UI is required')
            package_tree(stage,package)
        finally:
            shutil.rmtree(bundle)
        subprocess.run([signer,package],env=signing,check=True)
        subprocess.run([signer,'verify',package],env=native,check=True)
        result.rename(dest)
        print('Signed and verified:',dest / filename)


filename = f'xiaoheifs-{tag}-{system}-{arch}.zip'
if ci:
    if not (bundle / 'index.html').is_file():
        parser.error('Compiled Vue UI is required')
    out = root / 'dist'
    out.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory() as temp:
        package_tree(Path(temp),out / filename)
else:
    local_release()
