"""Deliver an authenticated release snapshot. Never print credentials or response bodies."""
import base64
import hashlib
import json
import os
from pathlib import Path
import sys
import time
from urllib import error, parse, request

ENDPOINT = 'https://rssparrow.app/_hooks/site'


class Direct(request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def read_json(req, timeout):
    with request.build_opener(Direct()).open(req, timeout=timeout) as response:
        if response.status != 200 or response.headers.get_content_type() != 'application/json':
            raise ValueError('Unexpected response')
        return json.loads(response.read(32768))


def encode(path):
    entries = [path / 'release.json', *(path / 'docs').iterdir()]
    if any(entry.is_symlink() or not entry.is_file() for entry in entries):
        raise ValueError('Unexpected public entry')
    files = {f.relative_to(path).as_posix(): base64.b64encode(f.read_bytes()).decode('ascii')
             for f in entries}
    body = json.dumps(files, sort_keys=True, separators=(',', ':')).encode('ascii')
    if len(body) > 1024 * 1024:
        raise ValueError('Site exceeds the webhook limit')
    return body


def post_signed(body):
    digest = hashlib.sha256(body).hexdigest()
    url = os.environ['ACTIONS_ID_TOKEN_REQUEST_URL']
    sep = '&' if '?' in url else '?'
    url += sep + parse.urlencode({'audience': ENDPOINT + '#sha256=' + digest})
    identity = read_json(request.Request(url, headers={
        'Authorization': 'Bearer ' + os.environ['ACTIONS_ID_TOKEN_REQUEST_TOKEN']
    }), 10)['value']
    return read_json(request.Request(ENDPOINT, data=body, headers={
        'Authorization': 'Bearer ' + identity, 'Content-Type': 'application/json'
    }), 85)


def report(phase):
    """Report a site job failure without sending logs, exception text or user input."""
    if phase not in ('verify', 'build', 'deliver'):
        raise ValueError('Invalid site failure phase')
    body = json.dumps({'failure': phase}, separators=(',', ':')).encode('ascii')
    try:
        if post_signed(body) != {'status': 'reported'}:
            raise ValueError('Unexpected notice receipt')
    except (OSError, ValueError, KeyError):
        raise SystemExit('Could not confirm the failure report. Inspect the Actions run.') from None
    print('The site workflow acknowledged the failure report.')


def send(body):
    digest = hashlib.sha256(body).hexdigest()
    response = post_signed(body)
    if response.get('status') != 'verified' or response.get('digest') != digest:
        raise ValueError('Live verification did not complete')
    return response


def main(folder):
    body = encode(folder)
    version = json.loads((folder / 'release.json').read_bytes())['version']
    for attempt in range(3):
        try:
            result = send(body)
            if result.get('version') != version:
                raise ValueError('Unexpected deployed version')
            print(f'Website and handbook verified for stable v{version}.')
            with open(os.environ['GITHUB_STEP_SUMMARY'], 'a', encoding='utf-8') as summary:
                summary.write(f'Published **v{version}** to [RSSparrow](https://rssparrow.app/) '
                              'and the [handbook](https://docs.rssparrow.app/).\n')
            return
        except error.HTTPError as exc:
            exc.close()
            print('Website hook returned HTTP', exc.code)
            if exc.code < 500 and exc.code not in (401, 408, 429):
                break
        except (OSError, ValueError, KeyError):
            print('Delivery or live verification failed.')
        if attempt < 2:
            time.sleep(12 * (attempt + 1))
    raise SystemExit('Website delivery failed. Check the deployment log and retry the website job only.')


if __name__ == '__main__':
    if len(sys.argv) == 3 and sys.argv[1] == '--report':
        report(sys.argv[2])
    else:
        main(Path(sys.argv[1]))
