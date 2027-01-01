"""Offline tests for public snapshot generation using synthetic website assets."""
import hashlib
import html
import io
import json
import tarfile
import tempfile
import unittest
from pathlib import Path

import render


def release(v):
    url = f'{render.RELEASES}/download/v{v}/compose.yaml'
    return {
        'version': v, 'tag': 'v' + v, 'channel': 'stable',
        'release': f'{render.RELEASES}/tag/v{v}', 'compose': url,
        'published_at': '2027-01-01T10:00:00Z',
        'image': f'ghcr.io/eichhorn/rssparrow:{v}@sha256:' + 'a' * 64,
        'highlight': {'title': 'First', 'description': 'Summary'},
        'install': f'mkdir rssparrow && cd rssparrow\ncurl -fSLO {url}\n'
                   'docker compose run --rm init\ndocker compose up -d --wait',
    }


def template(base, m):
    label = m['tag'] + ' · Stable'
    badge = f'<span class="version">{label}</span>'
    card = f'''<li class="now"><button class="road-card" aria-controls="milestone-detail" aria-current="step">
<span class="road-num">01</span><small>{label}</small><strong>First</strong><span class="road-copy">Summary</span></button>
<p id="step-0" hidden>Original detail</p></li>
<li class="future"><button class="road-card" aria-controls="milestone-detail">
<span class="road-num">02</span></button><p id="step-1" hidden>Planned</p></li>
<button type="button" class="now" aria-label="First · {label}" aria-controls="milestone-detail" aria-current="step"></button>
<button type="button" class="future" aria-controls="milestone-detail"></button>
<strong>{label}</strong><a href="{m['compose']}">Download</a>
<pre id="commands"><code>{html.escape(m['install'])}</code></pre>'''
    for name in render.PAGES:
        contents = card if name == 'index.html' else 'Text'
        (base / name).write_text(badge + contents + badge, encoding='utf-8')
    (base / 'logo.svg').write_text('<svg/>')
    (base / '.env').write_text('not public')
    (base / 'backup.json').write_text('not public')


def bundle(folder, m, extra=None, wrong_doc=None):
    manifest = folder / 'release.json'
    manifest.write_text(json.dumps(m), encoding='utf-8')
    archive = folder / 'docs.tar.gz'
    with tarfile.open(archive, 'w:gz', format=tarfile.USTAR_FORMAT) as tar:
        for name in sorted(render.DOCS):
            text = f'<article><small>Web &amp; Feed Hub · {m["tag"]}</small>\n'
            if name == 'compose.html':
                text += f'<a href="{m["compose"]}">Download</a>\n  image: {m["image"]}\n'
            if name == 'index.html':
                text += 'release=' + m['compose'].rsplit('/', 1)[0] + '\n'
            if name == wrong_doc:
                text = text.replace(m['tag'], 'v0.0.0')
            member = tarfile.TarInfo(name)
            data = text.encode('utf-8')
            member.size = len(data)
            tar.addfile(member, io.BytesIO(data))
        if extra:
            tar.addfile(extra)
    (folder / 'SHA256SUMS').write_text(''.join(
        hashlib.sha256(f.read_bytes()).hexdigest() + '  ' + f.name + '\n' for f in (manifest, archive)))


class StageTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.base = Path(work.name) / 'old'
        self.output = Path(work.name) / 'new'
        self.bundle = Path(work.name) / 'bundle'
        self.base.mkdir()
        self.bundle.mkdir()
        self.old = release('0.3.2.9')
        self.new = release('0.3.2.10')
        template(self.base, self.old)

    def stage(self):
        return render.stage(self.base, self.output, self.bundle)

    def test_same_version_and_repeat(self):
        bundle(self.bundle, self.old)
        self.assertEqual(self.stage(), self.old)
        self.assertEqual((self.base / 'index.html').read_bytes(), (self.output / 'index.html').read_bytes())
        self.assertEqual((self.bundle / 'release.json').read_bytes(), (self.output / 'release.json').read_bytes())
        self.assertFalse((self.output / '.env').exists())
        self.assertFalse((self.output / 'backup.json').exists())
        with self.assertRaises(FileExistsError):
            self.stage()
        rerun = self.output.with_name('repeat')
        render.stage(self.output, rerun, self.bundle)
        self.assertEqual((rerun / 'index.html').read_bytes(), (self.output / 'index.html').read_bytes())
        changed = dict(self.old, image=self.old['image'][:-1] + 'b')
        bundle(self.bundle, changed)
        with self.assertRaisesRegex(ValueError, 'identity'):
            render.stage(self.output, rerun.with_name('changed'), self.bundle)

    def test_upgrade_preserves_history_and_escapes_text(self):
        self.new['highlight'] = {'title': 'New "topic" & links', 'description': '<em>text</em>'}
        bundle(self.bundle, self.new)
        self.stage()
        page = (self.output / 'index.html').read_text(encoding='utf-8')
        self.assertEqual(page.count('v0.3.2.10 · Stable'), 5)
        self.assertIn('v0.3.2.9</small>', page)
        self.assertIn('Original detail', page)
        self.assertIn('id="step-2" hidden>Planned', page)
        self.assertIn('class="road-num">03', page)
        self.assertEqual(page.count('New &quot;topic&quot; &amp; links'), 2)
        self.assertEqual(page.count('&lt;em&gt;text&lt;/em&gt;'), 2)
        self.assertEqual(page.count(self.new['compose']), 2)

    def test_invalid_or_older_version(self):
        for version in ('0.3.2.8', '0.3.2', '0.3.0.15', '1.0.0-beta.1', '1.0.0.0', '1.0.00.1'):
            with self.subTest(version=version), self.assertRaises(ValueError):
                bundle(self.bundle, release(version))
                self.stage()
        for key in ('channel', 'image', 'compose', 'install'):
            with self.subTest(key=key), self.assertRaises(ValueError):
                bundle(self.bundle, dict(self.new, **{key: 'invalid'}))
                self.stage()
        self.assertFalse(self.output.exists())

    def test_archive_restrictions(self):
        for name, kind in [('../unexpected', tarfile.REGTYPE), ('/tmp/unexpected', tarfile.REGTYPE),
                           ('index.html', tarfile.REGTYPE), ('bad', tarfile.SYMTYPE)]:
            member = tarfile.TarInfo(name)
            member.type = kind
            bundle(self.bundle, self.new, member)
            with self.assertRaisesRegex(ValueError, 'member'):
                self.stage()
        bundle(self.bundle, self.new, wrong_doc='reader.html')
        with self.assertRaisesRegex(ValueError, 'version mismatch'):
            self.stage()
        (self.bundle / 'release.json').write_text('{}')
        with self.assertRaisesRegex(ValueError, 'checksum mismatch'):
            self.stage()
        self.assertFalse(self.output.exists())

    def test_local_link_never_followed(self):
        bundle(self.bundle, self.new)
        (self.base / 'test.jpg').symlink_to(self.base / '.env')
        with self.assertRaises(OSError):
            self.stage()
        self.assertFalse(self.output.exists())


if __name__ == '__main__':
    unittest.main()
