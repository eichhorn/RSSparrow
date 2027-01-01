"""Verify a body-bound GitHub Actions identity before accepting site data.

Use the system PyJWT and cryptography packages. The caller supplies its configured
HTTPS endpoint (never a request header) and consumes each verified jti once.
"""

import hashlib
import json
import re
import threading
import time
import urllib.request

import jwt

ISSUER = "https://token.actions.githubusercontent.com"
JWKS = ISSUER + "/.well-known/jwks"
REPO = "eichhorn/RSSparrow"
REF = "refs/heads/main"
WORKFLOW = f"{REPO}/.github/workflows/site.yml@{REF}"
IDENTITY = {
    "repository": REPO,
    "repository_owner": "eichhorn",
    "repository_id": "1519963839",
    "repository_owner_id": "664037",
    "repository_visibility": "public",
    "ref": REF,
    "ref_type": "branch",
    "workflow_ref": WORKFLOW,
    "runner_environment": "github-hosted",
}
SUBJECTS = (
    f"repo:{REPO}:ref:{REF}",
    f"repo:eichhorn@664037/RSSparrow@1519963839:ref:{REF}",
)
EVENTS = ("workflow_dispatch", "workflow_run", "push")
MAX_AGE = 300


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def _read_keys():
    # Never derive a URL or select a key source from unverified token data.
    with urllib.request.build_opener(_NoRedirect()).open(JWKS, timeout=5) as response:
        data = response.read(256 * 1024 + 1)
    if len(data) > 256 * 1024:
        raise ValueError("Oversized signing key set")
    keys = {}
    for key in json.loads(data)["keys"]:
        if (key.get("kty") == "RSA" and key.get("use", "sig") == "sig"
                and key.get("alg", "RS256") == "RS256"):
            keys[key["kid"]] = jwt.algorithms.RSAAlgorithm.from_jwk(json.dumps(key))
    if not keys:
        raise ValueError("Missing signing keys")
    return keys


_lock = threading.Lock()
_keys = {}
_expires = _retry = 0.0


def _signing_key(kid):
    # Limit upstream requests even for a stream of unrelated key identifiers.
    global _keys, _expires, _retry
    with _lock:
        now = time.monotonic()
        if now >= _retry and (kid not in _keys or now >= _expires):
            _retry = now + 30
            _keys = _read_keys()
            _expires = now + 300
        if now >= _expires or kid not in _keys:
            raise ValueError("Unknown signing key")
        return _keys[kid]


def _check_claims(claims, audience):
    if any(claims.get(k) != v for k, v in IDENTITY.items()):
        raise ValueError("Wrong deployment workflow")
    if (claims["iss"] != ISSUER or claims["aud"] != audience or claims["sub"] not in SUBJECTS
            or claims["event_name"] not in EVENTS or "environment" in claims
            or claims.get("job_workflow_ref", WORKFLOW) != WORKFLOW):
        raise ValueError("Wrong deployment context")
    sha = claims["sha"]
    if (not re.fullmatch("[0-9a-f]{40}", sha) or claims["workflow_sha"] != sha
            or claims.get("job_workflow_sha", sha) != sha):
        raise ValueError("Wrong workflow revision")
    for k in ("run_id", "run_number", "run_attempt", "check_run_id"):
        if k == "check_run_id" and k not in claims:
            continue
        if not re.fullmatch("[1-9][0-9]{0,19}", str(claims[k])):
            raise ValueError("Invalid run identifier")
    if not re.fullmatch("[A-Za-z0-9_-]{8,128}", claims["jti"]):
        raise ValueError("Invalid token identifier")
    if (any(type(claims[k]) is not int for k in ("iat", "nbf", "exp"))
            or time.time() - claims["iat"] > MAX_AGE
            or max(claims["iat"], claims["nbf"]) >= claims["exp"]):
        raise ValueError("Invalid token age")


def verify(token: str, body: bytes, endpoint: str) -> dict:
    """Return authenticated claims, or raise ValueError without logging a token."""
    try:
        if not isinstance(token, str) or not 1 <= len(token) <= 16384:
            raise ValueError("Invalid token size")
        header = jwt.get_unverified_header(token)
        if (header["alg"] != "RS256" or "crit" in header
                or not re.fullmatch("[A-Za-z0-9_-]{1,128}", header["kid"])):
            raise ValueError("Invalid signing header")
        audience = endpoint + "#sha256=" + hashlib.sha256(body).hexdigest()
        claims = jwt.decode(
            token, _signing_key(header["kid"]), algorithms=["RS256"],
            audience=audience, issuer=ISSUER, leeway=10,
            options={"strict_aud": True, "require": [
                "iss", "aud", "sub", "exp", "iat", "nbf", "jti", "sha", "workflow_sha",
                "event_name", "run_id", "run_number", "run_attempt",
            ]},
        )
        _check_claims(claims, audience)
        return claims
    except Exception:
        # Malformed input, invalid signatures and unavailable signing keys all fail closed.
        raise ValueError("Site identity verification failed") from None
