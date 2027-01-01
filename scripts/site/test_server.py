"""Contract tests for the two n8n operations without any external service."""
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import deliver
import server
import snapshot
from test_render import bundle, release, template


class WorkflowTest(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name).resolve()
        source = self.root / 'site-start'
        source.mkdir()
        template(source, release('0.3.2.1'))
        snapshot.change(self.root, source)
        data = self.root / 'data'
        data.mkdir()
        bundle(data, release('0.3.2.2'))
        self.body = deliver.encode(data)
        self.tx = server.Transaction(self.root)
        self.claims = dict(jti='unique-test', run_number='30', run_attempt='1')

    def test_nodes(self):
        flow = json.loads(Path(__file__).with_name('workflow.json').read_text())
        trigger, stage, activate = flow['nodes']
        self.assertEqual('http://n8n:5678/webhook/' + trigger['parameters']['path'], server.WORKFLOW)
        self.assertEqual(trigger['parameters']['responseMode'], 'lastNode')
        for parent, node, endpoint in [(trigger, stage, '/stage'), (stage, activate, '/activate')]:
            self.assertEqual(flow['connections'][parent['name']]['main'][0][0]['node'], node['name'])
            self.assertEqual(node['parameters']['url'], 'http://rssparrow-site:8181' + endpoint)
            self.assertEqual(node['parameters']['method'], 'POST')
        self.assertFalse(flow['active'])

    def test_order_and_receipt(self):
        def workflow(ticket):
            with self.assertRaises(PermissionError):
                self.tx.advance('/activate', ticket, '123')
            new = self.tx.advance('/stage', ticket, '123')['ticket']
            self.assertNotEqual(ticket, new)
            with self.assertRaises(PermissionError):
                self.tx.advance('/activate', ticket, '123')
            self.assertEqual(snapshot.active(self.root).name, 'site-start')
            return self.tx.advance('/activate', new, '123')

        activate = snapshot.activate
        with patch.object(snapshot, 'activate', lambda *args: activate(*args, verify=lambda p: None)):
            result = self.tx.publish(self.claims, self.body, workflow)
        self.assertEqual(result['version'], '0.3.2.2')
        self.assertEqual(result['status'], 'verified')
        self.assertTrue(snapshot.active(self.root).name.endswith(result['digest']))
        with self.assertRaises(FileExistsError):
            self.tx.publish(self.claims, self.body, workflow)

    def test_unauthorized_callback_and_timeout(self):
        def workflow(ticket):
            with self.assertRaises(PermissionError):
                self.tx.advance('/stage', 'wrong', '123')
            self.stale = self.tx.advance('/stage', ticket, '123')['ticket']
            return {'status': 'verified'}
        with self.assertRaises(ValueError):
            self.tx.publish(self.claims, self.body, workflow)
        with self.assertRaises(PermissionError):
            self.tx.advance('/activate', self.stale, '123')
        self.assertEqual(snapshot.active(self.root).name, 'site-start')

    def test_execution_mismatch(self):
        def workflow(ticket):
            new = self.tx.advance('/stage', ticket, '123')['ticket']
            return self.tx.advance('/activate', new, '124')
        with self.assertRaises(PermissionError):
            self.tx.publish(self.claims, self.body, workflow)
        self.assertEqual(snapshot.active(self.root).name, 'site-start')
