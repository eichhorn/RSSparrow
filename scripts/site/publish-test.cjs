'use strict'
const {test} = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const {tmpdir} = require('node:os')
const {join} = require('node:path')
const {transact, recover, canonical} = require('./publish.cjs')
const body = {'release.json': Buffer.from('{"version":"0.3.2.2"}').toString('base64')}
const claims = {run_number:'30', run_attempt:'1', jti:'one'}
const digest = 'a'.repeat(64)
const render = (before, output) => fs.mkdirSync(output)
const ok = async () => {}

function setup(t) {
  const dir = fs.mkdtempSync(join(tmpdir(), 'site-'))
  t.after(() => fs.rmSync(dir, {recursive: true, force: true}))
  fs.mkdirSync(join(dir,'site-start'))
  fs.symlinkSync('site-start',join(dir,'current'))
  return dir
}

test('replay protection, idempotent retry and run order', async t => {
  const dir = setup(t)
  const run = props => transact(dir, {...claims, ...props}, body, digest, render, ok)
  assert.equal((await run()).code, 200)
  assert.equal((await run()).code, 409)
  assert.equal((await run({jti:'two'})).code, 200)
  assert.equal((await run({jti:'three',run_number:'29'})).code, 409)
})

test('serialize writers, restore both sites on live check failure and recover interrupted switch', async t => {
  const dir = setup(t)
  const active = () => fs.readlinkSync(join(dir,'current'))
  let next
  const fail = async output => {
    next = active()
    assert.equal(join(dir,next), output)
    const result = await transact(dir, {...claims, jti:'second'}, body, digest, render, ok)
    assert.equal(result.code, 503)
    throw Error('HTTP mismatch')
  }
  await assert.rejects(transact(dir, claims, body, digest, render, fail), /HTTP mismatch/)
  assert.equal(active(), 'site-start')
  fs.unlinkSync(join(dir, 'current'))
  fs.symlinkSync(next, join(dir,'current'))
  fs.writeFileSync(join(dir, '.rollback'), 'site-start')
  recover(dir)
  assert.equal(active(), 'site-start')
})

test('signed payload has stable key ordering and only allowed file names', () => {
  const encoded = canonical({'release.json':'e30=', 'docs/a.html':'YQ=='})
  assert.equal(encoded.toString(), '{"docs/a.html":"YQ==","release.json":"e30="}')
  assert.throws(() => canonical({...body, 'docs/../other':'data'}))
})
