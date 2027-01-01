'use strict'
const {test} = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const {tmpdir} = require('node:os')
const {join} = require('node:path')
const {createHash} = require('node:crypto')
const {setTimeout: delay} = require('node:timers/promises')
const {createPublisher, recover, canonical} = require('./publish.cjs')
const {RssparrowPublish} = require('./RssparrowPublish.node.js')

const metadata = '{"version":"0.3.2.2"}\n'
const index = '<h1>Handbook</h1>'
const body = {'release.json': Buffer.from(metadata).toString('base64'),
  'docs/index.html': Buffer.from(index).toString('base64')}
const digest = createHash('sha256').update(canonical(body)).digest('hex')
const steps = ['authenticate', 'validate', 'prepare', 'release', 'website', 'handbook',
  'activate', 'checkWebsite', 'checkHandbook', 'commit']
const website = {statusCode: 200, body: Buffer.from(metadata)}
const handbook = {statusCode: 200, body: Buffer.from(index)}

function setup(t, options = {}) {
  const dir = fs.mkdtempSync(join(tmpdir(), 'site-'))
  t.after(() => fs.rmSync(dir, {recursive: true, force: true}))
  fs.mkdirSync(join(dir,'site-start'))
  fs.symlinkSync('site-start',join(dir,'current'))
  const active = () => fs.readlinkSync(join(dir,'current'))
  const locked = () => fs.existsSync(join(dir,'.writer'))
  const actions = []
  // Exercise the runtime against a temporary site. Identity and render have
  // separate test suites. Their test doubles never enter the production node.
  const renderer = {
    verify(files) {
      actions.push('validate')
      return JSON.parse(files['release.json'])
    },
    prepare(base, output) {
      actions.push('prepare')
      fs.mkdirSync(output)
    },
    writeRelease(output, files) {
      actions.push('release')
      fs.writeFileSync(join(output,'release.json'), files['release.json'])
    },
    writeWebsite(base, output) {
      actions.push('website')
      fs.writeFileSync(join(output,'index.html'), 'Page')
    },
    writeHandbook(output, files) {
      actions.push('handbook')
      fs.mkdirSync(join(output,'docs'))
      fs.writeFileSync(join(output,'docs/index.html'), files['docs/index.html'])
    },
    ...options.renderer
  }
  const authorize = async (label, bytes) => {
    if (label === 'invalid') throw Error('private error')
    const {jti, run = '30', attempt = '1', id = '100'} = JSON.parse(label)
    return {jti, run_id: id, run_number: run, run_attempt: attempt}
  }
  const check = options.check || (async (path, group) => {
    assert.equal(join(dir,active()), path)
    actions.push('check:' + group)
    return group === 'website' ? 4 : 16
  })
  const execute = createPublisher({dir, authorize, renderer, check, timeout: options.timeout})
  const start = (id, claims = {}, payload = body) => execute(id, 'authenticate', {
    headers: {authorization: 'Bearer ' + JSON.stringify({jti: id, ...claims})}, body: payload
  })
  const step = (id, op, input) => execute(id, op, input ||
    (op === 'checkWebsite' ? website : op === 'checkHandbook' ? handbook : {}))
  async function through(id, last, claims) {
    let output = await start(id, claims)
    for (const op of steps.slice(1,steps.indexOf(last) + 1)) {
      assert.ok(output.ok, JSON.stringify(output))
      output = await step(id, op)
    }
    return output
  }
  return {dir, active, actions, locked, start, step, through}
}

test('the node describes all discrete operations and has a packaged icon', async () => {
  const node = new RssparrowPublish()
  const {properties, icon} = node.description
  assert.ok(fs.statSync(join(__dirname, icon.replace(/^file:/, ''))).isFile())
  assert.deepEqual(properties[0].options.map(x => x.value), [...steps, 'rollback'])
  const [[item]] = await node.execute.call({
    getNodeParameter: () => 'authenticate', getExecutionId: () => '100', getInputData: () => [{json:{}}]
  })
  assert.equal(item.json.code, 401)
})

test('verified receipt, immutable retries, replay protection, ordering and per-domain checks', async t => {
  const {actions, active, locked, through, start} = setup(t)
  const receipt = await through('one','commit')
  assert.deepEqual(receipt.result, {status:'verified', version:'0.3.2.2', digest})
  assert.equal(locked(), false)
  assert.deepEqual(actions, ['validate','prepare','release','website','handbook','check:website','check:handbook'])
  const original = active()
  assert.equal((await start('two',{jti:'one'})).code, 409)
  assert.equal((await through('three','commit')).reused, true)
  assert.deepEqual(actions.slice(7), ['validate','check:website','check:handbook'])
  assert.equal((await start('four',{run:'29'})).code, 409)
  assert.equal((await start('five',{}, {...body,'release.json':'e30='})).code, 409)
  assert.equal(active(), original)
  assert.equal(locked(), false)
})

test('signed bytes stay private and cannot be replaced by later node input or forged contexts', async t => {
  const {step, start, locked, active, actions} = setup(t)
  const payload = {...body}
  const out = await start('owner',{},payload)
  assert.equal(out.runId, '100')
  assert.ok(!JSON.stringify(out).includes('release.json'))
  assert.ok(!JSON.stringify(out).includes('jti'))
  payload['release.json'] = 'e30='
  assert.equal((await step('other','activate',out)).code, 400)
  assert.equal((await step('other','rollback',out)).code, 400)
  assert.equal((await start('parallel')).code, 503)
  assert.equal((await start('replay',{jti:'owner'})).code, 409)
  assert.equal(locked(), true)
  assert.equal((await step('owner','validate',{runId:'other', files:payload})).version, '0.3.2.2')
  assert.equal((await step('owner','activate')).ok, false)
  assert.equal(locked(), false)
  assert.equal(active(), 'site-start')
  assert.deepEqual(actions, ['validate'])
})

