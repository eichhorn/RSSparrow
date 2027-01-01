'use strict'
// Only the public handbook and release metadata come from the signed bundle.
// Preserve the local artwork and legal text and change the marked release fields.
const fs = require('node:fs')
const {join} = require('node:path')
const assert = require('node:assert/strict')
const releases = 'https://github.com/eichhorn/RSSparrow/releases'
const pages = ['index.html', 'about.html', 'privacy.html', 'impressum.html']
const shared = ['jetbrains-mono.woff2', 'jetbrains-mono-license.txt', 'logo.svg']
const assets = new Set([...shared, 'site.js', 'style.css', 'bird.svg', 'aviary.js'])
const guides = ['architecture','browser','compose','configuration','file-layout','first-run',
  'index','read-later','reader','releases','roadmap','traefik'].map(x => 'docs/' + x + '.html')
const required = ['release.json', ...guides, 'docs/guide.css', 'docs/guide.js', ...shared.map(x => 'docs/' + x)]
const utf8 = data => new TextDecoder('utf-8', {fatal: true}).decode(data)
const count = (s, part) => s.split(part).length - 1
const plain = html => html.replace(/<[^>]+>/g, '').replaceAll('&lt;', '<').replaceAll('&gt;', '>').replaceAll('&amp;', '&')
const escape = text => text.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
  .replaceAll('"','&quot;').replaceAll("'",'&#x27;')

function read(path, max) {
  const fd = fs.openSync(path, fs.constants.O_RDONLY | fs.constants.O_NOFOLLOW | fs.constants.O_NONBLOCK)
  try {
    const st = fs.fstatSync(fd)
    assert(st.isFile() && st.nlink === 1 && st.size > 0 && st.size <= max, 'Invalid public file')
    return fs.readFileSync(fd)
  } finally { fs.closeSync(fd) }
}

function version(s) {
  assert(typeof s === 'string' && /^(?:0|[1-9]\d*)(?:\.(?:0|[1-9]\d*)){2}(?:\.[1-9]\d*)?$/.test(s)
    && !s.startsWith('0.3.0.'), 'Invalid stable version')
  return s.split('.').map(BigInt).concat(0n).slice(0, 4)
}

function metadata(bytes) {
  assert(bytes.length <= 16384)
  const m = JSON.parse(utf8(bytes))
  assert.deepEqual(Object.keys(m).sort(), ['channel','compose','highlight','image','install','published_at','release','tag','version'])
  version(m.version)
  assert(m.channel === 'stable' && m.tag === 'v' + m.version)
  assert(m.release === releases + '/tag/' + m.tag && m.compose === releases + '/download/' + m.tag + '/compose.yaml')
  assert(typeof m.published_at === 'string' && /Z$/.test(m.published_at) && Number.isFinite(Date.parse(m.published_at)))
  const prefix = 'ghcr.io/eichhorn/rssparrow:' + m.version + '@sha256:'
  assert(m.image.startsWith(prefix) && /^[a-f0-9]{64}$/.test(m.image.slice(prefix.length)))
  assert.equal(m.install, 'mkdir rssparrow && cd rssparrow\ncurl -fSLO ' + m.compose +
    '\ndocker compose run --rm init\ndocker compose up -d --wait')
  assert.deepEqual(Object.keys(m.highlight).sort(), ['description','title'])
  for (const [s, n] of [[m.highlight.title, 128], [m.highlight.description, 1024]]) {
    assert(typeof s === 'string' && s.trim() === s && s.length > 0 && s.length <= n && !/[\x00-\x1f\x7f]/.test(s))
  }
  return m
}

function verify(files) {
  assert.deepEqual(Object.keys(files).sort(), required.slice().sort(), 'Invalid file set')
  for (const file of Object.values(files)) assert(Buffer.isBuffer(file) && file.length && file.length <= 1048576)
  const m = metadata(files['release.json'])
  for (const name of guides) {
    assert.equal(count(utf8(files[name]), '<article><small>Web &amp; Feed Hub · ' + m.tag + '</small>'), 1)
  }
  const compose = utf8(files['docs/compose.html'])
  assert(compose.includes('href="' + m.compose + '"'))
  const pins = [...plain(compose).matchAll(/^ +image: (ghcr\.io\/eichhorn\/rssparrow:\S+)$/gm)]
  assert.deepEqual(pins.map(found => found[1]), [m.image])
  assert(plain(utf8(files['docs/index.html'])).includes('release=' + releases + '/download/' + m.tag + '\n'))
  return m
}

