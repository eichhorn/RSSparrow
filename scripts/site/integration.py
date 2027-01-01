"""One disposable n8n execution on an internal Docker network. No production endpoints."""
import hashlib
import http.server
from pathlib import Path
import tempfile
import threading
import time
from urllib import error, request
from unittest.mock import patch

from cryptography.hazmat.primitives.asymmetric import rsa
import jwt

import auth
import deliver
import render
import server
import snapshot
from test_render import bundle, release, template


def exercise(root):
    before = root / 'site-start'
    before.mkdir()
    template(before, release('0.3.2.1'))
    snapshot.change(root, before)
    data = root / 'data'
    if Path('/verified/release.json').is_file():
        data = Path('/verified')
        print('Using verified GitHub release files.')
    else:
        data.mkdir()
        bundle(data, release('0.3.2.2'))
        print('Using a fixture for an unreleased checkout.')
    expected = render.metadata((data / 'release.json').read_bytes())
    body = deliver.encode(data)
    digest = hashlib.sha256(body).hexdigest()
    key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    now = int(time.time())
    claims = dict(auth.IDENTITY, iss=auth.ISSUER, sub=auth.SUBJECTS[1], event_name='push',
                  iat=now, nbf=now-10, exp=now+180, jti='disposable-event',
                  run_id='100', run_number='30', run_attempt='1', sha='a'*40, workflow_sha='a'*40,
                  aud=deliver.ENDPOINT + '#sha256=' + digest)
    token = jwt.encode(claims, key, algorithm='RS256', headers={'kid': 'disposable'})
    headers = {'Authorization': 'Bearer ' + token, 'Content-Type': 'application/json'}
    endpoint = 'http://127.0.0.1:8181/notify'

    def reject(req, code):
        try:
            request.urlopen(req, timeout=5).close()
            raise AssertionError('Unexpected success')
        except error.HTTPError as e:
            e.close()
            assert e.code == code, (e.code, code)

    with http.server.ThreadingHTTPServer(('', 8181), server.Handler) as receiver:
        receiver.transaction = server.Transaction(root)
        receiver.verify = auth.verify
        thread = threading.Thread(target=receiver.serve_forever, daemon=True)
        thread.start()
        try:
            for path, code in [('notify', 401), ('stage', 403), ('activate', 403)]:
                reject(request.Request('http://127.0.0.1:8181/' + path, data=b'{}'), code)
            activate = snapshot.activate

            def check(path):
                assert path == snapshot.active(root)
                assert (path / 'release.json').read_bytes() == (data / 'release.json').read_bytes()
                assert all((path / 'docs' / name).is_file() for name in render.DOCS)

            with (patch.object(snapshot, 'activate', lambda *args: activate(*args, verify=check)),
                    patch.object(auth, '_signing_key', return_value=key.public_key())):
                reject(request.Request(endpoint, data=body+b' ', headers=headers), 401)
                receipt = deliver.read_json(request.Request(endpoint, data=body, headers=headers), 65)
                reject(request.Request(endpoint, data=body, headers=headers), 409)
            assert receipt == dict(status='verified', version=expected['version'], digest=digest)
            assert snapshot.active(root).name.endswith(digest)
            print('Disposable n8n workflow, both callbacks, signature and replay checks passed.')
        finally:
            receiver.shutdown()
            thread.join()


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as work:
        exercise(Path(work).resolve())
