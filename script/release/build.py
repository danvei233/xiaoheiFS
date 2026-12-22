"""Build one native package, including the Vue UI in the executable."""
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
tag = os.environ['RELEASE_TAG']
public = os.environ['UPDATE_PUBLIC_KEY']
system, arch = os.environ['TARGET'].split('_')
suffix = '.exe' if system == 'windows' else ''
if len(base64.b64decode(public, validate=True)) != 32 or not re.fullmatch(r'v[0-9A-Za-z.+-]+',tag):
    raise SystemExit('Invalid publisher key or tag')
env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED='0')
bundle = backend/'internal/adapter/http/bundle'
if not (bundle/'index.html').is_file():
    raise SystemExit('Compiled Vue UI is required')
flags = f'-s -w -X xiaoheiplay/internal/app/sysupdate.Version={tag} -X xiaoheiplay/internal/pkg/release.PublicKey={public}'

def build(pkg, dest, ldflags='-s -w'):
    subprocess.run(['go','build','-tags=xh_bundle','-trimpath','-ldflags',ldflags,'-o',str(dest),pkg],
                   env=env,cwd=backend,check=True)

out = root/'dist'
out.mkdir(exist_ok=True)
with tempfile.TemporaryDirectory() as temp:
    stage = Path(temp)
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
    with zipfile.ZipFile(out/f'xiaoheifs-{tag}-{system}-{arch}.zip','w',zipfile.ZIP_DEFLATED,compresslevel=5) as z:
        for path in sorted(stage.rglob('*')):
            if path.is_file():
                z.write(path,path.relative_to(stage).as_posix())
