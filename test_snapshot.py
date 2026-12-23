from unittest import TestCase
from unittest.mock import patch

import snapshot


class ConsistencyTest(TestCase):
    def check(self, security=8, floor=8, catalog=None, rules=None):
        items = [{'id': 'example.sms'}]
        replies = {
            'index': {'min_security': floor, 'plugins': items if catalog is None else catalog},
            'revoke': {'sequence': security, 'rules': [] if rules is None else rules},
        }
        with patch.object(snapshot, 'load', side_effect=replies.get), \
                patch.object(snapshot, 'plugins', return_value=items), \
                patch.object(snapshot.yaml, 'safe_load', return_value=[]):
            return snapshot.current()

    def test_manually_signed_snapshot(self):
        self.assertTrue(self.check())
        self.assertTrue(self.check(security=10))
        self.assertFalse(self.check(catalog=[]))
        self.assertFalse(self.check(rules=[{'id': 'example.sms'}]))
        with self.assertRaises(ValueError):
            self.check(floor=9)
