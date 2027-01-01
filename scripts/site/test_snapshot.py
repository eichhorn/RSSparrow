"""Offline publication and rollback exercises."""
import tempfile
import unittest
from pathlib import Path
import deliver
import snapshot
from test_render import template, bundle, release


class PublicationTest(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name).resolve()
        source = self.root / 'site-start'
        source.mkdir()
        template(source, release('0.3.2.9'))
        snapshot.change(self.root, source)
        data = self.root / 'data'
        data.mkdir()
        bundle(data, release('0.3.2.10'))
        self.body = deliver.encode(data)
        self.claims = dict(jti='unique-test', run_number='30', run_attempt='1')

    def test_rollback(self):
        with snapshot.locked(self.root):
            before, after, details = snapshot.prepare(self.root, self.claims, self.body)
            self.assertEqual(details['version'], '0.3.2.10')
            def fail(path):
                self.assertEqual(snapshot.active(self.root), path)
                raise OSError('Health check simulation')
            with self.assertRaises(OSError):
                snapshot.activate(self.root, before, after, fail)
            self.assertEqual(snapshot.active(self.root), before)
            snapshot.activate(self.root, before, after, lambda path: None)
            self.assertEqual(snapshot.active(self.root), after)
            self.assertEqual(snapshot.prepare(self.root, self.claims, self.body)[:2], (after, after))
            with self.assertRaises(ValueError):
                snapshot.prepare(self.root, dict(self.claims, run_number='29'), self.body)

    def test_replay_and_recovery(self):
        snapshot.remember(self.root, self.claims)
        with self.assertRaises(FileExistsError):
            snapshot.remember(self.root, self.claims)
        before, after, _ = snapshot.prepare(self.root, self.claims, self.body)
        (self.root / '.rollback').write_text(before.name)
        snapshot.change(self.root, after)
        with snapshot.locked(self.root):
            self.assertEqual(snapshot.active(self.root), before)
        with self.assertRaises(ValueError):
            snapshot.prepare(self.root, self.claims, b'{"a":1,"a":2}')