function roadmap(page, old, m) {
  const label = 'v' + old + ' · Stable'
  const updated = m.tag + ' · Stable'
  const cards = page.match(/<li class="now">.*?<\/li>/gs) || []
  const markers = page.match(/<button type="button" class="now" .*?<\/button>/g) || []
  assert(cards.length === 1 && markers.length === 1)
  const [card] = cards, [marker] = markers
  const fields = card.match(/<small>([^<]*)<\/small><strong>([^<]*)<\/strong><span class="road-copy">([^<]*)<\/span>/)
  assert(fields && fields[1] === label && marker.includes('aria-label="' + fields[2] + ' · ' + label + '"'))
  const title = escape(m.highlight.title), description = escape(m.highlight.description)
  if (old === m.version && fields[2] === title && fields[3] === description) return page
  let nextCard = card.replace(fields[0], () => '<small>' + updated + '</small><strong>' + title +
    '</strong><span class="road-copy">' + description + '</span>')
    .replace(/(<p id="step-\d+" hidden>)[^<]*<\/p>/, (_, tag) => tag + description + '</p>')
  let nextMarker = marker.replace(fields[2] + ' · ' + label, () => title + ' · ' + updated)
  if (old !== m.version) {
    const past = s => s.replace('class="now"', 'class="past"').replace(' aria-current="step"', '')
      .replace(label, 'v' + old) + '\n'
    nextCard = past(card) + nextCard
    nextMarker = past(marker) + nextMarker
  }
  page = page.replace(card, () => nextCard).replace(marker, () => nextMarker)
  const n = count(page, 'class="road-card"')
  assert.equal(n * 2, count(page, 'aria-controls="milestone-detail"'))
  let numbers = 0, ids = 0
  page = page.replace(/(class="road-num">)\d+/g, (_, tag) => tag + String(++numbers).padStart(2, '0'))
    .replace(/(id="step-)\d+/g, (_, tag) => tag + ids++)
  assert(numbers === n && ids === n)
  return page
}

const badge = /<span class="version">v([0-9.]+) · Stable<\/span>/g

function directory(path) {
  assert(fs.lstatSync(path).isDirectory(), 'Expected a snapshot directory')
}

function write(path, data) {
  fs.writeFileSync(path, data, {flag: 'wx'})
  fs.chmodSync(path, 0o644)
}

function checkBase(base, files) {
  directory(base)
  const m = metadata(files['release.json'])
  const index = utf8(read(join(base,'index.html'), 1048576))
  const old = [...index.matchAll(badge)][0]?.[1]
  const before = version(old), after = version(m.version)
  const i = before.findIndex((v,i) => v !== after[i])
  assert(i < 0 || before[i] < after[i], 'Refusing a downgrade')
  const last = join(base, 'release.json')
  if (fs.existsSync(last)) {
    const previous = metadata(read(last, 16384))
    assert(previous.version === old)
    if (old === m.version) assert(previous.image === m.image && previous.published_at === m.published_at)
  }
  return {index, old, m}
}

// Each operation receives the same verified file map held by the publication.
// Only prepare creates a snapshot. All subsequent writes are exclusive.
function prepare(base, output, files) {
  checkBase(base, files)
  fs.mkdirSync(output)
  try {
    fs.chmodSync(output, 0o755)
    for (const name of fs.readdirSync(base)) {
      if (assets.has(name) || /^[a-z0-9_-]+\.(png|jpe?g|webp|avif|ico)$/i.test(name)) {
        write(join(output, name), read(join(base, name), 16*1048576))
      }
    }
  } catch (e) {
    fs.rmSync(output, {recursive: true})
    throw e
  }
}

function writeRelease(output, files) {
  directory(output)
  write(join(output, 'release.json'), files['release.json'])
}

function writeWebsite(base, output, files) {
  directory(output)
  const {index, old, m} = checkBase(base, files)
  for (const name of pages) {
    let html = name === 'index.html' ? index : utf8(read(join(base,name), 1048576))
    assert.deepEqual([...html.matchAll(badge)].map(x => x[1]), [old,old])
    if (name === 'index.html') {
      html = roadmap(html, old, m)
      const download = releases + '/download/v' + old + '/compose.yaml'
      assert.equal(count(html, download), 2)
      html = html.replaceAll(download, m.compose)
      const commands = [...html.matchAll(/<pre id="commands"[^>]*><code>(.*?)<\/code><\/pre>/gs)]
      assert(commands.length === 1 && plain(commands[0][1]) === m.install && html.includes('href="' + m.compose + '"'))
    }
    html = html.replaceAll('v' + old + ' · Stable', m.tag + ' · Stable')
    assert.equal(count(html, ' · Stable'), name === 'index.html' ? 5 : 2)
    write(join(output, name), html)
  }
}

function writeHandbook(output, files) {
  directory(output)
  const docs = join(output, 'docs')
  fs.mkdirSync(docs)
  fs.chmodSync(docs, 0o755)
  for (const name of required) {
    if (name.startsWith('docs/')) write(join(output, name), files[name])
  }
}

function stage(base, output, files) {
  const m = verify(files)
  prepare(base, output, files)
  try {
    writeRelease(output, files)
    writeWebsite(base, output, files)
    writeHandbook(output, files)
  } catch (e) {
    fs.rmSync(output, {recursive: true})
    throw e
  }
  return m
}

module.exports = {stage, verify, prepare, writeRelease, writeWebsite, writeHandbook}
