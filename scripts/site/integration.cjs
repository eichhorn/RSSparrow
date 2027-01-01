'use strict'
// Runs only in the disposable Actions instance created by integration.sh.
const assert = require('node:assert/strict')
const crypto = require('node:crypto')
const fs = require('node:fs')
const root = '/data/rssparrow'
const hook = 'http://127.0.0.1:5678/webhook/rssparrow-stable-site'

function bootstrap() {
  const site = root + '/site-start'
  const label = 'v0.3.2.1 · Stable'
  const badge = '<span class="version">' + label + '</span>'
  const download = 'https://github.com/eichhorn/RSSparrow/releases/download/v0.3.2.1/compose.yaml'
  const markup = [
    '<li class="now"><button class="road-card" aria-controls="milestone-detail" aria-current="step">',
    '<span class="road-num">01</span><small>' + label + '</small><strong>First</strong><span class="road-copy">Summary</span></button>',
    '<p id="step-0" hidden>Original detail</p></li>',
    '<button type="button" class="now" aria-label="First · ' + label + '" aria-controls="milestone-detail"></button>',
    '<strong>' + label + '</strong><a href="' + download + '">Download</a>',
    '<pre id="commands"><code>mkdir rssparrow &amp;&amp; cd rssparrow',
    'curl -fSLO ' + download,
    'docker compose run --rm init',
    'docker compose up -d --wait</code></pre>'
  ].join('\n')
  fs.mkdirSync(site)
  for (const name of ['index', 'about', 'impressum', 'privacy']) {
    fs.writeFileSync(site + '/' + name + '.html', badge + (name === 'index' ? markup : 'Text') + badge)
  }
  fs.writeFileSync(site + '/logo.svg', '<svg/>')
  fs.symlinkSync('site-start', root + '/current')
}

function sign(digest) {
  const {publicKey, privateKey} = crypto.generateKeyPairSync('rsa', {modulusLength: 2048})
  const header = {kid: 'disposable', alg: 'RS256', typ: 'JWT'}
  const jwk = {...publicKey.export({format: 'jwk'}), kid: header.kid, alg: header.alg, use: 'sig'}
  fs.writeFileSync('/tmp/issuer.json', JSON.stringify({keys: [jwk]}))
  const now = Math.floor(Date.now() / 1000)
  const claims = {
    iss: 'https://token.actions.githubusercontent.com', repository: 'eichhorn/RSSparrow',
    repository_id: '1519963839', repository_owner: 'eichhorn', repository_owner_id: '664037',
    repository_visibility: 'public', runner_environment: 'github-hosted',
    ref: 'refs/heads/main', ref_type: 'branch', workflow_ref: 'eichhorn/RSSparrow/.github/workflows/site.yml@refs/heads/main',
    sub: 'repo:eichhorn@664037/RSSparrow@1519963839:ref:refs/heads/main',
    sha: 'a'.repeat(40), workflow_sha: 'a'.repeat(40), event_name: 'push',
    aud: 'https://rssparrow.app/_hooks/site#sha256=' + digest,
    iat: now, nbf: now - 10, exp: now + 180, jti: crypto.randomUUID(),
    run_id: '100', run_number: '30', run_attempt: '1'
  }
  const input = [header, claims].map(obj => Buffer.from(JSON.stringify(obj)).toString('base64url')).join('.')
  return 'Bearer ' + input + '.' + crypto.sign('RSA-SHA256', Buffer.from(input), privateKey).toString('base64url')
}

async function post(body, code, authorization) {
  const headers = {'Content-Type': 'application/json'}
  if (authorization) headers.Authorization = authorization
  const response = await fetch(hook, {method: 'POST', headers, body, redirect: 'error', signal: AbortSignal.timeout(60000)})
  assert.equal(response.status, code)
  if (code === 200) return response.json()
  await response.body?.cancel()
}

async function exercise() {
  await post('{}', 401)
  if (!fs.existsSync('/verified/release.json')) {
    console.log('Unsigned webhook rejected. This checkout has no published stable bundle.')
    return
  }
  const names = ['release.json', ...fs.readdirSync('/verified/docs').map(name => 'docs/' + name)].sort()
  const files = Object.fromEntries(names.map(name => [name, fs.readFileSync('/verified/' + name, 'base64')]))
  const expected = JSON.parse(Buffer.from(files['release.json'], 'base64'))
  const body = JSON.stringify(files)
  const digest = crypto.createHash('sha256').update(body).digest('hex')
  const authorization = sign(digest)
  await post(JSON.stringify({...files, 'release.json': 'e30='}), 401, authorization)
  assert.equal(fs.readlinkSync(root + '/current'), 'site-start')
  const receipt = await post(body, 200, authorization)
  assert.equal(receipt.status, 'verified')
  assert.equal(receipt.version, expected.version)
  assert.equal(receipt.digest, digest)
  const active = fs.readlinkSync(root + '/current')
  assert.notEqual(active, 'site-start')
  for (const name of names) {
    assert.ok(fs.readFileSync(root + '/current/' + name, 'base64') === files[name], name)
  }
  assert.ok(fs.readFileSync(root + '/current/index.html', 'utf8').includes(expected.compose))
  await post(body, 409, authorization)
  assert.equal(fs.readlinkSync(root + '/current'), active)
  console.log('Direct n8n workflow verified', expected.tag, 'including signature, file contents and replay rejection.')
}

if (process.argv[2] === 'bootstrap') bootstrap()
else if (process.argv[2] === 'exercise') exercise().catch(err => { console.error(err.message); process.exitCode = 1 })
else throw Error('Expected bootstrap or exercise')
