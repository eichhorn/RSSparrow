"""Prepare a static website snapshot after the caller authenticates the bundle.

The private marketing pages remain local. The publisher supplies structured
release data and a flat handbook archive. Never execute commands in either.
"""
import datetime
import gzip
import hashlib
import html
import io
import json
import os
import re
import shutil
import stat
import tarfile
from pathlib import Path


RELEASES = 'https://github.com/eichhorn/RSSparrow/releases'
PAGES = ('index.html', 'about.html', 'impressum.html', 'privacy.html')
SHARED = {'jetbrains-mono.woff2', 'jetbrains-mono-license.txt', 'logo.svg'}
ASSETS = SHARED | {'bird.svg', 'site.js', 'aviary.js', 'style.css'}
GUIDES = {name + '.html' for name in (
    'architecture', 'browser', 'compose', 'configuration', 'file-layout',
    'first-run', 'index', 'read-later', 'reader', 'releases', 'roadmap', 'traefik',
)}
DOCS = GUIDES | SHARED | {'guide.css', 'guide.js'}
BADGE = re.compile(r'<span class="version">v([0-9.]+) · Stable</span>')


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def read(path, limit):
    """Read only flat files from trusted directories, without following links."""
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, 'rb') as f:
        info = os.fstat(fd)
        require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1, 'Expected a regular file')
        data = f.read(limit + 1)
        require(0 < len(data) <= limit, 'Invalid file size')
        return data


def version_key(version):
    # Keep in sync with scripts/channel.cjs, including the reserved preview series.
    require(re.fullmatch(r'(?:0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){2}(?:\.[1-9][0-9]*)?', version)
            and not version.startswith('0.3.0.'), 'Invalid stable version')
    return tuple(map(int, version.split('.')))


def unique_fields(pairs):
    fields = dict(pairs)
    require(len(fields) == len(pairs), 'Duplicate JSON field')
    return fields


def metadata(raw):
    m = json.loads(raw.decode('utf-8'), object_pairs_hook=unique_fields)
    require(isinstance(m, dict) and set(m) == {
        'version', 'tag', 'channel', 'published_at', 'release', 'compose',
        'image', 'highlight', 'install'}, 'Unexpected metadata fields')
    h = m['highlight']
    require(isinstance(h, dict) and set(h) == {'title', 'description'}, 'Invalid highlight')
    for key, limit in [('title', 128), ('description', 1024)]:
        text = h[key]
        require(isinstance(text, str) and text.strip() == text and 0 < len(text) <= limit
                and not re.search(r'[\x00-\x1f\x7f]', text), 'Invalid highlight text')
    v = m['version']
    version_key(v)
    require(m['channel'] == 'stable' and m['tag'] == 'v' + v, 'Expected stable release')
    require(m['release'] == f'{RELEASES}/tag/v{v}' and
            m['compose'] == f'{RELEASES}/download/v{v}/compose.yaml', 'Invalid release URL')
    published = datetime.datetime.fromisoformat(m['published_at'].replace('Z', '+00:00'))
    require(published.tzinfo is not None, 'Expected a release timestamp with timezone')
    prefix = f'ghcr.io/eichhorn/rssparrow:{v}@sha256:'
    require(re.fullmatch(re.escape(prefix) + '[0-9a-f]{64}', m['image']), 'Invalid image pin')
    require(m['install'] == 'mkdir rssparrow && cd rssparrow\ncurl -fSLO ' + m['compose']
            + '\ndocker compose run --rm init\ndocker compose up -d --wait', 'Unexpected install command')
    return m


def plain(markup):
    return html.unescape(re.sub('<[^>]+>', '', markup))


def handbook(compressed, m):
    # Bound decompression before parsing tar headers. Never extract paths or
    # archive metadata to disk. Only copy bytes under exact allowlisted names.
    cap = 4 * 1024 * 1024
    with gzip.GzipFile(fileobj=io.BytesIO(compressed)) as stream:
        raw = stream.read(cap + 1)
    require(len(raw) <= cap, 'Oversized handbook')
    docs = {}
    with tarfile.open(fileobj=io.BytesIO(raw), mode='r:') as archive:
        for item in archive:
            require(item.name in DOCS and item.name not in docs and
                    item.type in (tarfile.REGTYPE, tarfile.AREGTYPE) and not item.issparse()
                    and not item.linkname and not item.pax_headers and 0 < item.size <= 1024 * 1024,
                    'Invalid handbook member')
            docs[item.name] = archive.extractfile(item).read()
    require(docs.keys() == DOCS, 'Incomplete handbook')
    stamp = '<article><small>Web &amp; Feed Hub · ' + m['tag'] + '</small>'
    for name in GUIDES:
        require(docs[name].decode('utf-8').count(stamp) == 1, 'Handbook version mismatch')
    compose = docs['compose.html'].decode('utf-8')
    require(f'href="{m["compose"]}"' in compose and
            re.findall(r'(?m)^ +image: (ghcr\.io/eichhorn/rssparrow:\S+)$', plain(compose))
            == [m['image']], 'Handbook compose mismatch')
    install = plain(docs['index.html'].decode('utf-8'))
    require('release=' + m['compose'].rsplit('/', 1)[0] + '\n' in install,
            'Handbook install mismatch')
    return docs


