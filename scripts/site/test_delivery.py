"""Offline checks for the GitHub manifest, webhook and public file verification."""
import base64
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch
import deliver


class DeliveryTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        mute = patch("builtins.print")
        mute.start()
        self.addCleanup(mute.stop)
        self.work = Path(temp.name)
        self.folder = self.work / 'site-output'
        (self.folder / 'docs').mkdir(parents=True)
        for name in deliver.HANDBOOK:
            (self.folder / 'docs' / name).write_bytes(name.encode() + b'\x00\xff\n')
        self.release = self.folder / 'release.json'
        self.release.write_text('{"version":"0.3.2.2","channel":"stable"}\n')
        deliver.manifest(self.folder)
        self.commit = 'a' * 40
        env = patch.dict(os.environ, GITHUB_OUTPUT=str(self.work / 'output'),
                         GITHUB_STEP_SUMMARY=str(self.work / 'result'))
        env.start()
        self.addCleanup(env.stop)

    def test_manifest(self):
        manifest = self.folder / 'version.json'
        packed = manifest.read_bytes()
        data = json.loads(packed)
        files = data.pop('handbook')
        self.assertEqual(data, json.loads(self.release.read_bytes()))
        self.assertEqual(len(files), 17)
        for path, encoded in files.items():
            self.assertTrue(path.startswith('docs/'))
            self.assertEqual(base64.b64decode(encoded, validate=True), (self.folder / path).read_bytes())
        deliver.manifest(self.folder)
        self.assertEqual(packed, manifest.read_bytes())

    def test_reject_foreign_files(self):
        for name in ['docs/private.txt', '.github', 'docs/nested']:
            path = self.folder / name
            path.touch()
            with self.assertRaises(ValueError):
                deliver.manifest(self.folder)
            path.unlink()
        index = self.folder / 'docs/index.html'
        index.unlink()
        with self.assertRaises(ValueError):
            deliver.manifest(self.folder)
        index.symlink_to(self.release)
        with self.assertRaises(ValueError):
            deliver.manifest(self.folder)

    @patch('deliver.request.build_opener')
    def test_signed_commit(self, opener):
        response = opener.return_value.open.return_value.__enter__.return_value
        response.status = 200
        response.headers.get_content_type.return_value = 'application/json'
        response.read.return_value = b'{"path":"version.json"}'
        claims = {'commit': self.commit, 'version': '0.3.2.2'}
        key = subprocess.check_output(['openssl', 'genrsa', '2048'], stderr=subprocess.DEVNULL)
        with patch.dict(os.environ, SITE_SIGNING_KEY=key.decode()), patch('time.time', return_value=123):
            deliver.post_signed(claims)
        self.assertIsInstance(opener.call_args.args[0], deliver.Direct)
        req = opener.return_value.open.call_args.args[0]
        self.assertEqual(req.full_url, 'https://rssparrow.app/_hooks/version')
        self.assertEqual(req.data, b'{}')
        bearer, jwt = req.get_header('Authorization').split()
        self.assertEqual(bearer, 'Bearer')
        header, payload, signature = jwt.split('.')
        self.assertEqual(json.loads(base64.urlsafe_b64decode(header + '=='))['alg'], 'RS256')
        self.assertEqual(json.loads(base64.urlsafe_b64decode(payload + '==')), dict(claims, iat=123, exp=183))
        public = self.work / 'pub.pem'
        public.write_bytes(subprocess.check_output(['openssl', 'pkey', '-pubout'], input=key))
        sig = self.work / 'sig'
        sig.write_bytes(base64.urlsafe_b64decode(signature + '=='))
        subprocess.run(['openssl', 'dgst', '-sha256', '-verify', public, '-signature', sig],
                       input=f'{header}.{payload}'.encode(), capture_output=True, check=True)

    @patch('deliver.post_signed')
    @patch('deliver.read_public')
    def test_verified_publication(self, read, post):
        files = {deliver.DOCS + name: (self.folder / 'docs' / name).read_bytes()
                 for name in deliver.HANDBOOK}
        for url in (deliver.SITE + 'version.json', deliver.DOCS + 'version.json', deliver.SITE + 'release.json'):
            files[url] = self.release.read_bytes()
        for name in ('index.html', 'privacy.html', 'impressum.html', 'about.html'):
            files[deliver.SITE + name] = b'<script src="/version.js" defer></script>'
        files[deliver.SITE + 'version.js'] = Path(__file__).with_name('version.js').read_bytes()
        post.return_value = {'path': 'docs/architecture.html'}
        read.side_effect = files.__getitem__
        deliver.main(self.folder, self.commit)
        post.assert_called_once_with({'commit': self.commit, 'version': '0.3.2.2'})
        self.assertIn(self.commit, (self.work / 'result').read_text())
        self.assertCountEqual([call.args[0] for call in read.call_args_list], files.keys())
        for url in files:
            with self.subTest(url=url), patch.dict(files, {url: b'old'}), self.assertRaises(SystemExit):
                deliver.verify(self.folder)

    @patch('deliver.post_signed')
    def test_rejected_receipts(self, post):
        with self.assertRaises(ValueError):
            deliver.main(self.folder, 'main')
        post.assert_not_called()
        for result in [{}, {'status': 0}, {'path': '../private'}]:
            post.return_value = result
            with self.assertRaises(SystemExit):
                deliver.main(self.folder, self.commit)
        self.assertFalse((self.work / 'result').exists())
        self.assertFalse((self.work / 'output').exists())

    @patch('deliver.post_signed', return_value={'status': 1})
    def test_notification_and_deduplication(self, post):
        with self.assertRaises(SystemExit):
            deliver.main(self.folder, self.commit)
        self.assertEqual((self.work / 'output').read_text(), 'notified=true\n')
        for phase in ('verify', 'build', 'deliver'):
            deliver.report(phase)
            post.assert_called_with({'failure': phase})
        with self.assertRaises(ValueError):
            deliver.report('user input')
        post.return_value = {'path': 'version.json'}
        with self.assertRaises(SystemExit):
            deliver.report('build')
