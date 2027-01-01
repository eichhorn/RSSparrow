"""One disposable n8n execution on an internal Docker network. No production endpoints."""
import http.server
from pathlib import Path
import tempfile
import threading
from urllib import error, request
from unittest.mock import patch

import deliver
import server
import snapshot
from test_render import bundle, release, template


def exercise(root):
    before = root / 'site-start'
    before.mkdir()
    template(before, release('0.3.2.1'))
    snapshot.change(root, before)
    data = root / 'data'
    data.mkdir()
    bundle(data, release('0.3.2.2'))
    body = deliver.encode(data)
    claims = dict(jti='disposable-event', run_number='30', run_attempt='1')
    tx = server.Transaction(root)
    with http.server.ThreadingHTTPServer(('', 8181), server.Handler) as receiver:
        receiver.transaction = tx
        thread = threading.Thread(target=receiver.serve_forever, daemon=True)
        thread.start()
        try:
            for path, code in [('notify', 401), ('stage', 403), ('activate', 403)]:
                try:
                    request.urlopen('http://127.0.0.1:8181/' + path, data=b'{}', timeout=3).close()
                    raise AssertionError('Unauthenticated request accepted')
                except error.HTTPError as e:
                    e.close()
                    assert e.code == code
            activate = snapshot.activate
            def check(path):
                assert path == snapshot.active(root)
                assert (path / 'release.json').read_bytes() == (data / 'release.json').read_bytes()
            with patch.object(snapshot, 'activate', lambda *args: activate(*args, verify=check)):
                receipt = tx.publish(claims, body)
            assert receipt['status'] == 'verified' and receipt['version'] == '0.3.2.2'
            assert snapshot.active(root).name.endswith(receipt['digest'])
            print('Disposable n8n workflow and both callbacks passed.')
        finally:
            receiver.shutdown()
            thread.join()


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as work:
        exercise(Path(work).resolve())
