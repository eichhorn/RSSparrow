"""Receive a signed bundle. Only n8n can advance a live, single-use transaction."""
import http.server
import json
import os
from pathlib import Path
import secrets
import threading
import time
from urllib import error, request

import deliver
import snapshot

ROOT = Path('/srv')
WORKFLOW = 'http://n8n:5678/webhook/rssparrow-stable-site'
LIMIT = 512 * 1024


def webhook(ticket):
    data = json.dumps({'ticket': ticket}).encode()
    req = request.Request(WORKFLOW, data=data, headers={'Content-Type': 'application/json'})
    with request.build_opener(request.ProxyHandler({}), deliver.Direct()).open(req, timeout=70) as r:
        if r.status != 200 or r.headers.get_content_type() != 'application/json':
            raise ValueError('Workflow did not acknowledge the transaction')
        return json.loads(r.read(4096))


class Transaction:
    def __init__(self, root):
        self.root = root
        self.lock = threading.Lock()
        self.pending = None
        self.verified = None

    def issue(self, operation, args):
        ticket = secrets.token_urlsafe(32)
        self.pending = (operation, ticket, time.monotonic() + 60, args)
        return {'ticket': ticket}

    def publish(self, claims, body, run=webhook):
        with snapshot.locked(self.root):
            snapshot.remember(self.root, claims)
            with self.lock:
                self.verified = None
                ticket = self.issue('/stage', (claims, body))['ticket']
            try:
                reply = run(ticket)
                with self.lock:
                    if not self.verified or self.verified != reply:
                        raise ValueError('Missing workflow receipt')
                    return self.verified
            finally:
                with self.lock:
                    self.pending = self.verified = None

    def advance(self, operation, ticket, execution):
        with self.lock:
            if not self.pending:
                raise PermissionError
            action, expected, expires, args = self.pending
            if (operation != action or time.monotonic() >= expires or
                    not secrets.compare_digest(ticket, expected)):
                raise PermissionError
            self.pending = None
            if operation == '/stage':
                staged = snapshot.prepare(self.root, *args)
                return self.issue('/activate', (*staged, execution))
            source, output, details, first = args
            if first != execution:
                raise PermissionError
            snapshot.activate(self.root, source, output)
            print('Verified', details['version'], 'n8n execution', execution, flush=True)
            self.verified = {'status': 'verified', **details}
            return self.verified


class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass  # Never log headers, bodies or request paths.

    def setup(self):
        super().setup()
        self.connection.settimeout(12)

    def reply(self, status, data=None):
        body = json.dumps(data or {'status': 'rejected'}).encode()
        self.send_response(status)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.send_header('Cache-Control', 'no-store')
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == '/health':
            return self.reply(200, {'status': 'ready'})
        self.reply(404)

    def do_POST(self):
        try:
            status, data = self.dispatch()
        except (FileExistsError, BlockingIOError):
            status, data = 409, None
        except PermissionError:
            status, data = 403, None
        except Exception as exc:
            print('Delivery failed', type(exc).__name__,
                  exc.code if isinstance(exc, error.HTTPError) else '', flush=True)
            status, data = 502, None
        self.reply(status, data)

    def dispatch(self):
        tx = self.server.transaction
        if self.path in ('/stage', '/activate'):
            ticket = self.headers.get('X-Site-Ticket', '')
            execution = self.headers.get('X-Site-Execution', '')
            if (not ticket.isascii() or len(ticket) != 43 or not execution.isascii()
                    or not execution.isdigit() or len(execution) > 24):
                return 403, None
            return 200, tx.advance(self.path, ticket, execution)
        if self.path != '/notify':
            return 404, None
        token = self.headers.get('Authorization', '')
        if not token.startswith('Bearer ') or len(self.headers.get_all('Authorization')) != 1:
            return 401, None
        size = self.headers.get('Content-Length', '')
        if ('Transfer-Encoding' in self.headers or not size.isascii() or not size.isdigit()
                or len(size) > 6 or not 1 <= int(size) <= LIMIT or
                len(self.headers.get_all('Content-Length')) != 1 or
                self.headers.get_content_type() != 'application/json'):
            return 400, None
        body = self.rfile.read(int(size))
        if len(body) != int(size):
            return 400, None
        try:
            claims = self.server.verify(token[7:], body, deliver.ENDPOINT)
        except ValueError:
            return 401, None
        print('Accepted GitHub run', claims['run_id'], flush=True)
        return 200, tx.publish(claims, body)


if __name__ == '__main__':
    import auth
    os.umask(0o077)
    with snapshot.locked(ROOT):
        snapshot.active(ROOT)
    with http.server.ThreadingHTTPServer(('', 8181), Handler) as server:
        server.transaction = Transaction(ROOT)
        server.verify = auth.verify
        server.serve_forever()
