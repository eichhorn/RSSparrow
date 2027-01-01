'use strict'
// Offline. No network calls, real credentials or persistent key material.
const {test, beforeEach} = require('node:test')
const assert = require('node:assert/strict')
const crypto = require('node:crypto')
const {performance} = require('node:perf_hooks')

const endpoint = 'https://example.org/hook'
const body = Buffer.from('{"version":"0.3.2.2"}')
const repo = 'eichhorn/RSSparrow'
const issuer = 'https://token.actions.githubusercontent.com'
const keypair = () => crypto.generateKeyPairSync('rsa', {modulusLength: 2048})
const key = keypair()
const other = keypair()
const header = {kid: 'test-key', typ: 'JWT', alg: 'RS256'}
const jwk = {kid: header.kid, alg: 'RS256', use: 'sig', ...key.publicKey.export({format: 'jwk'})}
const now = Math.floor(Date.now() / 1000)
const claims = {
  iss: issuer, repository: repo, repository_owner: 'eichhorn', repository_id: '1519963839',
  repository_owner_id: '664037', repository_visibility: 'public', runner_environment: 'github-hosted',
  ref: 'refs/heads/main', ref_type: 'branch', workflow_ref: repo + '/.github/workflows/site.yml@refs/heads/main',
  sub: 'repo:' + repo + ':ref:refs/heads/main', sha: 'a'.repeat(40), workflow_sha: 'a'.repeat(40),
  event_name: 'workflow_dispatch', iat: now, nbf: now - 600, exp: now + 300,
  aud: endpoint + '#sha256=' + crypto.createHash('sha256').update(body).digest('hex'),
  jti: crypto.randomUUID(), run_id: '10000', run_number: '5', run_attempt: '1'
}

function sign(payload = claims, head = header, signer = key) {
  const input = [head, payload].map(obj => Buffer.from(JSON.stringify(obj)).toString('base64url')).join('.')
  return input + '.' + crypto.sign('RSA-SHA256', Buffer.from(input), signer.privateKey).toString('base64url')
}

let verify, fetchMock
const reject = (token, bytes = body, url = endpoint) =>
  assert.rejects(verify(token, bytes, url), {message: 'Site identity verification failed'})

beforeEach(t => {
  delete require.cache[require.resolve('./identity.cjs')]
  fetchMock = t.mock.method(globalThis, 'fetch', async () => Response.json({keys: [jwk]}))
  verify = require('./identity.cjs').verify
})

test('github-hosted main, both subject formats and three allowed events', async () => {
  for (const sub of [claims.sub, 'repo:eichhorn@664037/RSSparrow@1519963839:ref:refs/heads/main']) {
    for (const event_name of ['push', 'workflow_dispatch', 'workflow_run']) {
      const payload = {...claims, sub, event_name, check_run_id: '77',
        job_workflow_ref: claims.workflow_ref, job_workflow_sha: claims.sha}
      assert.deepEqual(await verify(sign(payload), body, endpoint), payload)
    }
  }
  assert.equal(fetchMock.mock.callCount(), 1)
  const [url, options] = fetchMock.mock.calls[0].arguments
  assert.equal(url, issuer + '/.well-known/jwks')
  assert.equal(options.redirect, 'error')
  assert.ok(options.signal instanceof AbortSignal)
})

test('require the complete workflow identity', async () => {
  for (const field of Object.keys(claims)) await reject(sign({...claims, [field]: undefined}))
  const changes = {
    iss: issuer + '/', aud: [claims.aud], sub: 'repo:other/project', event_name: 'pull_request',
    repository: 'other/project', repository_owner: 'other', repository_id: '0',
    repository_owner_id: '99', repository_visibility: 'private', ref_type: 'tag',
    ref: 'refs/heads/another', runner_environment: 'self-hosted', workflow_ref: 'other.yml',
    job_workflow_ref: 'other.yml', sha: 'HEAD', workflow_sha: 'b'.repeat(40),
    job_workflow_sha: 'c'.repeat(40), run_id: 0, run_number: '2.5', run_attempt: ['1'],
    check_run_id: 'abc', jti: '', environment: 'prod', exp: now - 20, iat: now - 400, nbf: now + 60
  }
  for (const [k,v] of Object.entries(changes)) await reject(sign({...claims, [k]: v}))
  await reject(sign({...claims, iat: now + 60}))
  await reject(sign({...claims, exp: String(now + 50)}))
})

test('signature binds the exact body, endpoint, payload and issuer key', async () => {
  const token = sign()
  await reject(token, Buffer.concat([body, Buffer.from('\n')]))
  await reject(token, body, endpoint + '/')
  await reject(sign(claims, header, other))
  const parts = token.split('.')
  parts[1] = Buffer.from(JSON.stringify({...claims, run_id: '9999'})).toString('base64url')
  await reject(parts.join('.'))
})

test('reject malformed or unsupported token formats before any key fetch', async () => {
  for (const item of [null, '', 'not-a-token', 'a'.repeat(16385), 'x.y.z', sign() + '=',
    sign(claims, {...header, alg: 'none'}), sign(claims, {...header, alg: 'HS256'}),
    sign(claims, {...header, crit: ['extra']}), sign(claims, {...header, kid: ''})]) {
    await reject(item)
  }
  assert.equal(fetchMock.mock.callCount(), 0)
})

test('coalesce concurrent key requests, throttle unknown ids and expire old keys', async t => {
  let time = 0
  t.mock.method(performance, 'now', () => time)
  const token = sign()
  await Promise.all([verify(token, body, endpoint), verify(token, body, endpoint)])
  const unknown = sign(claims, {...header, kid: 'new-key'})
  await reject(unknown)
  assert.equal(fetchMock.mock.callCount(), 1)
  time += 31000
  fetchMock.mock.mockImplementation(async () => Response.json({keys: [{...jwk, kid: 'new-key'}]}))
  await verify(unknown, body, endpoint)
  await reject(token)
  assert.equal(fetchMock.mock.callCount(), 2)
  time += 301000
  fetchMock.mock.mockImplementation(async () => { throw new Error('offline') })
  await reject(unknown)
  await reject(unknown)
  assert.equal(fetchMock.mock.callCount(), 3)
})

test('refuse oversized key documents', async () => {
  fetchMock.mock.mockImplementation(async () =>
    new Response(JSON.stringify({keys: [jwk]}) + ' '.repeat(262145)))
  await reject(sign())
})
