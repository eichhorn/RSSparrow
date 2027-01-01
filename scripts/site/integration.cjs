'use strict'
// Runs only in the disposable Actions instance created by integration.sh.
const assert = require('node:assert/strict')
const crypto = require('node:crypto')
const fs = require('node:fs')
const http = require('node:http')
const {once} = require('node:events')
const {setTimeout: delay} = require('node:timers/promises')
const root = '/data/rssparrow'
const hook = 'http://127.0.0.1:5678/webhook/rssparrow-stable-site'
const port = 18445
const probes = new Map([
  ['https://rssparrow.app/release.json', 'release.json'],
  ['https://docs.rssparrow.app/', 'docs/index.html']
])

function bootstrap() {
  // Keep the original conditions, links and expressions. Redirect the two
  // HTTP probes and replace the alert transport in the isolated copy.
  const workflow = JSON.parse(fs.readFileSync('/test/workflow.json'))
  const requests = workflow.nodes.filter(node => node.type === 'n8n-nodes-base.httpRequest')
  assert.deepEqual(requests.map(node => node.parameters.url).sort(), [...probes.keys()].sort())
  for (const node of requests) {
    const name = probes.get(node.parameters.url)
    node.parameters.url = 'http://127.0.0.1:' + port + '/' + name
  }
  const alerts = workflow.nodes.filter(node => node.type === 'n8n-nodes-base.pushover')
  assert.equal(alerts.length, 1)
  for (const node of alerts) {
    const p = node.parameters
    delete node.credentials
    node.type = 'CUSTOM.testAlert'
    node.typeVersion = 1
    node.parameters = {
      title: p.title ?? p.additionalFields?.title,
      message: p.message,
      url: p.url ?? p.additionalFields?.url
    }
  }
  fs.writeFileSync('/tmp/workflow.json', JSON.stringify(workflow))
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

function issuer() {
  const {publicKey, privateKey} = crypto.generateKeyPairSync('rsa', {modulusLength: 2048})
  const header = {kid: 'disposable', alg: 'RS256', typ: 'JWT'}
  const jwk = {...publicKey.export({format: 'jwk'}), kid: header.kid, alg: header.alg, use: 'sig'}
  fs.writeFileSync('/tmp/issuer.json', JSON.stringify({keys: [jwk]}))
  return (digest, attempt = 1) => sign(digest, attempt, header, privateKey)
}

function sign(digest, attempt, header, privateKey) {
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
    run_id: '100', run_number: '30', run_attempt: String(attempt)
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

function lines(path) {
  return fs.existsSync(path) ? fs.readFileSync(path, 'utf8').trim().split('\n') : []
}

async function expectAlert(count) {
  // The response node acknowledges the failure before the alert is sent.
  for (let n = 0; n < 100 && lines('/tmp/alerts').length < count; n++) await delay(50)
  const alerts = lines('/tmp/alerts')
  assert.equal(alerts.length, count)
  const entry = alerts.at(-1)
  assert.ok(!/bearer|authorization|eyJ|integration-only|<html|[a-z0-9+/]{120}/i.test(entry))
  const alert = JSON.parse(entry)
  assert.ok(/RSSparrow/i.test(alert.title))
  assert.ok(alert.url === 'https://github.com/eichhorn/RSSparrow/actions/runs/100')
  return alert.message
}

function verifyChecks(snapshot, names) {
  const checked = lines('/tmp/checks').filter(line => line.startsWith(snapshot + ' '))
    .map(line => line.split(' ')[1])
  assert.deepEqual(checked.sort(), [...names, 'index.html', 'about.html', 'privacy.html', 'impressum.html'].sort())
}

// Docker networking is disabled. Only the two native HTTP nodes use this
// loopback server. A stale handbook response must roll both sites back.
async function run() {
  const server = http.createServer((request, response) => {
    const name = request.url.slice(1)
    if (request.method !== 'GET' || ![...probes.values()].includes(name)) {
      response.writeHead(404).end()
      return
    }
    const current = root + '/current'
    const bytes = fs.readFileSync(current + '/' + name)
    fs.appendFileSync('/tmp/checks', fs.readlinkSync(current) + ' ' + name + '\n')
    const handbook = name === 'docs/index.html'
    response.setHeader('Content-Type', handbook ? 'text/html; charset=utf-8' : 'application/json')
    response.end(handbook && fs.existsSync('/tmp/fail-handbook') ? 'integration-only-mismatched-content' : bytes)
  })
  server.listen(port, '127.0.0.1')
  await once(server, 'listening')
  try { await exercise() } finally { server.close() }
}

async function exercise() {
  await post('{}', 401)
  assert.equal(lines('/tmp/alerts').length, 0)
  if (!fs.existsSync('/verified/release.json')) {
    console.log('Unsigned webhook rejected. This checkout has no published stable bundle.')
    return
  }
  const names = ['release.json', ...fs.readdirSync('/verified/docs').map(name => 'docs/' + name)].sort()
  const files = Object.fromEntries(names.map(name => [name, fs.readFileSync('/verified/' + name, 'base64')]))
  const expected = JSON.parse(Buffer.from(files['release.json'], 'base64'))
  const body = JSON.stringify(files)
  const digest = crypto.createHash('sha256').update(body).digest('hex')
  const sign = issuer()
  const authorization = sign(digest)
  await post(JSON.stringify({...files, 'release.json': 'e30='}), 401, authorization)
  assert.equal(fs.readlinkSync(root + '/current'), 'site-start')
  const receipt = await post(body, 200, authorization)
  assert.equal(receipt.status, 'verified')
  assert.equal(receipt.version, expected.version)
  assert.equal(receipt.digest, digest)
  const active = fs.readlinkSync(root + '/current')
  assert.notEqual(active, 'site-start')
  verifyChecks(active, names)
  for (const name of names) {
    assert.ok(fs.readFileSync(root + '/current/' + name, 'base64') === files[name], name)
  }
  assert.ok(fs.readFileSync(root + '/current/index.html', 'utf8').includes(expected.compose))
  await post(body, 409, authorization)
  assert.equal(fs.readlinkSync(root + '/current'), active)
  assert.equal(lines('/tmp/alerts').length, 0)

  // A signed new attempt must activate its own snapshot, detect a stale
  // public handbook, restore the previous snapshot and raise just one alert.
  fs.writeFileSync('/tmp/fail-handbook', '')
  await post(body, 502, sign(digest, 2))
  // The delivery client retries server errors using a fresh token for the
  // same Actions run and attempt. This must not send a second notification.
  await post(body, 502, sign(digest, 2))
  fs.unlinkSync('/tmp/fail-handbook')
  const failed = lines('/tmp/checks').filter(line => !line.startsWith(active + ' '))
  assert.equal(failed.filter(line => line.endsWith(' release.json')).length, 2)
  assert.equal(failed.filter(line => line.endsWith(' docs/index.html')).length, 2)
  assert.equal(fs.readlinkSync(root + '/current'), active)
  assert.equal(fs.existsSync(root + '/.writer'), false)
  assert.equal(fs.existsSync(root + '/.rollback'), false)
  const message = await expectAlert(1)
  assert.ok(/handbook/i.test(message) && /restored/i.test(message))
  const retry = await post(body, 200, sign(digest, 3))
  assert.equal(retry.digest, digest)
  const recovered = fs.readlinkSync(root + '/current')
  assert.notEqual(recovered, active)
  verifyChecks(recovered, names)
  assert.equal(lines('/tmp/alerts').length, 1)

  // A failed build never produced a site payload. An authenticated failure
  // notice must be acknowledged without activation or new public requests.
  const notice = JSON.stringify({failure: 'build'})
  const token = sign(crypto.createHash('sha256').update(notice).digest('hex'), 4)
  const before = fs.readdirSync(root).sort()
  const checks = lines('/tmp/checks')
  await post(notice, 401)
  assert.equal((await post(notice, 200, token)).status, 'reported')
  assert.ok(/GitHub Actions/i.test(await expectAlert(2)))
  await post(notice, 409, token)
  assert.equal(fs.readlinkSync(root + '/current'), recovered)
  assert.deepEqual(fs.readdirSync(root).sort(), before)
  assert.deepEqual(lines('/tmp/checks'), checks)
  assert.equal(lines('/tmp/alerts').length, 2)
  console.log('Verified n8n publication', expected.tag, 'including both sites, rollback, recovery, replay rejection, deduplicated alerts and a signed build notice.')
}

if (process.argv[2] === 'bootstrap') bootstrap()
else if (process.argv[2] === 'exercise') run().catch(err => { console.error(err.message); process.exitCode = 1 })
else throw Error('Expected bootstrap or exercise')
