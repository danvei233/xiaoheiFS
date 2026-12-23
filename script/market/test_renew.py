import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

from renew import b64, decode, encode, renew


class Renewal(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.keys = {}
        for role in ['revoke', 'index']:
            key = Ed25519PrivateKey.generate()
            self.keys[role.upper() + '_SIGNING_KEY'] = b64(key.private_bytes(
                serialization.Encoding.Raw, serialization.PrivateFormat.Raw, serialization.NoEncryption()))
            (self.root / (role + '.pub')).write_text(b64(key.public_key().public_bytes(
                serialization.Encoding.Raw, serialization.PublicFormat.Raw)))
            item = {'rules': [{'id': 'disabled'}]} if role == 'revoke' else {'plugins': [], 'min_security': 10}
            msg = encode(dict(item, schema=1, issued=10, expires=30, sequence=10))
            (self.root / (role + '.json')).write_bytes(encode(dict(payload=b64(msg), signature=b64(key.sign(msg)))))
        env = patch.dict('os.environ', self.keys)
        env.start()
        self.addCleanup(env.stop)

    def test_refresh(self):
        renew(self.root, 20, self.root)
        renew(self.root, 40, self.root)
        def payload(role):
            return json.loads(decode(json.loads((self.root / (role + '.json')).read_text())['payload']))
        self.assertEqual(payload('revoke')['rules'], [{'id': 'disabled'}])
        self.assertEqual(payload('index')['min_security'], 40)
        self.assertEqual(payload('index')['plugins'], [])

    def test_refuse(self):
        for now in [9, 10, 30]:
            with self.assertRaises(ValueError):
                renew(self.root, now, self.root)
        before = (self.root / 'revoke.json').read_bytes()
        with patch.dict('os.environ', INDEX_SIGNING_KEY=self.keys['REVOKE_SIGNING_KEY']):
            with self.assertRaises(InvalidSignature):
                renew(self.root, 20, self.root)
        path = self.root / 'index.json'
        data = json.loads(path.read_bytes())
        data['payload'] = b64(b'{}')
        path.write_bytes(encode(data))
        with self.assertRaises(InvalidSignature):
            renew(self.root, 20, self.root)
        self.assertEqual((self.root / 'revoke.json').read_bytes(), before)
