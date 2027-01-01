'use strict'
// Direct n8n publication. All network and file destinations are fixed locally.
const fs = require('node:fs')
const {join} = require('node:path')
const {createHash, randomUUID} = require('node:crypto')
const {verify} = require('./identity.cjs')
const {performance} = require('node:perf_hooks')
const {setTimeout, clearTimeout} = require('node:timers')
const render = require('./render.cjs')
const root = '/data/rssparrow'
const endpoint = 'https://rssparrow.app/_hooks/site'
const hash = data => createHash('sha256').update(data).digest('hex')
const runName = /^site-run-(\d+)-(\d+)-([0-9a-f]{64})$/
const sequence = ['authenticate', 'validate', 'prepare', 'release', 'website', 'handbook',
  'activate', 'checkWebsite', 'checkHandbook', 'commit']
const notices = {
  verify: 'GitHub Actions could not verify the website workflow',
  build: 'GitHub Actions could not prepare the stable website and handbook',
  deliver: 'GitHub Actions did not receive confirmation of publication'
}
const reasons = {
  authenticate: 'Could not reserve the publication directory',
  validate: 'The release or handbook failed validation',
  prepare: 'Could not prepare a compatible snapshot',
  release: 'Could not write release metadata',
  website: 'Could not render the website',
  handbook: 'Could not write the handbook',
  activate: 'Could not activate both sites',
  checkWebsite: 'Website verification failed',
  checkHandbook: 'Handbook verification failed',
  commit: 'Could not confirm the publication',
  rollback: 'The publication was cancelled'
}

function failure(step, code, reason = reasons[step]) {
  return {ok: false, code, result: {status: 'rejected'}, step, reason}
}

function canonical(body) {
  if (!body || typeof body !== 'object' || Array.isArray(body)) throw Error('Invalid payload')
  const names = Object.keys(body).sort()
  if (names.length === 1 && names[0] === 'failure' && typeof body.failure === 'string' &&
      Object.hasOwn(notices, body.failure)) return Buffer.from(JSON.stringify({failure: body.failure}))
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
  try { restore(dir) } finally { release() }
}

