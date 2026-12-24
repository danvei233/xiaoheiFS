"""Offline owner recovery. Never print or commit recovered seeds."""
import argparse
import base64
import getpass
import os
from pathlib import Path

from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
from cryptography.hazmat.primitives.kdf.hkdf import HKDF

CONTEXT = b'xiaoheiFS/market/offline-backup/v1'
ROLES = ('author','index','revoke')
ROOT = Path(__file__).resolve().parents[2]


def wrapper(seed, salt):
    material = base64.b64decode(seed.strip(), validate=True)
    if len(material) != 32:
        raise ValueError('Expected the original 32-byte system publisher seed')
    return AESGCM(HKDF(algorithm=hashes.SHA256(),length=32,salt=salt,info=CONTEXT).derive(material))


def recover(seed, packet, directory):
    if directory == ROOT or ROOT in directory.parents:
        raise ValueError('Use a new private directory outside the repository')
    raw = base64.urlsafe_b64decode(packet.strip())
    data = wrapper(seed,raw[:16]).decrypt(raw[16:28],raw[28:],CONTEXT)
    if len(data) != 96:
        raise ValueError('Wrong backup format')
    seeds = {role:data[i*32:i*32+32] for i,role in enumerate(ROLES)}
    for role, value in seeds.items():
        expected = (ROOT/'backend/internal/pkg/plugintrust'/(role+'.pub')).read_bytes().strip()
        derived = Ed25519PrivateKey.from_private_bytes(value).public_key()
        public = derived.public_bytes(serialization.Encoding.Raw,serialization.PublicFormat.Raw)
        if base64.b64encode(public) != expected:
            raise ValueError('Public key mismatch for '+role)
    directory.mkdir(mode=0o700,exist_ok=False)
    for role,value in seeds.items():
        with os.fdopen(os.open(directory/(role+'.seed'),os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),'wb') as out:
            out.write(base64.b64encode(value)+b'\n')


if __name__ == '__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('directory',type=Path)
    args=parser.parse_args()
    recover(getpass.getpass('Original UPDATE_SIGNING_KEY: '),
            getpass.getpass('Encrypted recovery text: '),args.directory.resolve())
    print('All three seed files written and checked against the compiled public keys.')
