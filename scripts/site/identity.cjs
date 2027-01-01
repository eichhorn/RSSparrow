'use strict'
// Accept only a GitHub Actions identity for this repository's site workflow.
// The caller passes the configured endpoint and consumes each verified jti once.
const crypto = require('node:crypto')
const {performance} = require('node:perf_hooks')

const issuer = 'https://token.actions.githubusercontent.com'
const repo = 'eichhorn/RSSparrow'
const ref = 'refs/heads/main'
const workflow = repo + '/.github/workflows/site.yml@' + ref
const identity = {
  iss: issuer, repository: repo, repository_owner: 'eichhorn',
  repository_id: '1519963839', repository_owner_id: '664037',
  repository_visibility: 'public', runner_environment: 'github-hosted',
  ref, ref_type: 'branch', workflow_ref: workflow
}
const subjects = [
  'repo:' + repo + ':ref:' + ref,
  'repo:eichhorn@664037/RSSparrow@1519963839:ref:' + ref
]

function check(valid) {
  if (!valid) throw new Error('Invalid site identity')
}

function decode(bytes) {
  const obj = JSON.parse(new TextDecoder('utf-8', {fatal: true}).decode(bytes))
  check(obj && typeof obj === 'object' && !Array.isArray(obj))
  return obj
}

function segment(text) {
  const bytes = Buffer.from(text, 'base64url')
  check(bytes.length && bytes.toString('base64url') === text)
  return bytes
}

async function readKeys() {
  // Neither headers nor claims supply a URL or redirect for key retrieval.
  const response = await fetch(issuer + '/.well-known/jwks', {
    redirect: 'error', signal: AbortSignal.timeout(5000)
  })
  check(response.status === 200)
  const chunks = []
  let size = 0
  for await (const chunk of response.body) {
    size += chunk.length
    check(size <= 256 * 1024)
    chunks.push(chunk)
  }
  const result = new Map()
  for (const jwk of decode(Buffer.concat(chunks)).keys) {
    if (jwk.kty !== 'RSA' || (jwk.use !== undefined && jwk.use !== 'sig') ||
        (jwk.alg !== undefined && jwk.alg !== 'RS256')) continue
    check(typeof jwk.kid === 'string' && !result.has(jwk.kid))
    result.set(jwk.kid, crypto.createPublicKey({key: jwk, format: 'jwk'}))
  }
  check(result.size > 0)
  return result
}

let cache = new Map()
let expires = 0
let retry = 0
let pending

async function signingKey(kid) {
  // Combine concurrent lookups and bound upstream requests for unknown kids.
  const now = performance.now()
  if (now < expires && cache.has(kid)) return cache.get(kid)
  if (!pending && now >= retry) {
    retry = now + 30000
    pending = readKeys().then(keys => {
      cache = keys
      expires = performance.now() + 300000
    }).finally(() => { pending = undefined })
  }
  if (pending) await pending
  check(performance.now() < expires && cache.has(kid))
  return cache.get(kid)
}

function validate(claims, audience) {
  for (const [k, value] of Object.entries(identity)) check(claims[k] === value)
  check(claims.aud === audience && subjects.includes(claims.sub))
  check(['workflow_dispatch', 'workflow_run', 'push'].includes(claims.event_name))
  check(!Object.hasOwn(claims, 'environment'))
  check(claims.job_workflow_ref === undefined || claims.job_workflow_ref === workflow)
  const sha = claims.sha
  check(typeof sha === 'string' && /^[0-9a-f]{40}$/.test(sha) && claims.workflow_sha === sha)
  check(claims.job_workflow_sha === undefined || claims.job_workflow_sha === sha)
  for (const k of ['run_id', 'run_number', 'run_attempt', 'check_run_id']) {
    if (k === 'check_run_id' && claims[k] === undefined) continue
    const id = claims[k]
    check((typeof id === 'string' || Number.isSafeInteger(id)) && /^[1-9][0-9]{0,19}$/.test(id))
  }
  check(typeof claims.jti === 'string' && /^[A-Za-z0-9_-]{8,128}$/.test(claims.jti))
  const {iat, nbf, exp} = claims
  const now = Date.now() / 1000
  check([iat, nbf, exp].every(Number.isSafeInteger))
  check(Math.max(iat, nbf) < exp && iat <= now + 10 && nbf <= now + 10 &&
        exp > now - 10 && now - iat <= 300)
}

async function verify(token, bodyBuffer, endpoint) {
  try {
    check(typeof token === 'string' && token.length <= 16384 && Buffer.isBuffer(bodyBuffer))
    check(typeof endpoint === 'string' && endpoint.startsWith('https://'))
    const parts = token.split('.')
    check(parts.length === 3)
    const header = decode(segment(parts[0]))
    check(header.alg === 'RS256' && !Object.hasOwn(header, 'crit'))
    check(typeof header.kid === 'string' && /^[A-Za-z0-9_-]{1,128}$/.test(header.kid))
    const signature = segment(parts[2])
    const key = await signingKey(header.kid)
    const input = Buffer.from(parts[0] + '.' + parts[1], 'utf8')
    check(crypto.verify('RSA-SHA256', input, {key, padding: crypto.constants.RSA_PKCS1_PADDING}, signature))
    const claims = decode(segment(parts[1]))
    validate(claims, endpoint + '#sha256=' + crypto.createHash('sha256').update(bodyBuffer).digest('hex'))
    return claims
  } catch {
    // Keep tokens, claims and request contents out of the workflow's logs.
    throw new Error('Site identity verification failed')
  }
}

module.exports = {verify}
