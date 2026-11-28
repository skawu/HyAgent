import hashlib
import json
import tempfile
import sys
import unittest
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_packaged_workbench import PREFIX, RUNTIME, verify


class PackagedWorkbenchTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        root = Path(tmp.name)
        self.source, self.app = root/'source', root/'app'
        self.receipt = root/'receipt.json'
        expected = {}
        for name in RUNTIME + ('package.json',):
            relative = PREFIX + name
            src, dst = self.source/relative, self.app/relative
            src.parent.mkdir(parents=True, exist_ok=True)
            dst.parent.mkdir(parents=True, exist_ok=True)
            data = b'{"name": "hyagent-workbench", "main": "./boot.js"}\n' if name == 'package.json' else name.encode()
            src.write_bytes(data)
            dst.write_bytes(data)
            expected[relative] = hashlib.sha256(data).hexdigest()
        self.receipt.write_text(json.dumps({'result': 'PREPARED_SOURCE_NOT_COMPILED_NOT_RELEASE', 'output_sha256': expected}),encoding='utf-8')

    def test_valid_and_upstream_json_minification(self):
        (self.app/PREFIX/'package.json').write_text('{"name":"hyagent-workbench","main":"./boot.js"}',encoding='utf-8')
        result = verify(self.source, self.app, self.receipt)
        self.assertEqual(result['status'], 'WORKBENCH_PAYLOAD_VERIFIED_NOT_LAUNCHED')
        self.assertEqual(len(result['packaged_sha256']), 7)

    def test_missing_runtime(self):
        for name in RUNTIME:
            with self.subTest(name=name):
                target = self.app/PREFIX/name
                data = target.read_bytes()
                target.unlink()
                with self.assertRaises(ValueError):
                    verify(self.source, self.app, self.receipt)
                target.write_bytes(data)

    def test_stale_bridge(self):
        (self.app/PREFIX/'media/bridge.js').write_bytes(b'previous build')
        with self.assertRaisesRegex(ValueError, 'Packaged runtime differs'):
            verify(self.source, self.app, self.receipt)

    def test_source_drift_even_if_packaged_matches(self):
        for root in (self.source, self.app):
            (root/PREFIX/'extension.js').write_bytes(b'changed after receipt')
        with self.assertRaisesRegex(ValueError, 'Overlay source changed'):
            verify(self.source, self.app, self.receipt)

    def test_changed_entrypoint(self):
        (self.app/PREFIX/'package.json').write_text('{"name":"hyagent-workbench","main":"./wrong.js"}',encoding='utf-8')
        with self.assertRaisesRegex(ValueError, 'manifest differs'):
            verify(self.source, self.app, self.receipt)

    def test_linked_payload(self):
        path = self.app/PREFIX/'boot.js'
        path.unlink()
        try:
            path.symlink_to(self.source/PREFIX/'boot.js')
        except OSError:
            self.skipTest('symlinks unavailable')
        with self.assertRaisesRegex(ValueError, 'linked'):
            verify(self.source, self.app, self.receipt)

    def test_missing_receipt_hash(self):
        proof = json.loads(self.receipt.read_text(encoding='utf-8'))
        del proof['output_sha256'][PREFIX+'boot.js']
        self.receipt.write_text(json.dumps(proof),encoding='utf-8')
        with self.assertRaisesRegex(ValueError, 'Overlay source changed'):
            verify(self.source, self.app, self.receipt)

    def test_same_source_is_not_a_package(self):
        with self.assertRaisesRegex(ValueError, 'separate'):
            verify(self.source, self.source, self.receipt)


if __name__ == '__main__':
    unittest.main()