test('a failure before activation cleans partial files, latches across steps and deduplicates alerts', async t => {
  const {dir, active, locked, through, step, start} = setup(t, {renderer: {
    writeWebsite() { throw Error('never expose the input') }
  }})
  const fail = await through('one','website')
  assert.equal(fail.code, 502)
  assert.equal(fail.step, 'website')
  assert.ok(!JSON.stringify(fail).includes('never expose'))
  assert.equal(locked(), false)
  assert.equal(active(), 'site-start')
  assert.ok(!fs.readdirSync(dir).some(name => name.startsWith('site-run-')))
  assert.deepEqual(await step('one','handbook'), fail)
  assert.deepEqual(await step('one','activate'), fail)
  assert.equal((await step('one','rollback')).duplicate, false)
  await through('retry','website')
  assert.equal((await step('retry','rollback')).duplicate, true)
  await start('followup',{}, {failure:'deliver'})
  assert.equal((await step('followup','rollback')).duplicate, true)
  await through('new','website',{attempt:'2'})
  assert.equal((await step('new','rollback')).duplicate, false)
})

test('native HTTP checks reject missing, malformed, redirected and mismatched responses', async t => {
  const {active, locked, through, step} = setup(t)
  for (const [k, response] of [{}, {statusCode:200,body:{}}, {statusCode:301,body:Buffer.from(metadata)},
    {statusCode:200,body:Buffer.from(metadata.trim())}, {statusCode:200,body:Buffer.from('bad handbook')}].entries()) {
    const id = 'test-' + k
    const docs = k === 4
    await through(id,docs ? 'checkWebsite' : 'activate')
    const failure = await step(id,docs ? 'checkHandbook' : 'checkWebsite',response)
    assert.equal(failure.code, 502)
    assert.equal(locked(), true)
    assert.deepEqual(await step(id,'commit'), failure)
    assert.equal((await step(id,'rollback')).rollback, 'restored')
    assert.equal(active(), 'site-start')
    assert.equal(locked(), false)
  }
})

test('failed restoration signals a separate alert and leaves the startup journal intact', async t => {
  const {dir, active, through, step} = setup(t,{check: async () => { throw Error('HTTPS') }})
  await through('one','checkWebsite')
  assert.equal((await step('one','rollback')).duplicate, false)
  for (const id of ['two','three']) {
    await through(id,'checkWebsite')
    fs.renameSync(join(dir,'site-start'), join(dir,'away'))
    const out = await step(id,'rollback')
    assert.equal(out.rollback, 'failed')
    assert.equal(out.duplicate, id === 'three')
    assert.notEqual(active(), 'site-start')
    fs.renameSync(join(dir,'away'), join(dir,'site-start'))
    recover(dir)
    assert.equal(active(), 'site-start')
  }
})

test('interrupted executions release the writer and cannot commit after an asynchronous check returns', async t => {
  let complete
  const {active, locked, through, step} = setup(t, {
    timeout: 100, check: () => new Promise(resolve => { complete = resolve })
  })
  await through('test','activate')
  const pending = step('test','checkWebsite')
  await delay(150)
  assert.equal(locked(), false)
  assert.equal(active(), 'site-start')
  complete(4)
  assert.equal((await pending).code, 504)
  assert.equal((await step('test','commit')).code, 504)
  assert.equal((await step('test','rollback')).rollback, 'restored')
})

test('signed failure reports allow only three literals and cannot activate, write or replay a publication', async t => {
  const {dir, active, start, locked, actions, step} = setup(t)
  for (const failure of ['verify','build','deliver']) {
    const report = await start(failure,{}, {failure})
    assert.equal(report.step, 'github')
    assert.equal(report.code, 200)
    assert.equal(report.ok, false)
    assert.deepEqual(report.result,{status:'reported'})
    assert.equal((await step(failure,'rollback')).duplicate, failure !== 'verify')
    assert.equal((await start('replay-'+failure,{jti:failure},{failure})).code, 409)
  }
  assert.equal(locked(), false)
  assert.equal(active(), 'site-start')
  assert.deepEqual(actions, [])
  assert.deepEqual(fs.readdirSync(dir).sort(), ['.used','current','site-start'])
})

test('unsigned and invalid notices never reach the writer or an alert branch', async t => {
  const {dir, start, step} = setup(t)
  for (const bad of [{failure:'foo'}, {failure:'toString'}, {failure:['build']}, {failure:'build',url:'x'},
    {failure:'build', ...body}]) {
    assert.equal((await start('bad',{},bad)).code, 401)
  }
  for (const headers of [{},{authorization:'Bearer invalid'}]) {
    const response = await step('denied','authenticate',{headers,body:{failure:'verify'}})
    assert.equal(response.code, 401)
    assert.ok(!response.runId)
    assert.ok(!(await step('denied','rollback')).runId)
  }
  assert.deepEqual(fs.readdirSync(dir).sort(), ['current','site-start'])
})

test('signed payload has stable key ordering and only allowed file names', () => {
  const encoded = canonical({'release.json':'e30=', 'docs/a.html':'YQ=='})
  assert.equal(encoded.toString(), '{"docs/a.html":"YQ==","release.json":"e30="}')
  assert.throws(() => canonical({...body, 'docs/../other':'data'}))
})
