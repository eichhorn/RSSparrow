'use strict'
// Offline. Inputs are the REST response for a public release and its three assets.
// Run from a stable checkout after npm ci --prefix scripts/handbook --ignore-scripts.
const assert = require('node:assert/strict')
const {execFileSync} = require('node:child_process')
const {createHash} = require('node:crypto')
const fs = require('node:fs')
const {tmpdir} = require('node:os')
const {join, resolve} = require('node:path')
const plan = require('./channel.cjs')

const repo = 'https://github.com/eichhorn/RSSparrow'
const read = path => fs.readFileSync(path, 'utf8')
const sha256 = bytes => createHash('sha256').update(bytes).digest('hex')
const checksums = (dir, names) => names.map(name =>
  sha256(fs.readFileSync(join(dir, name))) + '  ' + name + '\n'
).join('')

function verify(input, version) {
  const {image: registry, channel} = plan(version, 'stable')
  const tag = 'v' + version
  const release = repo + '/releases/tag/' + tag
  const base = repo + '/releases/download/' + tag + '/'
  const data = JSON.parse(read(join(input, 'release-data.json')))
  assert.ok(data.tag_name === tag && data.html_url === release, 'Checkout does not match the release')
  assert.ok(data.draft === false && data.prerelease === false && data.immutable === true,
    'Expected a published immutable stable release')
  const {published_at} = data
  assert.ok(typeof published_at === 'string' && /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?Z$/.test(published_at)
    && Number.isFinite(Date.parse(published_at)), 'Invalid publication date')

  for (const name of ['compose.yaml', 'image.txt', 'SHA256SUMS']) {
    const matches = data.assets.filter(asset => asset.name === name)
    const asset = matches[0]
    assert.ok(matches.length === 1 && asset.state === 'uploaded' && asset.browser_download_url === base + name,
      'Missing, duplicate or invalid release asset ' + name)
    const bytes = fs.readFileSync(join(input, name))
    assert.ok(asset.size === bytes.length && asset.digest === 'sha256:' + sha256(bytes),
      'Release asset verification failed for ' + name)
  }
  assert.ok(read(join(input, 'SHA256SUMS')) === checksums(input, ['compose.yaml', 'image.txt']),
    'Release checksums do not match')

  const image = read(join(input, 'image.txt')).trimEnd()
  const pin = registry + ':' + version + '@sha256:'
  assert.ok(image.startsWith(pin) && /^[a-f0-9]{64}$/.test(image.slice(pin.length))
    && read(join(input, 'image.txt')) === image + '\n', 'Expected the release image and its digest')
  const yaml = read(join(input, 'compose.yaml'))
  const template = read('deploy/quickstart/compose.yaml')
  assert.ok(template.includes('  image: ' + registry + ':stable\n')
    && template.replace(registry + ':stable\n', image + '\n') === yaml,
    'Release Compose file does not match the pinned stable template')
  const compose = base + 'compose.yaml'
  const install = [
    'mkdir rssparrow && cd rssparrow',
    'curl -fSLO ' + compose,
    'docker compose run --rm init',
    'docker compose up -d --wait'
  ].join('\n')
  return {metadata: {version, tag, channel, published_at, release, compose, image, install}, yaml}
}

