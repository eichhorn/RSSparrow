"""Pack version.json, trigger the n8n webhook and check the published files."""
import base64
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time
from urllib import request

SITE = 'https://rssparrow.app/'
DOCS = 'https://docs.rssparrow.app/'
ENDPOINT = SITE + '_hooks/version'
GUIDES = ('architecture browser compose configuration file-layout first-run '
          'index read-later reader releases roadmap traefik').split()
ASSETS = ['guide.css', 'guide.js', 'jetbrains-mono.woff2', 'jetbrains-mono-license.txt', 'logo.svg']
HANDBOOK = sorted(ASSETS + [guide + '.html' for guide in GUIDES])


def manifest(folder):
    """Only public handbook files may accompany the verified release metadata."""
    docs, release, version = folder / 'docs', folder / 'release.json', folder / 'version.json'
    if (folder.is_symlink() or set(folder.iterdir()) - {release, docs, version}
            or docs.is_symlink() or sorted(f.name for f in docs.iterdir()) != HANDBOOK
            or any(f.is_symlink() or not f.is_file() for f in [release, *docs.iterdir()])
            or version.is_symlink()):
        raise ValueError('Unexpected public entry')
    metadata = json.loads(release.read_bytes())
    metadata['handbook'] = {
        'docs/' + name: base64.b64encode((docs / name).read_bytes()).decode('ascii')
        for name in HANDBOOK
    }
    version.write_text(json.dumps(metadata, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')


class Direct(request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def token(message):
    """Sign the commit and version with the key held by Actions. Never log the token."""
    def encode(data):
        return base64.urlsafe_b64encode(json.dumps(data, separators=(',', ':')).encode()).rstrip(b'=')

    now = int(time.time())
    signing_input = encode({'alg': 'RS256', 'typ': 'JWT'}) + b'.' + encode(
        dict(message, iat=now, exp=now + 60))
    signature = subprocess.check_output([
        'node', '-e',
        "const data = require('node:fs').readFileSync(0);"
        "const sig = require('node:crypto').sign('RSA-SHA256', data, process.env.SITE_SIGNING_KEY);"
        "process.stdout.write(sig.toString('base64url'))"
    ], input=signing_input, stderr=subprocess.DEVNULL)
    return (signing_input + b'.' + signature).decode('ascii')


def post_signed(message):
    req = request.Request(ENDPOINT, data=b'{}', headers={
        'Authorization': 'Bearer ' + token(message), 'Content-Type': 'application/json'
    })
    with request.build_opener(Direct()).open(req, timeout=90) as response:
        if response.status != 200 or response.headers.get_content_type() != 'application/json':
            raise ValueError('Unexpected webhook response')
        result = json.loads(response.read(4096))
        if not isinstance(result, dict):
            raise ValueError('Invalid webhook receipt')
        return result


def report(phase):
    if phase not in ('verify', 'build', 'deliver'):
        raise ValueError('Invalid site failure phase')
    result = post_signed({'failure': phase})
    if result.get('status') != 1 or 'path' in result:
        raise SystemExit('Could not confirm the failure report. Inspect the Actions run.')
    print('Pushover acknowledged the failure report.')


def read_public(url):
    req = request.Request(url, headers={'Cache-Control': 'no-cache'})
    with request.build_opener(Direct()).open(req, timeout=12) as res:
        if res.status != 200:
            raise ValueError('Unexpected response for ' + url)
        return res.read(2097152)


def verify(folder):
    release = (folder / 'release.json').read_bytes()
    for url in (SITE + 'version.json', DOCS + 'version.json', SITE + 'release.json'):
        if read_public(url) != release:
            raise SystemExit('Release data mismatch at ' + url)
    for name in HANDBOOK:
        if read_public(DOCS + name) != (folder / 'docs' / name).read_bytes():
            raise SystemExit('Handbook mismatch at ' + DOCS + name)
    for name in ('index.html', 'about.html', 'privacy.html', 'impressum.html'):
        if b'<script src="/version.js" defer></script>' not in read_public(SITE + name):
            raise SystemExit('Missing version script at ' + SITE + name)
    if read_public(SITE + 'version.js') != Path(__file__).with_name('version.js').read_bytes():
        raise SystemExit('The public version script differs from the checked source.')


def main(folder, commit):
    if not re.fullmatch('[a-f0-9]{40}', commit):
        raise ValueError('Invalid site revision')
    version = json.loads((folder / 'release.json').read_bytes())['version']
    result = post_signed({'commit': commit, 'version': version})
    if result.get('status') == 1 and 'path' not in result:
        with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf-8') as output:
            output.write('notified=true\n')
        raise SystemExit('n8n reported a deployment error to Pushover.')
    if result.get('path') not in ['version.json', 'release.json', 'docs/version.json',
                                  *('docs/' + name for name in HANDBOOK)]:
        raise SystemExit('Unexpected deployment receipt.')
    verify(folder)
    print(f'Website and handbook verified for stable v{version}.')
    with open(os.environ['GITHUB_STEP_SUMMARY'], 'a', encoding='utf-8') as summary:
        summary.write(f'Published **v{version}** to [RSSparrow]({SITE}) and the [handbook]({DOCS}). '
                      f'[Manifest](https://github.com/eichhorn/RSSparrow/blob/{commit}/version.json)\n')


if __name__ == '__main__':
    if sys.argv[1] == '--report':
        report(sys.argv[2])
    elif sys.argv[1] == '--manifest':
        manifest(Path(sys.argv[2]))
    else:
        main(Path(sys.argv[1]), sys.argv[2])
