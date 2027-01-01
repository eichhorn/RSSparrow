'use strict'
// Direct n8n publication. All network and file destinations are fixed locally.
const fs = require('node:fs')
const {join} = require('node:path')
const {createHash, randomUUID} = require('node:crypto')
const {verify} = require('./identity.cjs')
const {stage} = require('./render.cjs')
const root = '/data/rssparrow'
const endpoint = 'https://rssparrow.app/_hooks/site'
const hash = data => createHash('sha256').update(data).digest('hex')
const runName = /^site-run-(\d+)-(\d+)-([0-9a-f]{64})$/
const rejected = code => ({code, result: {status: 'rejected'}})

function canonical(body) {
  if (!body || typeof body !== 'object' || Array.isArray(body)) throw Error('Invalid payload')
  const names = Object.keys(body).sort()
  if (!names.includes('release.json') || names.length > 50 ||
      names.some(name => (name !== 'release.json' && !/^docs\/[a-z0-9.-]{1,96}$/.test(name)) ||
      typeof body[name] !== 'string')) throw Error('Invalid files')
  const buffer = Buffer.from(JSON.stringify(body, names))
  if (buffer.length > 1024 * 1024) throw Error('Payload too large')
  return buffer
}

function current(dir) {
  const name = fs.readlinkSync(join(dir, 'current'))
  validate(dir, name)
  return name
}

function validate(dir, name) {
  if ((name !== 'site-start' && !runName.test(name)) ||
      !fs.lstatSync(join(dir, name)).isDirectory()) throw Error('Invalid snapshot')
}

function change(dir, name) {
  validate(dir, name)
  const link = join(dir, '.next')
  fs.rmSync(link, {force: true})
  fs.symlinkSync(name, link)
  fs.renameSync(link, join(dir, 'current'))
}

// One local n8n writer. Include the Linux process start time to distinguish
// recycled PIDs after restart. A CLI import must not undo an in-flight switch.
function owner(pid) {
  try {
    const stat = fs.readFileSync('/proc/' + pid + '/stat', 'utf8')
    return stat.slice(stat.lastIndexOf(')') + 2).split(' ')[19]
  } catch {
    return pid === process.pid ? 'local' : ''
  }
}

function lock(dir) {
  const path = join(dir, '.writer')
  if (fs.existsSync(path)) {
    const [pid, start] = fs.readFileSync(path, 'utf8').split(':')
    if (!/^\d+$/.test(pid) || owner(Number(pid)) === start) return null
    fs.unlinkSync(path)
  }
  const temp = path + '-' + randomUUID()
  fs.writeFileSync(temp, process.pid + ':' + owner(process.pid), {mode: 0o600, flag: 'wx'})
  try {
    fs.linkSync(temp, path)
  } catch (e) {
    if (e.code === 'EEXIST') return null
    throw e
  } finally {
    fs.unlinkSync(temp)
  }
  return () => fs.unlinkSync(path)
}

function recover(dir = root) {
  const rollback = join(dir, '.rollback')
  if (!fs.existsSync(rollback)) return
  const release = lock(dir)
  if (!release) return
  try {
    change(dir, fs.readFileSync(rollback, 'utf8'))
    fs.unlinkSync(rollback)
  } finally { release() }
}

function remember(dir, claims) {
  const used = join(dir, '.used')
  fs.mkdirSync(used, {recursive: true, mode: 0o700})
  for (const name of fs.readdirSync(used)) {
    const path = join(used, name)
    if (/^[0-9a-f]{64}$/.test(name) && Date.now() - fs.lstatSync(path).mtimeMs > 900000) {
      fs.unlinkSync(path)
    }
  }
  fs.writeFileSync(join(used, hash(claims.jti)), '', {mode: 0o600, flag: 'wx'})
}

