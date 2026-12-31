"""One read-only IMAPS sweep per invocation. Use a dedicated folder."""
import hashlib
import json
import imaplib
import os
from pathlib import Path
import re
import sqlite3
import ssl
import urllib.request
from urllib.parse import urlsplit


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def envfile(key):
    return Path(os.environ[key + "_FILE"]).read_text().strip()


def require(response):
    status, data = response
    if status != "OK":
        raise RuntimeError("IMAP operation failed")
    return data


def sweep():
    os.umask(0o077)
    origin = os.environ["RSSPARROW_ORIGIN"].rstrip("/")
    url = urlsplit(origin)
    if url.scheme != "https" or not url.hostname or url.username or url.path or url.query or url.fragment:
        raise ValueError("Expected HTTPS origin")
    host, user = os.environ["IMAP_HOST"], os.environ["IMAP_USER"]
    folder = os.environ.get("IMAP_FOLDER", "INBOX")
    if not re.fullmatch(r"[a-zA-Z0-9._ /-]+", folder):
        raise ValueError("Invalid folder")
    db = sqlite3.connect(os.environ["MAIL_STATE"])
    db.execute("CREATE TABLE IF NOT EXISTS done(box TEXT,uid INTEGER,PRIMARY KEY(box,uid))")
    client = urllib.request.build_opener(NoRedirect())
    token = envfile("RSSPARROW_INGEST")
    with imaplib.IMAP4_SSL(host, ssl_context=ssl.create_default_context(), timeout=30) as box:
        require(box.login(user, envfile("IMAP_PASSWORD")))
        require(box.select('"'+folder+'"', readonly=True))
        validity = int(box.response("UIDVALIDITY")[1][0])
        key = hashlib.sha256(repr((origin, host, user, folder, validity)).encode()).hexdigest()
        done = {r[0] for r in db.execute("SELECT uid FROM done WHERE box=?", (key,))}
        ids = require(box.uid("search", None, "ALL"))[0].split()
        db.execute("CREATE TABLE IF NOT EXISTS cursor_state(box TEXT PRIMARY KEY, last_uid INTEGER)")
        cursor = db.execute("SELECT last_uid FROM cursor_state WHERE box=?", (key,)).fetchone()
        last = cursor[0] if cursor else 0
        pending = sorted((uid for uid in ids if int(uid) not in done),
                         key=lambda uid: (int(uid) <= last, int(uid)))
        failed = 0
        for uid in pending[:100]:
            try:
                payload = require(box.uid("fetch", uid, "(BODY.PEEK[]<0.2000001>)"))[0][1]
                if not isinstance(payload, bytes) or len(payload) > 2000000:
                    raise ValueError()
                req = urllib.request.Request(origin + "/api/v1/external/newsletters", payload,
                    {"Authorization": "Bearer " + token, "Content-Type": "message/rfc822"})
                with client.open(req, timeout=30) as response:
                    if response.status != 200 or json.loads(response.read(4096)).get("ok") is not True:
                        raise ValueError()
                with db:
                    db.execute("INSERT OR IGNORE INTO done VALUES(?,?)", (key, int(uid)))
            except (OSError, ValueError, IndexError, TypeError, AttributeError):
                failed += 1
        if pending:
            with db:
                db.execute("INSERT OR REPLACE INTO cursor_state VALUES(?,?)", (key,int(pending[:100][-1])))
        db.close()
        print("Imported", min(len(pending), 100)-failed, "Failed", failed)
        if failed:
            raise SystemExit(1)


if __name__ == "__main__":
    try:
        sweep()
    except Exception:
        raise SystemExit("Mailbox sync failed. Check connectivity, configuration and permissions.") from None
