'use strict'
// Exercise rendering with synthetic public pages and a flat handbook bundle.
const assert = require('node:assert/strict')
const fs = require('node:fs')
const {tmpdir} = require('node:os')
const {join} = require('node:path')
const {test} = require('node:test')
const {stage, verify, prepare, writeRelease, writeWebsite, writeHandbook} = require('./render.cjs')

const releases = 'https://github.com/eichhorn/RSSparrow/releases'
const pages = ['index.html', 'about.html', 'impressum.html', 'privacy.html']
const guides = ['architecture', 'browser', 'compose', 'configuration', 'file-layout', 'first-run',
  'index', 'read-later', 'reader', 'releases', 'roadmap', 'traefik']

function metadata(version) {
  const tag = 'v' + version
  const compose = releases + '/download/' + tag + '/compose.yaml'
  return {
    version, tag, channel: 'stable', published_at: '2027-01-01T10:00:00Z',
    release: releases + '/tag/' + tag, compose,
    image: 'ghcr.io/eichhorn/rssparrow:' + version + '@sha256:' + 'a'.repeat(64),
    highlight: {title: 'First', description: 'Summary'},
    install: ['mkdir rssparrow && cd rssparrow', 'curl -fSLO ' + compose,
      'docker compose run --rm init', 'docker compose up -d --wait'].join('\n')
  }
}

function bundle(m) {
  const files = {'release.json': Buffer.from(JSON.stringify(m) + '\n')}
  for (const guide of guides) {
    let html = '<article><small>Web &amp; Feed Hub · ' + m.tag + '</small>\n'
    if (guide === 'compose') html += '<a href="' + m.compose + '">Download</a>\n  image: ' + m.image + '\n'
    if (guide === 'index') html += 'release=' + m.compose.replace('/compose.yaml', '') + '\n'
    files['docs/' + guide + '.html'] = Buffer.from(html)
  }
  for (const name of ['guide.css', 'guide.js', 'jetbrains-mono.woff2', 'jetbrains-mono-license.txt', 'logo.svg']) {
    files['docs/' + name] = Buffer.from('asset')
  }
  return files
}

function fixture(t) {
  const dir = fs.mkdtempSync(join(tmpdir(), 'site-render-'))
  t.after(() => fs.rmSync(dir, {recursive: true, force: true}))
  const base = join(dir, 'base')
  fs.mkdirSync(base)
  const old = metadata('0.3.2.9')
  const label = old.tag + ' · Stable'
  const badge = '<span class="version">' + label + '</span>'
  const main = [
    '<li class="now"><button class="road-card" aria-controls="milestone-detail" aria-current="step">',
    '<span class="road-num">01</span><small>' + label + '</small><strong>First</strong><span class="road-copy">Summary</span></button>',
    '<p id="step-0" hidden>Original detail</p></li>',
    '<li class="future"><button class="road-card" aria-controls="milestone-detail">',
    '<span class="road-num">02</span></button><p id="step-1" hidden>Planned</p></li>',
    '<button type="button" class="now" aria-label="First · ' + label + '" aria-controls="milestone-detail"></button>',
    '<button type="button" class="future" aria-controls="milestone-detail"></button>',
    '<strong>' + label + '</strong><a href="' + old.compose + '">Download</a>',
    '<pre id="commands"><code>' + old.install.replaceAll('&', '&amp;') + '</code></pre>'
  ].join('\n')
  for (const name of pages) {
    fs.writeFileSync(join(base, name), badge + (name === 'index.html' ? main : 'Text') + badge)
  }
  fs.writeFileSync(join(base, 'logo.svg'), '<svg/>')
  fs.writeFileSync(join(base, '.env'), 'private')
  fs.writeFileSync(join(base, 'backup.json'), 'private')
  return {base, out: join(dir, 'snapshot'), old, next: metadata('0.3.2.10')}
}

test('individual operations write exactly their own files into the inactive snapshot', t => {
  const {base, out, old, next} = fixture(t)
  const files = bundle(next)
  assert.deepEqual(verify(files), next)
  assert.equal(fs.existsSync(out), false)
  prepare(base, out, files)
  assert.deepEqual(fs.readdirSync(out), ['logo.svg'])
  writeRelease(out, files)
  assert.deepEqual(fs.readdirSync(out).sort(), ['logo.svg', 'release.json'])
  assert.deepEqual(fs.readFileSync(join(out, 'release.json')), files['release.json'])
  assert.throws(() => writeRelease(out, files), {code: 'EEXIST'})
  writeWebsite(base, out, files)
  assert.deepEqual(fs.readdirSync(out).sort(), [...pages, 'logo.svg', 'release.json'].sort())
  assert.ok(fs.readFileSync(join(out, 'index.html'), 'utf8').includes(next.compose))
  writeHandbook(out, files)
  for (const [name, data] of Object.entries(files)) {
    assert.deepEqual(fs.readFileSync(join(out, name)), data)
  }
  assert.ok(fs.readFileSync(join(base, 'index.html'), 'utf8').includes(old.compose))
  assert.equal(fs.existsSync(join(base, 'docs')), false)
})

test('prepare rejects a downgrade or changed pin before creating a snapshot', t => {
  const {base, out, old} = fixture(t)
  fs.writeFileSync(join(base, 'release.json'), JSON.stringify(old))
  for (const m of [metadata('0.3.2.8'), {...old, image: old.image.slice(0, -1) + 'b'}]) {
    const files = bundle(m)
    verify(files)
    assert.throws(() => prepare(base, out, files))
    assert.equal(fs.existsSync(out), false)
  }
})

