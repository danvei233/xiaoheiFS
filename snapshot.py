"""Read-only consistency check for manually signed snapshots on the main branch."""
import base64
import json
import time
from pathlib import Path

import yaml

from registry import enc, key, plugins, verify


def load(role):
    envelope = json.loads(Path('v1', role + '.json').read_bytes())
    payload = base64.b64decode(envelope['payload'], validate=True)
    verify(key(role), base64.b64decode(envelope['signature'], validate=True), payload)
    doc = json.loads(payload)
    if doc['schema'] != 1 or doc['sequence'] < 1 or enc(doc) != payload:
        raise ValueError('Invalid snapshot format')
    when = time.time()
    if not (doc['issued'] <= when + 300 and when < doc['expires'] <= doc['issued'] + 32 * 86400):
        raise ValueError('Invalid snapshot dates')
    return doc


def current():
    security = load('revoke')
    catalog = load('index')
    if catalog['min_security'] > security['sequence']:
        raise ValueError('Revocations are behind the index')
    if security['rules'] != yaml.safe_load(Path('revocations.yaml').read_text()):
        return False
    if catalog['plugins'] != list(plugins()):
        return False
    return True


if __name__ == '__main__':
    print('current=' + str(current()).lower())