def roadmap(page, old, m):
    """Preserve past and planned milestones. Refresh a reissued card in place."""
    label = f'v{old} · Stable'
    current = re.findall(r'<li class="now">.*?</li>', page, re.S)
    markers = re.findall(r'<button type="button" class="now" .*?</button>', page)
    require(len(current) == len(markers) == 1, 'Expected a single current milestone')
    card, marker = current[0], markers[0]
    fields = re.search(r'<small>([^<]*)</small><strong>([^<]*)</strong>'
                       r'<span class="road-copy">([^<]*)</span>', card)
    require(fields and fields[1] == label and f'aria-label="{fields[2]} · {label}"' in marker,
            'Mismatched roadmap')
    title = html.escape(m['highlight']['title'])
    description = html.escape(m['highlight']['description'])
    new_label = m['tag'] + ' · Stable'
    if old == m['version'] and (fields[2], fields[3]) == (title, description):
        return page
    new_card = card.replace(fields[0], f'<small>{new_label}</small><strong>{title}</strong>'
                            f'<span class="road-copy">{description}</span>')
    new_card = re.sub(r'(<p id="step-\d+" hidden>)[^<]*(</p>)',
                      lambda match: match[1] + description + match[2], new_card)
    new_marker = marker.replace(fields[2] + ' · ' + label, title + ' · ' + new_label)
    if old != m['version']:
        def past(text):
            return (text.replace('class="now"', 'class="past"')
                    .replace(' aria-current="step"', '').replace(label, 'v' + old))
        new_card = past(card) + '\n' + new_card
        new_marker = past(marker) + '\n' + new_marker
    page = page.replace(card, new_card).replace(marker, new_marker)
    count = page.count('class="road-card"')
    require(2 * count == page.count('aria-controls="milestone-detail"'),
            'Roadmap dot count mismatch')
    for pattern, numbers, width in [(r'(class="road-num">)\d+', range(1, count + 1), 2),
                                    (r'(id="step-)\d+', range(count), 1)]:
        values = iter(numbers)
        page, n = re.subn(pattern, lambda match: match[1] + str(next(values)).zfill(width), page)
        require(n == count, 'Roadmap numbering mismatch')
    return page


def pages(base, m):
    result = {name: read(base / name, 1024 * 1024).decode('utf-8') for name in PAGES}
    old_versions = BADGE.findall(result['index.html'])
    require(len(old_versions) == 2, 'Missing release badges')
    old = old_versions[0]
    require(version_key(old) <= version_key(m['version']), 'Refusing a downgrade')
    if (base / 'release.json').exists():
        previous = metadata(read(base / 'release.json', 16384))
        require(previous['version'] == old, 'Inconsistent installed version')
        if old == m['version']:
            require(previous['image'] == m['image'] and previous['published_at'] == m['published_at'],
                    'Release identity changed')
    for name, page in result.items():
        require(BADGE.findall(page) == [old, old], 'Inconsistent version badges')
        if name == 'index.html':
            page = roadmap(page, old, m)
            old_url = f'{RELEASES}/download/v{old}/compose.yaml'
            require(page.count(old_url) == 2, 'Unexpected number of download links')
            page = page.replace(old_url, m['compose'])
            snippet = re.findall(r'<pre id="commands"[^>]*><code>(.*?)</code></pre>', page, re.S)
            require(len(snippet) == 1 and plain(snippet[0]) == m['install'] and
                    f'href="{m["compose"]}"' in page, 'Install command mismatch')
        page = page.replace(f'v{old} · Stable', m['tag'] + ' · Stable')
        require(page.count(' · Stable') == (5 if name == 'index.html' else 2),
                'Unexpected release marker count')
        result[name] = page.encode('utf-8')
    return result


def stage(base: Path, output: Path, bundle: Path) -> dict:
    """Create a fresh snapshot in output. The caller owns locking and cutover."""
    require(not base.is_symlink() and not bundle.is_symlink(), 'Unexpected directory link')
    raw = read(bundle / 'release.json', 16384)
    archive = read(bundle / 'docs.tar.gz', 2 * 1024 * 1024)
    checks = ''.join(hashlib.sha256(data).hexdigest() + '  ' + name + '\n'
                     for name, data in [('release.json', raw), ('docs.tar.gz', archive)])
    require(read(bundle / 'SHA256SUMS', 256) == checks.encode('ascii'), 'Bundle checksum mismatch')
    m = metadata(raw)
    docs = handbook(archive, m)
    files = pages(base, m)
    files['release.json'] = raw
    output.mkdir()
    try:
        folder = output / 'docs'
        folder.mkdir()
        for item in base.iterdir():
            if item.name in ASSETS or re.fullmatch(r'[A-Za-z0-9_-]+\.(?:png|jpe?g|webp|avif|ico)', item.name):
                files[item.name] = read(item, 16 * 1024 * 1024)
        for root, contents in ((output, files), (folder, docs)):
            root.chmod(0o755)
            for name, data in contents.items():
                target = root / name
                target.write_bytes(data)
                target.chmod(0o644)
    except Exception:
        shutil.rmtree(output)
        raise
    return m
