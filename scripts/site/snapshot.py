"""Transactional static site publishing. One writer, two sites, one pointer."""
import base64
import concurrent.futures
import contextlib
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import tempfile
import time
from urllib import request

import render

SITE = 'https://rssparrow.app/'
DOCS = 'https://docs.rssparrow.app/'
BUNDLE = {'release.json', 'docs.tar.gz', 'SHA256SUMS'}


def unpack(body, folder):
    files = json.loads(body, object_pairs_hook=render.unique_fields)
    render.require(isinstance(files, dict) and files.keys() == BUNDLE, 'Unexpected bundle')
    for name in BUNDLE:
        (folder / name).write_bytes(base64.b64decode(files[name], validate=True))


def check_live(directory):
    targets = {SITE + ('' if name == 'index.html' else name): directory / name
               for name in (*render.PAGES, 'release.json')}
    targets.update({DOCS + ('' if name == 'index.html' else name): directory / 'docs' / name
                    for name in render.GUIDES | {'guide.css', 'guide.js'}})

    def verify(pair):
        url, file = pair
        expected = file.read_bytes()
        req = request.Request(url, headers={'Cache-Control': 'no-cache', 'Accept-Encoding': 'identity'})
        with request.urlopen(req, timeout=5) as response:
            if (response.status != 200 or response.url != url or
                    response.read(len(expected) + 1) != expected):
                raise ValueError(f'Unexpected public file {file.name}')

    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
        list(pool.map(verify, targets.items()))


def change(root, target):
    render.require(target.parent == root and target.is_dir() and not target.is_symlink(),
                   'Invalid snapshot')
    link = root / '.next'
    link.unlink(missing_ok=True)
    link.symlink_to(target.name)
    os.replace(link, root / 'current')


def active(root):
    link = root / 'current'
    render.require(link.is_symlink() and re.fullmatch(r'site-[a-zA-Z0-9._-]+', os.readlink(link)),
                   'Expected a local site pointer')
    dest = link.resolve(strict=True)
    render.require(dest.parent == root, 'Unexpected site pointer')
    return dest


@contextlib.contextmanager
def locked(root):
    with open(root / '.lock', 'a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        pending = root / '.rollback'
        if pending.exists():
            change(root, root / pending.read_text())
            pending.unlink()
        yield


def remember(root, claims):
    """Persist replay protection across restarts without saving credentials."""
    used = root / '.used'
    used.mkdir(exist_ok=True, mode=0o700)
    for path in used.iterdir():
        if time.time() - path.stat().st_mtime > 900:
            path.unlink()
    name = hashlib.sha256(claims['jti'].encode()).hexdigest()
    (used / name).touch(mode=0o600, exist_ok=False)


def prepare(root, claims, body):
    """Prepare a fresh snapshot and return the candidate and its previous target."""
    source = active(root)
    order = (int(claims['run_number']), int(claims['run_attempt']))
    if source.name.startswith('site-run-'):
        previous = tuple(map(int, source.name.split('-')[2:4]))
        render.require(order >= previous, 'Stale publication')
    digest = hashlib.sha256(body).hexdigest()
    name = f'site-run-{order[0]}-{order[1]}-{digest}'
    output = root / name
    with tempfile.TemporaryDirectory() as work:
        bundle = Path(work)
        unpack(body, bundle)
        if source == output:
            meta = render.metadata((source / 'release.json').read_bytes())
        else:
            if output.exists():
                render.require(output.is_dir() and not output.is_symlink(), 'Unexpected stage')
                shutil.rmtree(output)
            meta = render.stage(source, output, bundle)
    return source, output, {'version': meta['version'], 'digest': digest}


def activate(root, source, output, verify=check_live):
    """Keep the original site until the replacement passes public HTTPS checks."""
    render.require(active(root) == source, 'Site changed during staging')
    if source == output:
        verify(output)
        return
    journal = root / '.rollback'
    tmp = root / '.previous'
    tmp.write_text(source.name)
    os.replace(tmp, journal)
    try:
        change(root, output)
        verify(output)
    except BaseException:
        change(root, source)
        journal.unlink()
        raise
    journal.unlink()
    # Keep the bootstrap copy and three previous successful snapshots.
    older = [p for p in root.glob('site-run-*') if p not in (output, source)
             and re.fullmatch(r'site-run-[0-9]+-[0-9]+-[a-f0-9]{64}', p.name)
             and not p.is_symlink()]
    for path in sorted(older, key=lambda p: p.stat().st_mtime, reverse=True)[2:]:
        shutil.rmtree(path, ignore_errors=True)
