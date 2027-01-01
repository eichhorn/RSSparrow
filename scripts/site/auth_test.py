"""Offline tests using an ephemeral test issuer key and no network traffic."""

import hashlib
import io
import json
import time
import unittest
from unittest.mock import patch

import jwt
from cryptography.hazmat.primitives.asymmetric import rsa

import auth


class IdentityTest(unittest.TestCase):
    endpoint = "https://example.org/hook"
    body = b'{"version":"0.3.2.2"}'
    kid = "fixture-only"

    @classmethod
    def setUpClass(cls):
        cls.key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
        public = json.loads(jwt.algorithms.RSAAlgorithm.to_jwk(cls.key.public_key()))
        cls.jwks = json.dumps({"keys": [dict(public, kid=cls.kid, alg="RS256")]}).encode()

    def setUp(self):
        for field, value in (("_keys", {}), ("_expires", 0), ("_retry", 0)):
            p = patch.object(auth, field, value)
            p.start()
            self.addCleanup(p.stop)
        p = patch("urllib.request.build_opener")
        self.fetch = p.start().return_value.open
        self.addCleanup(p.stop)
        self.fetch.side_effect = lambda *a, **kw: io.BytesIO(self.jwks)
        now = int(time.time())
        self.claims = dict(
            auth.IDENTITY, iss=auth.ISSUER, iat=now, nbf=now - 60, exp=now + 300,
            jti="01234567-89ab-cdef-0123-456789abcdef", sub=auth.SUBJECTS[0],
            aud=self.endpoint + "#sha256=" + hashlib.sha256(self.body).hexdigest(),
            event_name="workflow_dispatch", sha="a" * 40, workflow_sha="a" * 40,
            run_id="1234567890", run_number="8", run_attempt="1",
        )

    def sign(self, claims, kid=None):
        return jwt.encode(claims, self.key, algorithm="RS256", headers={"kid": kid or self.kid})

    def test_allowed_identities_and_key_cache(self):
        for sub in auth.SUBJECTS:
            for event in auth.EVENTS:
                claims = dict(self.claims, sub=sub, event_name=event, check_run_id="33",
                              job_workflow_ref=auth.WORKFLOW, job_workflow_sha=self.claims["sha"])
                self.assertEqual(auth.verify(self.sign(claims), self.body, self.endpoint), claims)
        self.fetch.assert_called_once_with("https://token.actions.githubusercontent.com/.well-known/jwks",
                                           timeout=5)

    def test_missing_claims(self):
        for field in self.claims:
            claims = self.claims.copy()
            del claims[field]
            with self.subTest(field=field), self.assertRaises(ValueError):
                auth.verify(self.sign(claims), self.body, self.endpoint)

    def test_conflicting_claims(self):
        now = int(time.time())
        bad = dict(
            iss="https://example.org", aud=[self.claims["aud"]], sub="repo:another/project",
            repository="another/project", repository_id="123", repository_owner_id="321",
            repository_owner="another", repository_visibility="private", ref="refs/heads/feature",
            ref_type="tag", runner_environment="self-hosted", workflow_ref="other.yml",
            workflow_sha="b" * 40, job_workflow_ref="other.yml", job_workflow_sha="b" * 40,
            event_name="pull_request_target", sha="HEAD", environment="prod", jti="",
            run_id="../9", run_attempt="0", run_number="a", check_run_id="-1",
            exp=now - 30, iat=now - 360, nbf=now + 120,
        )
        for field, value in bad.items():
            with self.subTest(field=field), self.assertRaises(ValueError):
                auth.verify(self.sign({**self.claims, field: value}), self.body, self.endpoint)

    def test_exact_endpoint_and_bytes(self):
        token = self.sign(self.claims)
        for body, endpoint in ((self.body + b"\n", self.endpoint), (self.body, self.endpoint + "/")):
            with self.assertRaises(ValueError):
                auth.verify(token, body, endpoint)

    def test_invalid_token_and_signature(self):
        invalid = jwt.encode(self.claims, rsa.generate_private_key(public_exponent=65537,
                            key_size=2048), algorithm="RS256", headers={"kid": self.kid})
        for token in ("", "not-a-token", "x" * 16385, invalid):
            with self.assertRaisesRegex(ValueError, "^Site identity verification failed$"):
                auth.verify(token, self.body, self.endpoint)

    def test_no_refresh_storm(self):
        for kid in ("other", "unknown", "different"):
            with self.assertRaises(ValueError):
                auth.verify(self.sign(self.claims, kid), self.body, self.endpoint)
        self.assertEqual(self.fetch.call_count, 1)

    def test_offline_key_source(self):
        self.fetch.side_effect = TimeoutError()
        with self.assertRaises(ValueError):
            auth.verify(self.sign(self.claims), self.body, self.endpoint)


if __name__ == "__main__":
    unittest.main()
