"""Replay the immutable pre-migration releases. Downloads are never executed."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import time

REPO = 'XiaoheiCloud/xiaoheiFS-Plugins'
CNB = 'https://cnb.cool/XiaoheiCloud/Plugins/-/releases/download/'
GITHUB = 'https://github.com/' + REPO + '/releases/download/'
PLATFORMS = {'linux_amd64', 'linux_arm64', 'windows_amd64', 'windows_arm64', 'freebsd_amd64'}


def command(*args):
    return subprocess.check_output(args, text=True, timeout=360).strip()


def checked(path, entry):
    return (path.is_file() and path.stat().st_size == entry['size']
            and hashlib.sha256(path.read_bytes()).hexdigest() == entry['sha256'])


def fetch(url, path, entry):
    command('curl', '-fsSL', '--proto', '=https', '--proto-redir', '=https',
            '--max-time', '65', '--retry', '3', '--retry-delay', '4', '--output', path, url)
    if not checked(path, entry):
        raise ValueError('Unexpected bytes for ' + entry['name'])


def load():
    records = json.loads(Path(__file__).with_name('history.json').read_text())
    if len(records) != 30:
        raise ValueError('Only the original migration set is allowed')
    for tag, data in records.items():
        if not re.fullmatch(r'[a-z0-9_]+-v[0-9]+\.[0-9]+\.[0-9]+', tag) or tag != data['tag']:
            raise ValueError('Invalid tag')
        if command('git', 'rev-parse', 'refs/tags/' + tag + '^{commit}') != data['commit']:
            raise ValueError('Unexpected tag target for ' + tag)
        names = {tag + '-' + platform + '.zip' for platform in PLATFORMS}
        if len(data['assets']) != 5 or names != {entry['name'] for entry in data['assets']}:
            raise ValueError('Unexpected asset set')
    return records


def gh(*args):
    return command('gh', 'release', *args, '--repo', REPO)


def verify_github(tag, data, directory):
    for entry in data['assets']:
        name = entry['name']
        fetch(GITHUB + tag + '/' + name, directory / name, entry)
    print('verified', tag, flush=True)


def publish(tag, data, existing, directory):
    title = data['title'] + ' v' + tag.rsplit('-v', 1)[1]
    local = directory / 'packages'
    local.mkdir()
    for entry in data['assets']:
        name = entry['name']
        fetch(CNB + tag + '/' + name, local / name, entry)
    if tag not in existing:
        notes = (data['summary'] + '\n\n[源码](https://github.com/' + REPO + '/tree/' + data['commit'] +
                 ') · [站长指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/market.html)\n\nSHA-256\n\n```\n'
                 + '\n'.join(f"{e['sha256']}  {e['name']}" for e in data['assets']) + '\n```')
        gh('create', tag, '--verify-tag', '--draft', '--title', title, '--notes', notes)
    current = json.loads(gh('view', tag, '--json', 'assets,isDraft'))
    present = {e['name'] for e in current['assets']}
    if present - {e['name'] for e in data['assets']}:
        raise ValueError('Unexpected asset already present')
    if current['isDraft']:
        if present:
            gh('download', tag, '--dir', str(directory))
        missing = []
        for entry in data['assets']:
            name = entry['name']
            if name not in present:
                missing.append(str(local / name))
            elif not checked(directory / name, entry):
                raise ValueError('Refusing to replace a different attachment')
        if missing:
            gh('upload', tag, *missing)
        result = json.loads(gh('view', tag, '--json', 'assets'))
        if {e['name']: e['size'] for e in result['assets']} != {e['name']: e['size'] for e in data['assets']}:
            raise ValueError('Draft is incomplete')
        for entry in result['assets']:
            digest = entry.get('digest')
            if digest and digest != 'sha256:' + hashlib.sha256((local / entry['name']).read_bytes()).hexdigest():
                raise ValueError('Draft hash mismatch')
        gh('edit', tag, '--draft=false', '--latest=false')
    verify_github(tag, data, directory)


if __name__ == '__main__':
    if os.environ.get('GITHUB_REPOSITORY') != REPO or os.environ.get('GITHUB_REF') != 'refs/heads/main':
        raise SystemExit('Expected the official plugin main branch')
    catalog = load()
    existing = {r['tagName']: r for r in json.loads(gh('list', '--limit', '500', '--json', 'tagName,isDraft'))}
    for tag, data in catalog.items():
        with tempfile.TemporaryDirectory() as tmp:
            if tag in existing and not existing[tag]['isDraft']:
                verify_github(tag, data, Path(tmp))
            else:
                publish(tag, data, existing, Path(tmp))
                time.sleep(3)
