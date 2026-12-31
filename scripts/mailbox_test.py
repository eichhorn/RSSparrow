"""Loopback integration test with real TLS, IMAP and HTTPS clients."""
import http.server
import os
from pathlib import Path
import secrets
import socketserver
import ssl
import subprocess
import tempfile
import threading
import unittest
from unittest.mock import patch

import imaplib
import mailbox as bridge


class Inbox(socketserver.StreamRequestHandler):
    def handle(self):
        def send(s):
            self.wfile.write(s.encode() + b"\r\n")
        send("* OK ready")
        for line in self.rfile:
            tag, cmd, arg = (line.decode().strip()+" ").split(" ", 2)
            if cmd == "CAPABILITY":
                send("* CAPABILITY IMAP4rev1")
            elif cmd == "EXAMINE":
                send("* 2 EXISTS")
                send("* OK [UIDVALIDITY 22] stable")
            elif cmd == "UID" and arg.upper().startswith("SEARCH"):
                send("* SEARCH 1 2")
            elif cmd == "UID" and "BODY.PEEK" in arg:
                uid = arg.split()[1]
                msg = f"Subject: Report {uid}\r\n\r\nHello"
                send(f"* {uid} FETCH (UID {uid} BODY[]<0> {{{len(msg)}}}")
                send(msg + ")")
            elif cmd == "LOGOUT":
                send("* BYE")
                return
            elif cmd != "LOGIN":
                send(tag + " BAD unexpected operation")
                continue
            send(tag + " OK done")


class Destination(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_POST(self):
        if self.path != "/api/v1/external/newsletters" or self.headers["Content-Type"] != "message/rfc822":
            self.send_error(400)
            return
        body = self.rfile.read(int(self.headers["Content-Length"]))
        self.server.calls.append(body)
        self.send_response(200)
        self.end_headers()
        # Simulate a proxy returning a sign-in page instead of the API.
        self.wfile.write(b"<html>login</html>" if len(self.server.calls)==1 else b'{"ok":true}')


class TestMailbox(unittest.TestCase):
    def test_delivery(self):
        with tempfile.TemporaryDirectory() as root:
            self.exercise(Path(root))

    def exercise(self, root):
        key, crt, auth = (root / n for n in ("key","crt","input"))
        auth.write_text(secrets.token_hex())
        subprocess.run(["openssl","req","-x509","-newkey","rsa:2048","-nodes","-days","1",
                        "-subj","/CN=localhost","-addext","subjectAltName=DNS:localhost",
                        "-keyout",str(key),"-out",str(crt)],check=True,capture_output=True)
        ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        ctx.load_cert_chain(crt,key)
        with socketserver.TCPServer(("127.0.0.1",0),Inbox) as im, http.server.HTTPServer(("127.0.0.1",0),Destination) as api:
            api.calls=[]
            for server in (im,api):
                server.socket=ctx.wrap_socket(server.socket,server_side=True)
                threading.Thread(target=server.serve_forever,daemon=True).start()
            original=imaplib.IMAP4_SSL
            try:
                with patch.dict(os.environ,dict(RSSPARROW_ORIGIN=f"https://localhost:{api.server_port}",IMAP_HOST="localhost",
                     IMAP_USER="fixture",IMAP_PASSWORD_FILE=str(auth),RSSPARROW_INGEST_FILE=str(auth),
                     MAIL_STATE=str(root/"db"),SSL_CERT_FILE=str(crt),NO_PROXY="localhost",no_proxy="localhost")), \
                     patch.object(imaplib,"IMAP4_SSL",lambda host,**kw:original(host,im.server_address[1],**kw)):
                    with self.assertRaises(SystemExit):
                        bridge.sweep()
                    bridge.sweep()
                    bridge.sweep()
                    self.assertEqual(len(api.calls),3)
                    self.assertEqual(api.calls[0],api.calls[2])
            finally:
                im.shutdown()
                api.shutdown()


if __name__=="__main__":
    unittest.main()
