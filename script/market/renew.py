"""Renew previously signed static data, never import or run registry code."""
import base64
import json
import os
from pathlib import Path
import sys
import time

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey

TRUST = Path(__file__).resolve().parents[2] / 'backend/internal/pkg/plugintrust'
LIFETIME = 30 * 86400


def encode(data):
    return json.dumps(data, ensure_ascii=False, sort_keys=True, separators=(',', ':')).encode()


def decode(value):
    return base64.b64decode(value, validate=True)


def b64(value):
    return base64.b64encode(value).decode('ascii')


def previous(path, public, role, now):
    if path.is_symlink() or not path.is_file() or path.stat().st_size > 16 * 1024 * 1024:
        raise ValueError('Not a regular registry snapshot')
    signed = json.loads(path.read_bytes())
    raw = decode(signed['payload'])
    public.verify(decode(signed['signature']), raw)
    doc = json.loads(raw)
    fields = {'schema', 'sequence', 'issued', 'expires'}
    fields.update({'plugins', 'min_security'} if role == 'index' else {'rules'})
    if set(doc) != fields or doc['schema'] != 1 or raw != encode(doc):
        raise ValueError('Unexpected registry format')
    if not (0 < doc['sequence'] < now and doc['issued'] < now < doc['expires'] <= doc['issued'] + LIFETIME):
        raise ValueError('Expired or future snapshot requires manual review')
    return doc


def renew(directory, now, trust=TRUST):
    if directory.is_symlink() or not directory.is_dir():
        raise ValueError('Expected a v1 snapshot directory')
    outputs = {}
    for role in ('revoke', 'index'):
        public = Ed25519PublicKey.from_public_bytes(decode((trust / (role + '.pub')).read_bytes().strip()))
        path = directory / (role + '.json')
        doc = previous(path, public, role, now)
        if role == 'revoke':
            security = doc['sequence']
        elif not 0 < doc['min_security'] <= security:
            raise ValueError('Older revocation list than required')
        else:
            doc['min_security'] = now
        doc.update(sequence=now, issued=now, expires=now + LIFETIME)
        key = Ed25519PrivateKey.from_private_bytes(decode(os.environ[role.upper() + '_SIGNING_KEY'].strip()))
        payload = encode(doc)
        signature = key.sign(payload)
        public.verify(signature, payload)
        outputs[path] = encode(dict(payload=b64(payload), signature=b64(signature)))
    # Check both old signatures, both new signatures and the security floor before writing.
    for path, packet in outputs.items():
        with path.with_suffix('.new').open('xb') as out:
            out.write(packet)
        path.with_suffix('.new').replace(path)


if __name__ == '__main__':
    renew(Path(sys.argv[1]), int(time.time()))
