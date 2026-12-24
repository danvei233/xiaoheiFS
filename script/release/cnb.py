"""Mirror already signed packages. Never send publisher credentials to a storage host."""
import hashlib
import os
from pathlib import Path
import sys
from urllib.parse import quote, urlsplit

import requests

API = 'https://api.cnb.cool/XiaoheiCloud/XiaoheiFS/-/releases'
PUBLIC = API.replace('api.cnb.cool', 'cnb.cool')
HEADERS = {'Authorization': 'Bearer ' + os.environ['CNB_TOKEN'], 'Accept': 'application/json'}


def request(method, url, data=None, allow_missing=False):
    if not url.startswith(API + '/') and url != API:
        raise RuntimeError('Unexpected CNB API endpoint')
    res = requests.request(method, url, headers=HEADERS, json=data, timeout=40, allow_redirects=False)
    if res.status_code == 404 and allow_missing:
        return None
    if not 200 <= res.status_code < 300:
        raise RuntimeError(f'CNB API returned HTTP {res.status_code}')
    return res.json() if res.content.strip() else {}


def mirror(tag, notes, prerelease, files):
    existing = request('GET', API + '/tags/' + quote(tag, safe=''), allow_missing=True)
    meta = dict(name=tag, body=notes, prerelease=prerelease,
                make_latest='false' if prerelease else 'true')
    if existing is None:
        info = request('POST', API, dict(meta, tag_name=tag, target_commitish='main', draft=True))
    else:
        info = existing
    endpoint = API + '/' + str(int(info['id']))
    for path in files:
        path = Path(path)
        upload = request('POST', endpoint + '/asset-upload-url',
                         dict(asset_name=path.name, size=path.stat().st_size, overwrite=True))
        target = urlsplit(upload['upload_url'])
        if target.scheme != 'https' or target.netloc != 'asset.cnb.cool':
            raise RuntimeError('Unexpected CNB upload origin')
        with path.open('rb') as data:
            r = requests.put(upload['upload_url'], data=data, timeout=600, allow_redirects=False)
        if not 200 <= r.status_code < 300:
            raise RuntimeError(f'Upload failed for {path.name}: HTTP {r.status_code}')
        request('POST', upload['verify_url'])
        print('Uploaded', path.name, flush=True)
    request('PATCH', endpoint, dict(meta, draft=False))
    for path in map(Path, files):
        url = PUBLIC + '/download/' + quote(tag, safe='') + '/' + quote(path.name, safe='')
        with requests.get(url, stream=True, timeout=600) as r:
            if r.status_code != 200:
                raise RuntimeError(f'Anonymous download failed for {path.name}')
            h = hashlib.sha256()
            for chunk in r.iter_content(1024 * 1024):
                h.update(chunk)
        with path.open('rb') as f:
            if h.digest() != hashlib.file_digest(f,'sha256').digest():
                raise RuntimeError(f'CNB content mismatch for {path.name}')
        print('Anonymous download verified', path.name, flush=True)


if __name__ == '__main__':
    try:
        mirror(os.environ['RELEASE_TAG'], Path(os.environ['NOTES_FILE']).read_text(),
               os.environ['PRERELEASE'] == 'true', sys.argv[1:])
    except requests.RequestException as exc:
        # Presigned URLs in exception strings are credentials.
        raise SystemExit('CNB network failure: ' + type(exc).__name__) from None
