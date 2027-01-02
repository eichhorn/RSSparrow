'use strict'
const test = require('node:test')
const assert = require('node:assert/strict')
const { readFileSync } = require('node:fs')
const { join } = require('node:path')
const vm = require('node:vm')
const script = new vm.Script(readFileSync(join(__dirname, 'version.js'), 'utf8'))
const compose = 'https://github.com/eichhorn/RSSparrow/releases/download/v1.2.3.15/compose.yaml'
const release = {
  channel: 'stable', tag: 'v1.2.3.15', version: '1.2.3.15', compose,
  install: 'mkdir rssparrow && cd rssparrow\ncurl -fSLO ' + compose + '\ndocker compose run --rm init\ndocker compose up -d --wait',
  highlight: { title: 'Release <b>title</b>', description: 'Read & save' }
}

async function display(data, home = true) {
  const badges = [{}, {}], calls = []
  const nodes = {
    '#install': home, '#install p strong': {}, '#install a[href$="/compose.yaml"]': {},
    '#commands code': { querySelectorAll: () => [] },
    '.road-card[aria-current="step"]': {
      querySelector: key => nodes[key], getAttribute: () => 'true', nextElementSibling: {}
    },
    small: {}, strong: {}, '.road-copy': {},
    '.road-track button.now': { setAttribute(key, text) { this[key] = text } },
    '#milestone-detail small': {}, '#milestone-detail h3': {}, '#milestone-detail p': {}
  }
  const document = { querySelector: key => nodes[key], querySelectorAll: () => badges }
  const fetch = async path => {
    calls.push(path)
    return { ok: !!data, json: async () => data }
  }
  await script.runInNewContext({ document, fetch, console: { warn: assert.fail } })
  assert.deepEqual(calls, ['/version.json'])
  return { badges, nodes }
}

test('download, full copy text, stable badges and selected milestone follow the same release', async () => {
  const { badges, nodes } = await display(release)
  const label = release.tag + ' · Stable'
  assert.deepEqual(badges.map(b => b.textContent), [label, label])
  assert.equal(nodes['#install p strong'].textContent, label)
  assert.equal(nodes['#install a[href$="/compose.yaml"]'].href, compose)
  assert.equal(nodes['#commands code'].textContent, release.install)
  assert.equal(nodes['#milestone-detail h3'].textContent, release.highlight.title)
  assert.equal(nodes['#milestone-detail p'].textContent, release.highlight.description)
  assert.equal(nodes['.road-track button.now']['aria-label'], release.highlight.title + ' · ' + label)
  assert.deepEqual((await display(release, false)).badges, badges)
})

test('static fallback survives missing, incomplete, untrusted or pre-release metadata', async () => {
  for (const data of [null, {}, { ...release, channel: 'beta' }, { ...release, tag: 'v0.0.1' },
    { ...release, compose: 'https://example.invalid/compose.yaml' }, { ...release, install: 'incomplete' }]) {
    const { badges, nodes } = await display(data)
    assert.deepEqual(badges, [{}, {}])
    assert.equal(nodes['#commands code'].textContent, undefined)
  }
})
