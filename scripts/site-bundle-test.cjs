'use strict'
// Network-free checks run in the ordinary isolated CI checkout. When the handbook
// dependencies are installed, also exercise rendering, archiving and reproducibility.
const assert = require('node:assert/strict')
const {createHash} = require('node:crypto')
const fs = require('node:fs')
const {tmpdir} = require('node:os')
const {join} = require('node:path')
const {verify, highlight, renderSources, bundle} = require('./site-bundle.cjs')

const dir = fs.mkdtempSync(join(tmpdir(), 'site-bundle-test-'))
const write = (name, value) => fs.writeFileSync(join(dir, name), value)
const read = name => fs.readFileSync(join(dir, name), 'utf8')
const sum = bytes => createHash('sha256').update(bytes).digest('hex')
const version = '2.1.3.10'
const repo = 'https://github.com/eichhorn/RSSparrow/releases'
const image = 'ghcr.io/eichhorn/rssparrow:' + version + '@sha256:' + 'a'.repeat(64)
const yaml = fs.readFileSync('deploy/quickstart/compose.yaml', 'utf8')
  .replace('ghcr.io/eichhorn/rssparrow:stable', image)
function fixture(extra = {}, compose = yaml, imageLine = image, corrupt = false) {
  write('image.txt', imageLine + '\n')
  write('compose.yaml', compose)
  const names = ['compose.yaml', 'image.txt']
  write('SHA256SUMS', corrupt ? 'invalid\n' : names.map(name => sum(read(name)) + '  ' + name + '\n').join(''))
  const assets = [...names, 'SHA256SUMS'].map(name => ({
    name, state: 'uploaded', size: Buffer.byteLength(read(name)), digest: 'sha256:' + sum(read(name)),
    browser_download_url: repo + '/download/v' + version + '/' + name
  }))
  write('release-data.json', JSON.stringify({
    tag_name: 'v' + version, html_url: repo + '/tag/v' + version, draft: false, prerelease: false,
    immutable: true, published_at: '2027-01-01T10:00:00Z', assets, ...extra
  }))
}

try {
  fixture()
  const {metadata} = verify(dir, version)
  assert.equal(metadata.image, image)
  assert.equal(metadata.channel, 'stable')
  assert.equal(metadata.install, 'mkdir rssparrow && cd rssparrow\ncurl -fSLO ' + repo +
    '/download/v2.1.3.10/compose.yaml\ndocker compose run --rm init\ndocker compose up -d --wait')
  for (const bad of ['2.1.3', '2.1.3-beta.1', '2.1.3-dev.1', '2.1.3-demo.1', '0.3.0.5']) {
    assert.throws(() => verify(dir, bad))
  }
  for (const bad of [{draft: true}, {prerelease: true}, {immutable: false}, {assets: []},
    {html_url: 'https://example.invalid/'}, {published_at: null}]) {
    fixture(bad)
    assert.throws(() => verify(dir, version))
  }
  fixture()
  write('image.txt', 'changed\n')
  assert.throws(() => verify(dir, version), /asset verification/)
  fixture({}, yaml, image, true)
  assert.throws(() => verify(dir, version), /checksums/)
  fixture({}, yaml + '# drift\n')
  assert.throws(() => verify(dir, version), /stable template/)
  fixture({}, yaml, 'ghcr.io/eichhorn/rssparrow:latest')
  assert.throws(() => verify(dir, version), /digest/)

  write('roadmap.md', '## v2.1.3.100 · Too new\n\nNext.\n\n## v2.1.3.10 · More feeds\n\nSee [news](reader.md). More info.')
  write('site-highlight.json', JSON.stringify({version: '2.1.3', title: 'Old', description: 'Old.'}))
  assert.deepEqual(highlight(version, dir), {title: 'More feeds', description: 'See news.'})
  write('site-highlight.json', JSON.stringify({version, title: 'Edited', description: 'Edited.'}))
  assert.equal(highlight(version, dir).title, 'Edited')
  write('site-highlight.json', JSON.stringify({version, title: 'Bad\ninput', description: 'Edited.'}))
  assert.throws(() => highlight(version, dir), /highlight/)
  write('changes.md', '## v2.1.4\n\n- Fixed.')
  assert.deepEqual(highlight('2.1.4', dir, join(dir, 'changes.md')), {title: 'RSSparrow v2.1.4', description: 'Fixed.'})

  renderSources(dir, metadata, yaml)
  assert.ok(read('docs/install.md').includes('release=' + repo + '/download/v' + version + '\n'))
  assert.ok(read('docs/compose.md').includes('[' + metadata.tag + ' compose.yaml](' + metadata.compose + ')'))
  assert.equal(read('docs/compose.md').split('```yaml\n')[1].split('```')[0], yaml)
  if (fs.existsSync('scripts/handbook/node_modules/marked')) {
    fixture()
    write('docs/site-highlight.json', JSON.stringify({version, title: 'Edited', description: 'Edited.'}))
    write('VERSION', version + '\n')
    fs.mkdirSync(join(dir, 'deploy/quickstart'), {recursive: true})
    fs.copyFileSync('deploy/quickstart/compose.yaml', join(dir, 'deploy/quickstart/compose.yaml'))
    const cwd = process.cwd()
    try {
      process.chdir(dir)
      for (const out of ['one', 'two']) bundle(dir, join(dir, out))
    } finally {
      process.chdir(cwd)
    }
    assert.equal(read('one/release.json'), read('two/release.json'))
    assert.equal(JSON.parse(read('one/release.json')).highlight.title, 'Edited')
    const names = fs.readdirSync(join(dir, 'one/docs'))
    for (const name of names) {
      assert.deepEqual(fs.readFileSync(join(dir, 'one/docs', name)), fs.readFileSync(join(dir, 'two/docs', name)))
    }
    assert.ok(names.includes('index.html') && names.includes('compose.html') && names.includes('browser.html'))
    assert.ok(names.every(name => /^[a-z0-9-]+\.(html|css|js|woff2|txt|svg)$/.test(name)))
    const html = read('one/docs/compose.html')
    assert.ok(html.includes(image) && html.includes(metadata.compose))
    // Give isolated n8n checks a complete offline fixture before the new tag exists.
    if (process.argv[2]) fs.cpSync(join(dir, 'one'), process.argv[2], {recursive: true, errorOnExist: true, force: false})
  }
  console.log('Stable website bundle checks passed.')
} finally {
  fs.rmSync(dir, {recursive: true, force: true})
}