function highlight(version, docs = 'docs', changelog = 'CHANGELOG.md') {
  const path = join(docs, 'site-highlight.json')
  const feature = fs.existsSync(path) ? JSON.parse(read(path)) : null
  if (feature?.version === version) {
    for (const [field, size] of [['title', 128], ['description', 1024]]) {
      const value = feature[field]
      assert.ok(typeof value === 'string' && value.trim() === value && value.length > 0
        && value.length <= size && !/[\x00-\x1f\x7f]/.test(value), 'Invalid release highlight ' + field)
    }
    return {title: feature.title, description: feature.description}
  }
  // Old highlights never carry over. Use the first sentence of the matching release section.
  const heading = '## v' + version
  for (const file of [join(docs, 'roadmap.md'), changelog]) {
    const lines = read(file).split(/\r?\n/)
    const index = lines.findIndex(line => line === heading || line.startsWith(heading + ' · '))
    if (index < 0) continue
    const title = lines[index].slice(heading.length).replace(/^ · /, '').trim() || 'RSSparrow v' + version
    const body = lines.slice(index + 1).find(line => line.trim())
    if (!body || body.startsWith('#')) continue
    const text = body.replace(/^[-*] /, '').replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
      .replace(/[`*]/g, '').replace(/\s+/g, ' ').trim().split(/(?<=[.!?])\s/)[0]
    if (text) return {title: shorten(title, 64), description: shorten(text, 160)}
  }
  throw Error('Provide a matching release entry in the roadmap or changelog')
}

function shorten(value, limit) {
  const chars = Array.from(value)
  if (chars.length <= limit) return value
  return chars.slice(0, limit - 1).join('').replace(/\s+\S*$/, '') + '…'
}

function once(text, regex, value) {
  assert.equal(text.match(regex)?.length, 1, 'Expected exactly one handbook placeholder ' + regex)
  // Compose includes literal double dollar signs, which have special meaning in replacement strings.
  return text.replace(regex, () => value)
}

function renderSources(work, metadata, yaml) {
  const docs = join(work, 'docs')
  fs.mkdirSync(docs)
  fs.mkdirSync(join(work, 'internal/web/static'), {recursive: true})
  for (const source of ['VERSION', 'internal/web/static/singing-color.svg', 'docs/handbook.css', 'docs/handbook.js']) {
    fs.copyFileSync(source, join(work, source))
  }
  for (const name of fs.readdirSync('docs').filter(name => name.endsWith('.md'))) {
    let source = read(join('docs', name))
    if (name === 'install.md') {
      source = once(source, /^release=https:\/\/github\.com\/eichhorn\/RSSparrow\/releases\/download\/v[\d.]+$/gm,
        'release=' + metadata.compose.slice(0, -'/compose.yaml'.length))
    }
    if (name === 'compose.md') {
      source = once(source, /\[v[\d.]+ compose\.yaml\]\(https:\/\/github\.com\/eichhorn\/RSSparrow\/releases\/download\/v[\d.]+\/compose\.yaml\)/g,
        '[' + metadata.tag + ' compose.yaml](' + metadata.compose + ')')
      source = once(source, /^```yaml\n[\s\S]*?^```$/gm, '```yaml\n' + yaml + '```')
    }
    fs.writeFileSync(join(docs, name), source)
  }
}

function bundle(input, output) {
  const version = read('VERSION').trim()
  const {metadata, yaml} = verify(input, version)
  metadata.highlight = highlight(version)
  const work = fs.mkdtempSync(join(tmpdir(), 'rssparrow-handbook-'))
  try {
    renderSources(work, metadata, yaml)
    const pages = join(work, 'pages')
    for (const script of ['handbook.cjs', 'handbook/check.mjs']) {
      execFileSync(process.execPath, [join(__dirname, script), pages], {cwd: work, stdio: 'inherit'})
    }
    const archive = join(work, 'docs.tar.gz')
    execFileSync('python3', [join(__dirname, 'handbook/archive.py'), pages, archive])
    fs.writeFileSync(join(work, 'release.json'), JSON.stringify(metadata, null, 2) + '\n')
    const files = ['release.json', 'docs.tar.gz']
    fs.writeFileSync(join(work, 'SHA256SUMS'), checksums(work, files))
    fs.mkdirSync(output, {recursive: true})
    assert.equal(fs.readdirSync(output).length, 0, 'Use an empty output directory')
    for (const file of [...files, 'SHA256SUMS']) {
      fs.copyFileSync(join(work, file), join(output, file), fs.constants.COPYFILE_EXCL)
    }
    console.log('Verified stable website bundle for ' + metadata.tag)
  } finally {
    fs.rmSync(work, {recursive: true, force: true})
  }
}

module.exports = {verify, highlight, renderSources, bundle}
if (require.main === module) {
  if (process.argv.length !== 4) throw Error('Usage: node scripts/site-bundle.cjs <input-dir> <output-dir>')
  bundle(resolve(process.argv[2]), resolve(process.argv[3]))
}
