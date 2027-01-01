// Only inspect Compose configuration and generate disposable files. Never start a stack.
const assert = require('node:assert/strict')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const { spawnSync } = require('node:child_process')

const cwd = fs.mkdtempSync(path.join(os.tmpdir(), 'rssparrow-setup-'))
const env = { PATH: process.env.PATH, HOME: cwd }
const file = name => path.join(cwd, 'secrets', name)
const init = () => spawnSync('sh', [path.join(__dirname, 'init-secrets.sh')], { cwd, env })

function checkSecrets() {
  assert.equal(init().status, 0)
  assert.equal(fs.statSync(file('.')).mode & 0o777, 0o700)
  const names = ['db_password', 'app_password', 'app_encryption_key', 'smtp_password', 'setup_code']
  const original = names.map(name => fs.readFileSync(file(name)))
  assert.ok(/^[a-f0-9]{64}$/.test(original.at(-1)))
  assert.equal(init().status, 0)
  names.forEach((name, i) => assert.ok(fs.readFileSync(file(name)).equals(original[i]), name))

  assert.equal(original[2].length, 44)
  const raw = Buffer.from(original[2].toString(), 'base64')
  assert.equal(raw.length, 32)
  assert.equal(raw.toString('base64'), original[2].toString())
  fs.unlinkSync(file('app_encryption_key'))
  fs.writeFileSync(file('app_encryption_key'), Buffer.alloc(44, 33))
  assert.notEqual(init().status, 0)
  fs.unlinkSync(file('app_encryption_key'))
  fs.writeFileSync(file('mail_key'), raw)
  original[2] = raw
  assert.equal(init().status, 0)
  assert.ok(fs.readFileSync(file('app_encryption_key')).equals(original[2]))
  fs.unlinkSync(file('mail_key'))
  fs.writeFileSync(file('mail_key'), Buffer.alloc(32))
  assert.notEqual(init().status, 0)
  fs.unlinkSync(file('mail_key'))

  // An existing source installation may have credentials but no setup code.
  fs.unlinkSync(file('setup_code'))
  assert.equal(init().status, 0)
  assert.ok(/^[a-f0-9]{64}$/.test(fs.readFileSync(file('setup_code'))))
  names.slice(0, -1).forEach((name, i) => assert.ok(fs.readFileSync(file(name)).equals(original[i]), name))
  fs.unlinkSync(file('setup_code'))
  fs.writeFileSync(file('setup_code'), '')
  assert.notEqual(init().status, 0)
  assert.equal(fs.statSync(file('setup_code')).size, 0)
}

function checkCompose() {
  const cli = [['docker', 'compose'], ['docker-compose']].find(([bin, ...args]) =>
    spawnSync(bin, [...args, 'version'], { cwd, env }).status === 0)
  if (!cli) {
    console.log('Compose CLI unavailable. Skipped rendered setup configuration checks.')
    return
  }
  fs.copyFileSync(path.join(__dirname, '../compose.yaml'), path.join(cwd, 'compose.yaml'))
  for (const settings of [{}, { RSSPARROW_BIND: '0.0.0.0' }, { RSSPARROW_FIRST_RUN: 'false' }]) {
    const result = spawnSync(cli[0], [...cli.slice(1), '-f', 'compose.yaml', 'config', '--format', 'json'],
      { cwd, env: { ...env, ...settings }, encoding: 'utf8' })
    assert.equal(result.status, 0, result.stderr)
    const { services, secrets } = JSON.parse(result.stdout)
    const { api } = services
    assert.equal(api.environment.RSSPARROW_FIRST_RUN, settings.RSSPARROW_FIRST_RUN || 'true')
    assert.equal(api.ports[0].host_ip, settings.RSSPARROW_BIND || '127.0.0.1')
    assert.equal(api.environment.RSSPARROW_SETUP_LOOPBACK, api.ports[0].host_ip)
    assert.equal(api.environment.RSSPARROW_SETUP_CODE_FILE, '/run/secrets/setup_code')
    assert.equal(fs.realpathSync(secrets.setup_code.file), fs.realpathSync(file('setup_code')))
    for (const [name, service] of Object.entries(services)) {
      const mounted = service.secrets?.some(s => s.source === 'setup_code') || false
      assert.equal(mounted, name === 'api', name)
    }
  }
}

try {
  checkSecrets()
  checkCompose()
} finally {
  fs.rmSync(cwd, { recursive: true, force: true })
}