function restore(dir) {
  const journal = join(dir, '.rollback')
  change(dir, fs.readFileSync(journal, 'utf8'))
  fs.unlinkSync(journal)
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

// The two visible HTTP Request nodes fetch the release and handbook entry page.
// Their results must match the corresponding local files byte for byte.
function checkEntry(directory, group, input) {
  const body = input.body ?? input.data
  const file = group === 'website' ? 'release.json' : 'docs/index.html'
  if (input.statusCode !== 200 || typeof body !== 'string' ||
      !fs.readFileSync(join(directory, file)).equals(Buffer.from(body))) {
    throw Error('Public entry mismatch')
  }
}

async function checkLive(directory, group) {
  const names = group === 'website'
    ? ['index.html', 'impressum.html', 'privacy.html', 'about.html']
    : fs.readdirSync(join(directory, 'docs')).filter(name => name !== 'index.html').map(name => 'docs/' + name)
  const signal = AbortSignal.timeout(16000)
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
  return names.length
}

function prune(dir, active, previous) {
  const older = fs.readdirSync(dir, {withFileTypes: true})
    .filter(f => f.isDirectory() && runName.test(f.name) && ![active, previous].includes(f.name))
    .map(f => join(dir, f.name))
    .sort((a,b) => fs.statSync(b).mtimeMs - fs.statSync(a).mtimeMs)
  for (const p of older.slice(2)) fs.rmSync(p, {recursive: true})
}

function decode(bytes) {
  return Object.fromEntries(Object.entries(JSON.parse(bytes.toString())).map(([name, value]) => {
    const file = Buffer.from(value, 'base64')
    if (file.toString('base64') !== value) throw Error('Invalid file encoding')
    return [name, file]
  }))
}

// Only the first operation reads the webhook. Later operations receive a status
// item for routing, never a capability, path, credential or mutable snapshot.
function createPublisher({dir = root, authorize = verify, renderer = render, check, timeout = 50000} = {}) {
  const sessions = new Map()
  const failures = new Map()
  const alerts = new Set()
  const journal = join(dir, '.rollback')

  // Deduplicate only once execution reaches the alert branch. A failed
  // restoration warrants its own alert even after a regular delivery failure.
  function rollbackReceipt(result) {
    const key = [result.runId, result.attempt, result.rollback === 'failed'].join('/')
    const duplicate = alerts.has(key)
    if (!duplicate) {
      alerts.add(key)
      setTimeout(() => alerts.delete(key), 600000).unref()
    }
    return {...result, duplicate}
  }

  function record(id, result) {
    // A failure remains visible to a downstream branch after the lock is free.
    result.rollback ||= 'unchanged'
    failures.set(id, {...result})
    setTimeout(() => failures.delete(id), 75000).unref()
    console.error('RSSparrow site failed', result.runId, 'n8n', id, result.step, result.code)
    return result
  }

  function close(s) {
    clearTimeout(s.timer)
    sessions.delete(s.id)
    try { s.unlock() } catch { console.error('RSSparrow site writer lock needs attention') }
  }

  function abort(s) {
    const result = s.error || {...s.info, ...failure('rollback', 502)}
    result.rollback = 'unchanged'
    try {
      if (s.journaled) {
        restore(dir)
        result.rollback = 'restored'
      }
      if (s.staged && current(dir) === s.before) fs.rmSync(s.output, {recursive: true, force: true})
    } catch {
      // If restoration failed, leave the on-disk journal for startup recovery.
      result.rollback = 'failed'
    } finally { close(s) }
    return record(s.id, result)
  }

  function expired(s) {
    if (sessions.get(s.id) !== s) return true
    if (performance.now() < s.deadline) return false
    s.error ||= {...s.info, ...failure(sequence[s.index], 504, 'Publication deadline exceeded')}
    abort(s)
    return true
  }

  function authenticate(id, claims, bytes) {
    const runInfo = {runId: String(claims.run_id), attempt: String(claims.run_attempt)}
    let unlock
    try {
      try { remember(dir, claims) } catch (e) {
        if (e.code === 'EEXIST') return failure('authenticate', 409, 'Duplicate delivery')
        throw e
      }
      const notice = JSON.parse(bytes.toString()).failure
      if (notice) {
        return record(id, {...runInfo, ok: false, code: 200, step: 'github', reason: notices[notice],
          result: {status: 'reported'}, rollback: 'unchanged'})
      }
      unlock = lock(dir)
      if (!unlock) return record(id, {...failure('authenticate', 503, 'Another publication is running'), ...runInfo})
      if (fs.existsSync(journal)) restore(dir)
      const before = current(dir)
      const previous = runName.exec(before)
      const {run_number: run, run_attempt: attempt} = claims
      const digest = hash(bytes)
      const next = 'site-run-' + run + '-' + attempt + '-' + digest
      if (previous && (BigInt(run) < BigInt(previous[1]) ||
          (BigInt(run) === BigInt(previous[1]) && (BigInt(attempt) < BigInt(previous[2]) ||
          (BigInt(attempt) === BigInt(previous[2]) && next !== before))))) {
        return failure('authenticate', 409, 'Stale or conflicting delivery')
      }
      const info = {...runInfo, reused: before === next}
      const s = {id, info, before, next, digest, bytes, unlock, base: join(dir, before),
        output: join(dir, next), index: 1, deadline: performance.now() + timeout}
      // A stopped n8n execution may never reach its explicit rollback node.
      s.timer = setTimeout(() => {
        if (sessions.get(id) !== s) return
        s.error ||= {...info, ...failure(sequence[s.index], 504, 'Publication deadline exceeded')}
        abort(s)
      }, timeout).unref()
      sessions.set(id, s)
      unlock = null
      return {...info, ok: true, step: 'authenticate', code: 200, result: {status: 'pending'}}
    } catch {
      return record(id, {...failure('authenticate', 502), ...runInfo, rollback: fs.existsSync(journal) ? 'failed' : 'unchanged'})
    } finally {
      if (unlock) unlock()
    }
  }

  async function execute(id, step, input) {
    const invalid = failure('workflow', 400, 'Invalid publication sequence')
    if (typeof id !== 'string' || !id || (!sequence.includes(step) && step !== 'rollback')) return invalid
    if (failures.has(id)) return step === 'rollback' ? rollbackReceipt(failures.get(id)) : {...failures.get(id)}
    const s = sessions.get(id)
    if (!s && step === 'authenticate') {
      const authorization = input?.headers?.authorization
      const denied = failure('authenticate', 401, 'Invalid GitHub identity')
      if (typeof authorization !== 'string' || !authorization.startsWith('Bearer ')) return denied
      let bytes, claims
      try {
        bytes = canonical(input.body)
        claims = await authorize(authorization.slice(7), bytes, endpoint)
      } catch { return denied }
      if (sessions.has(id) || failures.has(id)) return invalid
      return authenticate(id, claims, bytes)
    }
    if (!s) return invalid
    if (step === 'rollback') return rollbackReceipt(abort(s))
    if (expired(s)) return failures.get(id) || invalid
    if (s.error) return {...s.error}
    if (step !== sequence[s.index] || s.busy || !input) {
      s.error = {...s.info, ...invalid}
      return abort(s)
    }

    s.busy = true
    const {info, output, base, files} = s
    let checked
    try {
      switch (step) {
        case 'validate':
          s.files = decode(s.bytes)
          delete s.bytes
          info.version = renderer.verify(s.files).version
          info.fileCount = Object.keys(s.files).length
          break
        case 'prepare':
          if (!info.reused) {
            if (fs.existsSync(output)) {
              validate(dir, s.next)
              fs.rmSync(output, {recursive: true})
            }
            s.staged = true
            renderer.prepare(base, output, files)
          }
          break
        case 'release':
          if (!info.reused) renderer.writeRelease(output, files)
          break
        case 'website':
          if (!info.reused) renderer.writeWebsite(base, output, files)
          break
        case 'handbook':
          if (!info.reused) renderer.writeHandbook(output, files)
          break
        case 'activate':
          if (current(dir) !== s.before) throw Error('Site changed')
          for (const [name, bytes] of Object.entries(files)) {
            if (!fs.readFileSync(join(output, name)).equals(bytes)) throw Error('File mismatch')
          }
          if (!info.reused) {
            fs.writeFileSync(join(dir, '.previous'), s.before, {mode: 0o600})
            fs.renameSync(join(dir, '.previous'), journal)
            s.journaled = true
            change(dir, s.next)
          }
          break
        case 'checkWebsite':
        case 'checkHandbook': {
          const group = step === 'checkWebsite' ? 'website' : 'handbook'
          checkEntry(output, group, input)
          checked = 1 + await (check || checkLive)(output, group)
          break
        }
        case 'commit':
          if (current(dir) !== s.next) throw Error('Site changed')
          if (s.journaled) fs.unlinkSync(journal)
          if (!info.reused) {
            try { prune(dir, s.next, s.before) } catch { console.warn('Site snapshot cleanup deferred') }
          }
          close(s)
          console.info('RSSparrow site', info.runId, 'n8n', id, 200)
          return {...info, ok: true, step, code: 200,
            result: {status: 'verified', version: info.version, digest: s.digest}}
      }
      // A timer or explicit rollback can finish while an HTTPS request is in flight.
      if (expired(s)) return failures.get(id) || invalid
      s.index++
      s.busy = false
      return {...info, ok: true, step, code: 200, result: {status: 'pending'},
        ...(Number.isInteger(checked) ? {checked} : {})}
    } catch {
      if (expired(s)) return failures.get(id) || invalid
      s.error = {...info, ...failure(step, 502)}
      if (!s.journaled) return abort(s)
      // Let the visible rollback branch restore the site, with a short fallback.
      clearTimeout(s.timer)
      s.timer = setTimeout(() => { if (sessions.get(id) === s) abort(s) }, 3000).unref()
      return {...s.error}
    }
  }
  return execute
}

module.exports = {execute: createPublisher(), createPublisher, recover, canonical}
