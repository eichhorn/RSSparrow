"""Check request binding and fresh identity acquisition on bounded retries."""
import hashlib
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
from urllib import error, parse
import deliver


class DeliveryTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.folder = Path(temp.name)
        (self.folder / 'release.json').write_text('{"version":"0.3.2.2"}')
        (self.folder / 'docs').mkdir()
        (self.folder / 'docs/index.html').write_bytes(b'test')
        env = patch.dict(os.environ, ACTIONS_ID_TOKEN_REQUEST_URL='https://example.org/identity?api=1',
                         ACTIONS_ID_TOKEN_REQUEST_TOKEN='fixture',
                         GITHUB_STEP_SUMMARY=str(self.folder / 'result'))
        env.start()
        self.addCleanup(env.stop)
        self.data = deliver.encode(self.folder)
        self.digest = hashlib.sha256(self.data).hexdigest()

    @patch('deliver.time.sleep')
    @patch('deliver.read_json')
    def test_authentication_retry(self, read, sleep):
        read.side_effect = [{'value': 'first'}, error.HTTPError('', 401, '', None, None),
                            {'value': 'second'}, dict(status='verified', version='0.3.2.2', digest=self.digest)]
        deliver.main(self.folder)
        sleep.assert_called_once_with(12)
        for i in [0, 2]:
            query = parse.urlsplit(read.call_args_list[i][0][0].full_url).query
            self.assertEqual(parse.parse_qs(query)['audience'], [deliver.ENDPOINT + '#sha256=' + self.digest])
            req = read.call_args_list[i+1][0][0]
            self.assertEqual(req.full_url, deliver.ENDPOINT)
            self.assertEqual(req.data, self.data)
        self.assertIn('0.3.2.2', (self.folder / 'result').read_text())

    @patch('deliver.read_json')
    def test_wrong_receipt(self, read):
        read.side_effect = [{'value': 'fixture'}, dict(status='verified', digest='wrong')]
        with self.assertRaises(ValueError):
            deliver.send(self.data)
        self.assertFalse((self.folder / 'result').exists())

    @patch('deliver.read_json')
    def test_signed_failure_notice(self, read):
        for phase in ('verify', 'build', 'deliver'):
            read.reset_mock()
            read.side_effect = [{'value': 'fixture'}, {'status': 'reported'}]
            deliver.report(phase)
            data = ('{"failure":"' + phase + '"}').encode('ascii')
            self.assertEqual(read.call_args_list[1][0][0].data, data)
            audience = parse.parse_qs(parse.urlsplit(read.call_args_list[0][0][0].full_url).query)['audience']
            self.assertEqual(audience, [deliver.ENDPOINT + '#sha256=' + hashlib.sha256(data).hexdigest()])
        read.reset_mock()
        with self.assertRaises(ValueError):
            deliver.report('untrusted input')
        read.assert_not_called()
        read.side_effect = [{'value': 'fixture'}, {'status': 'verified'}]
        with self.assertRaises(SystemExit):
            deliver.report('build')
