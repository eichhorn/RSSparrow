'use strict'
// Exercise the real n8n nodes on loopback. Replace GitHub and Pushover with local endpoints.
const assert = require('node:assert/strict')
const crypto = require('node:crypto')
const fs = require('node:fs')
const http = require('node:http')
const {once} = require('node:events')

const work = process.env.SITE_TEST_ROOT || '/tmp'
const root = (process.env.SITE_TEST_ROOT || '') + '/data/rssparrow'
const input = (process.env.SITE_TEST_ROOT || '') + '/verified/version.json'
const hook = 'http://127.0.0.1:' + (process.env.SITE_TEST_PORT || 5678) + '/webhook/rssparrow-version-update'
const mock = 'http://127.0.0.1:18445'
const commit = 'c'.repeat(40)
const json = path => JSON.parse(fs.readFileSync(path))
const save = (path, data) => fs.writeFileSync(work + '/' + path, JSON.stringify(data), {mode: 0o600, flag: 'wx'})

function bootstrap() {
  const flow = json(__dirname + '/workflow.json')
  assert.equal(flow.id, 'RSSparrowVersion')
  assert.deepEqual(flow.nodes.map(n => n.type), ['webhook', 'httpRequest', 'code', 'readWriteFile', 'pushover']
    .map(type => 'n8n-nodes-base.' + type))
  const [trigger, get, , write, alert] = flow.nodes
  assert.equal(trigger.parameters.authentication, 'jwtAuth')
  const {publicKey, privateKey} = crypto.generateKeyPairSync('rsa', {modulusLength: 2048})
  const jwtAuth = {id: 'LocalTestOnlyJWT', name: 'Local test only'}
  trigger.credentials = {jwtAuth}
  save('credentials.json', [{...jwtAuth, type: 'jwtAuth', data: {
    keyType: 'pemKey', algorithm: 'RS256', publicKey: publicKey.export({type: 'spki', format: 'pem'})
  }}])
  // Only short-lived test requests and the public key survive this process.
  const iat = Math.floor(Date.now() / 1000)
  function token(claims) {
    const body = [{alg: 'RS256', typ: 'JWT'}, {iat, exp: iat + 300, ...claims}]
      .map(value => Buffer.from(JSON.stringify(value)).toString('base64url')).join('.')
    return 'Bearer ' + body + '.' + crypto.sign('RSA-SHA256', Buffer.from(body), privateKey).toString('base64url')
  }
  const version = fs.existsSync(input) ? json(input).version : '0.0.0'
  save('requests.json', {valid: token({version, commit}), expired: token({version, commit, exp: iat - 1}),
    report: token({failure: 'build'})})
  const base = 'https://raw.githubusercontent.com/eichhorn/RSSparrow/'
  assert.ok(get.parameters.url.includes(base))
  get.parameters.url = get.parameters.url.replace(base, mock + '/')
  write.parameters.fileName = write.parameters.fileName.replace('/data/rssparrow/', root + '/')
  fs.mkdirSync(root + '/docs', {recursive: true})
  delete alert.credentials
  alert.type = 'n8n-nodes-base.httpRequest'
  alert.typeVersion = get.typeVersion
  alert.parameters = {method: 'POST', url: mock + '/alert', sendBody: true,
    bodyParameters: {parameters: [{name: 'message', value: alert.parameters.message}]}, options: {}}
  save('workflow.json', flow)
}

async function post(authorization, status = 200) {
  const headers = {'Content-Type': 'application/json'}
  if (authorization) headers.Authorization = authorization
  const response = await fetch(hook, {method: 'POST', headers, body: '{}', redirect: 'error', signal: AbortSignal.timeout(60000)})
  assert.equal(response.status, status)
  if (status === 200) return response.json()
  await response.body?.cancel()
}

async function exercise() {
  const {valid, expired, report} = json(work + '/requests.json')
  const alerts = []
  let downloads = 0
  let mode = 'ok'
  const server = http.createServer(async (req, res) => {
    if (req.method === 'POST' && req.url === '/alert') {
      let body = ''
      for await (const chunk of req) body += chunk
      alerts.push(JSON.parse(body).message)
      return res.writeHead(200, {'Content-Type': 'application/json'}).end('{"status":1}')
    }
    const revision = mode === 'report' ? 'site-stable' : commit
    if (req.method !== 'GET' || req.headers.authorization || req.url !== '/' + revision + '/version.json') {
      return res.writeHead(403).end()
    }
    downloads++
    if (mode === 'missing') return res.writeHead(404).end()
    const bytes = fs.readFileSync(input)
    res.writeHead(200, {'Content-Type': 'text/plain'})
    res.end(mode === 'beta' ? JSON.stringify({...JSON.parse(bytes), channel: 'beta'}) : bytes)
  })
  server.listen(18445, '127.0.0.1')
  await once(server, 'listening')
  try {
    await post(null, 401)
    await post(expired, 403)
    assert.equal(downloads + alerts.length, 0)
    if (!fs.existsSync(input)) return console.log('Missing and expired JWTs rejected. No matching stable release to publish.')
    const {handbook, ...metadata} = json(input)
    const result = await post(valid)
    assert.ok(result.path, 'Expected a file receipt')
    assert.equal(result.version, metadata.version)
    assert.equal(downloads, 1)
    assert.equal(alerts.length, 0)
    for (const file of ['version.json', 'release.json', 'docs/version.json']) assert.deepEqual(json(root + '/' + file), metadata)
    for (const [file, data] of Object.entries(handbook)) {
      assert.ok(fs.readFileSync(root + '/' + file).equals(Buffer.from(data, 'base64')), file)
    }
    for (const test of ['missing', 'beta', 'report', 'write']) {
      mode = test
      if (test === 'write') fs.renameSync(root + '/docs', root + '/saved-docs')
      const count = alerts.length
      await post(test === 'report' ? report : valid)
      assert.equal(alerts.length, count + 1, 'Expected one alert for ' + test)
      assert.match(alerts.at(-1), /RSSparrow/i)
      if (test === 'report') assert.match(alerts.at(-1), /build/i)
      assert.doesNotMatch(alerts.at(-1), /bearer|authorization|eyJ|<html|[a-z0-9+/]{120}/i)
      assert.deepEqual(json(root + '/version.json'), metadata)
    }
    console.log('Verified stock n8n', metadata.tag, 'including JWT, both sites, handbook and four mock alerts.')
  } finally { server.close() }
}

if (process.argv[2] === 'bootstrap') bootstrap()
else if (process.argv[2] === 'exercise') exercise().catch(error => { console.error(error.message); process.exitCode = 1 })
else throw Error('Expected bootstrap or exercise')
