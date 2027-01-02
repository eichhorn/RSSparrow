'use strict'
const {test} = require('node:test')
const assert = require('node:assert/strict')
const flow = require('./workflow.json')
const [hook, get, code, disk, push, success] = flow.nodes

test('a success marker with a single error destination and no stored credentials', () => {
  assert.deepEqual(flow.nodes.map(n => n.type), ['webhook','httpRequest','code','readWriteFile','pushover','noOp']
    .map(type => 'n8n-nodes-base.' + type))
  assert.equal(flow.active, false)
  assert.ok(flow.nodes.every(n => n.notes && !n.credentials))
  assert.equal(push.parameters.userKey, '')
  assert.ok(push.executeOnce)
  assert.deepEqual(success.parameters, {})
  assert.equal(flow.connections[success.name], undefined)
  assert.equal(flow.settings.saveDataErrorExecution, 'none')
  assert.equal(flow.settings.saveDataSuccessExecution, 'none')
  assert.equal(flow.settings.saveManualExecutions, false)
  for (const [i,node] of [hook,get,code,disk].entries()) {
    const [main,error] = flow.connections[node.name].main
    assert.deepEqual(main.map(e => e.node), [i === 3 ? success.name : flow.nodes[i+1].name])
    if (i) {
      assert.equal(node.onError, 'continueErrorOutput')
      assert.deepEqual(error.map(e => e.node), [push.name])
    }
  }
})

test('JWT controls the revision, filenames come from a fixed list', () => {
  assert.equal(hook.parameters.httpMethod, 'POST')
  assert.equal(hook.parameters.authentication, 'jwtAuth')
  assert.equal(hook.parameters.responseMode, 'lastNode')
  assert.equal(get.parameters.options.redirect.redirect.followRedirects, false)
  assert.match(get.parameters.url, /githubusercontent\.com\/eichhorn\/RSSparrow\/.*jwtPayload\.commit.*\/version\.json$/)
  assert.doesNotMatch(JSON.stringify(flow.nodes), /\$json\.body/)
  assert.equal(disk.parameters.fileName, '=/data/rssparrow/{{ $json.path }}')
  assert.equal(disk.parameters.operation, 'write')
})

test('invalid publications cannot reach the file node', async () => {
  const run = new (async()=>{}).constructor('$', '$input', code.parameters.jsCode)
  const version = '0.3.2.2'
  const trigger = {commit: 'a'.repeat(40), version}
  const item = json => ({first: () => ({json})})
  const base = 'https://github.com/eichhorn/RSSparrow/releases'
  const compose = base + '/download/v' + version + '/compose.yaml'
  const release = {version, tag: 'v'+version, channel:'stable', compose, release:base+'/tag/v'+version,
    image:'ghcr.io/eichhorn/rssparrow:'+version+'@sha256:'+'1'.repeat(64), highlight:{title:'Title', description:'Text'},
    install:['mkdir rssparrow && cd rssparrow','curl -fSLO '+compose,'docker compose run --rm init','docker compose up -d --wait'].join('\n'),
    handbook:{'../private':'YmFk'}}
  for (const change of [{channel:'beta'},{version:'0.3.2.1'},{install:release.install+'\nmore'}]) {
    await assert.rejects(run(()=>item({jwtPayload:trigger}),item({...release,...change})), /Invalid stable/)
  }
  await assert.rejects(run(()=>item({jwtPayload:trigger}),item(release)), /Unexpected handbook/)
  await assert.rejects(run(()=>item({jwtPayload:{failure:'build'}}),item(release)), /GitHub site job failed/)
})