test('phased writes refuse snapshot and handbook directory symlinks', t => {
  const {base, out, next} = fixture(t)
  const files = bundle(next)
  fs.symlinkSync(base, out)
  assert.throws(() => writeRelease(out, files))
  assert.throws(() => writeWebsite(base, out, files))
  assert.throws(() => writeHandbook(out, files))
  fs.unlinkSync(out)
  prepare(base, out, files)
  fs.symlinkSync(base, join(out, 'docs'))
  assert.throws(() => writeHandbook(out, files), {code: 'EEXIST'})
  assert.equal(fs.existsSync(join(base, 'release.json')), false)
  assert.equal(fs.existsSync(join(base, 'guide.css')), false)
})

test('stage removes an incomplete snapshot on late failure and preserves the original', t => {
  const {base, out, next} = fixture(t)
  fs.writeFileSync(join(base, 'privacy.html'), 'Missing version badges')
  assert.throws(() => stage(base, out, bundle(next)))
  assert.equal(fs.existsSync(out), false)
  assert.equal(fs.readFileSync(join(base, 'privacy.html'), 'utf8'), 'Missing version badges')
})

test('repeating a publication preserves bytes and copies only public assets', t => {
  const {base, out, old} = fixture(t)
  const files = bundle(old)
  stage(base, out, files)
  for (const name of [...pages, 'logo.svg']) {
    assert.deepEqual(fs.readFileSync(join(out, name)), fs.readFileSync(join(base, name)))
  }
  for (const [name, data] of Object.entries(files)) assert.deepEqual(fs.readFileSync(join(out, name)), data)
  for (const name of ['.env', 'backup.json']) assert.equal(fs.existsSync(join(out, name)), false)
  assert.throws(() => stage(base, out, files))
  stage(out, out + '-repeat', files)
  assert.deepEqual(fs.readFileSync(join(out, 'index.html')), fs.readFileSync(join(out + '-repeat', 'index.html')))
  for (const change of [{image: old.image.slice(0, -1) + 'b'}, {published_at: '2027-01-02T10:00:00Z'}]) {
    assert.throws(() => stage(out, out + '-changed', bundle({...old, ...change})))
    assert.equal(fs.existsSync(out + '-changed'), false)
  }
})

test('a numeric .9 to .10 update keeps history, numbers milestones and escapes editorial text', t => {
  const {base, out, old, next} = fixture(t)
  next.highlight = {title: 'New "topic" & links', description: '<em>text</em>'}
  stage(base, out, bundle(next))
  const page = fs.readFileSync(join(out, 'index.html'), 'utf8')
  for (const [text, count] of [['v0.3.2.10 · Stable', 5], ['New &quot;topic&quot; &amp; links', 2],
    ['&lt;em&gt;text&lt;/em&gt;', 2], [next.compose, 2], [old.compose, 0]]) {
    assert.equal(page.split(text).length - 1, count, text)
  }
  for (const text of ['v0.3.2.9</small>', 'Original detail', 'id="step-2" hidden>Planned', 'class="road-num">03']) {
    assert.ok(page.includes(text), text)
  }
  for (const name of pages.slice(1)) {
    assert.equal(fs.readFileSync(join(out, name), 'utf8').split(next.tag + ' · Stable').length - 1, 2)
  }
  assert.ok(fs.readFileSync(join(base, 'index.html'), 'utf8').includes(old.compose))
})

test('invalid releases, previews, downgrades and substituted installer data fail closed', t => {
  const {base, out, next} = fixture(t)
  for (const version of ['0.3.2.8', '0.3.2', '0.3.0.15', '1.0.0-beta.1', '1.0.0.0', '1.0.00.1']) {
    assert.throws(() => stage(base, out, bundle(metadata(version))), version)
    assert.equal(fs.existsSync(out), false)
  }
  for (const key of ['channel', 'image', 'compose', 'install', 'release', 'published_at']) {
    assert.throws(() => stage(base, out, bundle({...next, [key]: 'invalid'})), key)
    assert.equal(fs.existsSync(out), false)
  }
})

test('reject unexpected paths, missing guides and inconsistent handbook content', t => {
  const {base, out, next} = fixture(t)
  const files = bundle(next)
  function reject(changed) {
    assert.throws(() => stage(base, out, changed))
    assert.equal(fs.existsSync(out), false)
  }
  for (const name of ['../unexpected', 'docs/../index.html', 'docs/extra.html', 'docs/.env', 'logo.svg']) {
    reject({...files, [name]: Buffer.from('unexpected')})
  }
  const missing = {...files}
  delete missing['docs/reader.html']
  reject(missing)
  const stale = bundle(metadata('0.3.2.9'))
  for (const name of ['docs/reader.html', 'docs/compose.html', 'docs/index.html']) {
    reject({...files, [name]: stale[name]})
  }
  reject({...files, 'release.json': Buffer.from('{}')})
  for (const name of ['docs/compose.html', 'docs/index.html']) {
    reject({...files, [name]: Buffer.from(files[name].toString().replace('/download/v0.3.2.10', '/download/v0.3.2.1'))})
  }
})

test('a local image symlink cannot expose private files', t => {
  const {base, out, next} = fixture(t)
  fs.symlinkSync('.env', join(base, 'test.jpg'))
  assert.throws(() => stage(base, out, bundle(next)))
  assert.equal(fs.existsSync(out), false)
})
