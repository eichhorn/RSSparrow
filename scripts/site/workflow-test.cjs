'use strict'
const {test} = require('node:test')
const assert = require('node:assert/strict')
const workflow = require('./workflow.json')
const {RssparrowPublish} = require('./RssparrowPublish.node.js')
const base = 'n8n-nodes-base.'
const graph = workflow.nodes.filter(n => n.type !== base + 'stickyNote')
const byName = new Map(graph.map(n => [n.name, n]))

test('each step is named, annotated, reachable and backed by an installed operation', () => {
  assert.ok(workflow.description)
  assert.equal(byName.size, graph.length)
  assert.equal(new Set(workflow.nodes.map(n => n.id)).size, workflow.nodes.length)
  const visited = new Set()
  function visit(name, path) {
    assert(!path.includes(name))
    const node = byName.get(name)
    assert.ok(node?.notes)
    visited.add(name)
    const outputs = workflow.connections[name]?.main || []
    if (node.type === base + 'if') assert.deepEqual(outputs.map(x => x.length), [1,1])
    for (const edge of outputs.flat()) visit(edge.node, [...path, name])
  }
  visit(graph.find(n => n.type === base + 'webhook').name, [])
  assert.equal(visited.size, graph.length)
  const ops = new RssparrowPublish().description.properties.find(p => p.name === 'operation').options
  assert.deepEqual(graph.filter(n => n.type === 'CUSTOM.rssparrowPublish').map(n => n.parameters.operation),
    ops.map(o => o.value))
})

test('the public template keeps credentials and webhooks out of execution history and push messages', () => {
  const push = graph.find(n => n.type === base + 'pushover')
  assert.equal(push.parameters.userKey, '')
  assert.ok(graph.every(n => !n.credentials))
  assert.equal(workflow.settings.saveDataErrorExecution, 'none')
  assert.equal(workflow.settings.saveDataSuccessExecution, 'none')
  assert.equal(workflow.settings.saveExecutionProgress, false)
  assert.equal(workflow.settings.saveManualExecutions, false)
  const edit = graph.find(n => n.type === base + 'set').parameters
  assert.equal(edit.includeOtherFields, false)
  assert.deepEqual(edit.assignments.assignments.map(x => x.name), ['title','message','url'])
  assert.doesNotMatch(JSON.stringify(edit), /authorization|headers|\$node|\$\(|\$json.body/i)
})