async function checkLive(directory) {
  const names = ['index.html', 'impressum.html', 'privacy.html', 'about.html', 'release.json',
    ...fs.readdirSync(join(directory, 'docs')).map(name => 'docs/' + name)]
  const signal = AbortSignal.timeout(24000)
  async function check(name) {
    const url = name.startsWith('docs/') ? 'https://docs.rssparrow.app/' + name.slice(5) :
      'https://rssparrow.app/' + name
    const response = await fetch(url.replace(/index\.html$/, ''), {
      signal, redirect: 'error', headers: {'cache-control': 'no-cache', 'accept-encoding': 'identity'}
    })
    const expected = fs.readFileSync(join(directory, name))
    if (response.status !== 200) throw Error('Public status mismatch')
    let offset = 0
    for await (const bytes of response.body) {
      if (!expected.subarray(offset, offset + bytes.length).equals(bytes)) throw Error('Public file mismatch')
      offset += bytes.length
    }
    if (offset !== expected.length) throw Error('Truncated public file')
  }
  for (let i = 0; i < names.length; i += 5) await Promise.all(names.slice(i, i + 5).map(check))
}

function prune(dir, active, previous) {
  const older = fs.readdirSync(dir, {withFileTypes: true})
    .filter(f => f.isDirectory() && runName.test(f.name) && ![active, previous].includes(f.name))
    .map(f => join(dir, f.name))
    .sort((a,b) => fs.statSync(b).mtimeMs - fs.statSync(a).mtimeMs)
  for (const p of older.slice(2)) fs.rmSync(p, {recursive: true})
}

async function transact(dir, claims, body, digest, render = stage, check = checkLive) {
  recover(dir)
  const release = lock(dir)
  if (!release) return rejected(503)
  try {
    try { remember(dir, claims) } catch (e) {
      if (e.code === 'EEXIST') return rejected(409)
      throw e
    }
    const before = current(dir)
    const previous = runName.exec(before)
    const {run_number: run, run_attempt: attempt} = claims
    const next = 'site-run-' + run + '-' + attempt + '-' + digest
    if (previous && (BigInt(run) < BigInt(previous[1]) ||
        (BigInt(run) === BigInt(previous[1]) && (BigInt(attempt) < BigInt(previous[2]) ||
         (BigInt(attempt) === BigInt(previous[2]) && next !== before))))) return rejected(409)
    const output = join(dir, next)
    const files = Object.fromEntries(Object.entries(body).map(([name, value]) => {
      const file = Buffer.from(value, 'base64')
      if (file.toString('base64') !== value) throw Error('Invalid file encoding')
      return [name, file]
    }))
    const version = JSON.parse(files['release.json']).version
    if (before === next) {
      await check(output)
    } else {
      if (fs.existsSync(output)) {
        validate(dir, next)
        fs.rmSync(output, {recursive: true})
      }
      render(join(dir, before), output, files)
      const journal = join(dir, '.rollback')
      fs.writeFileSync(join(dir, '.previous'), before, {mode: 0o600})
      fs.renameSync(join(dir, '.previous'), journal)
      try {
        change(dir, next)
        await check(output)
      } catch (e) {
        change(dir, before)
        fs.unlinkSync(journal)
        throw e
      }
      fs.unlinkSync(journal)
      try { prune(dir, next, before) } catch { console.warn('Site snapshot cleanup deferred') }
    }
    return {code: 200, result: {status: 'verified', version, digest}}
  } finally { release() }
}

async function publish(input, execution) {
  const authorization = input.headers?.authorization
  if (typeof authorization !== 'string' || !authorization.startsWith('Bearer ')) return rejected(401)
  let claims, bytes
  try {
    bytes = canonical(input.body)
    claims = await verify(authorization.slice(7), bytes, endpoint)
  } catch { return rejected(401) }
  try {
    const result = await transact(root, claims, input.body, hash(bytes))
    console.info('RSSparrow site', claims.run_id, 'n8n', execution, result.code)
    return result
  } catch (e) {
    console.error('RSSparrow site failed', claims.run_id, 'n8n', execution, e.name)
    return rejected(502)
  }
}

module.exports = {publish, recover, transact, canonical}
