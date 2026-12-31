// Run without a browser or database. The routed browser test covers the switch.
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')

const script = fs.readFileSync(path.join(__dirname, '../internal/web/static/insights.js'), 'utf8')
function render(data, mode, locale = 'en-US') {
  const ui = {
    english: {},
    tr816: (de, en) => locale === 'de-DE' ? de : en,
    esc: text => text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
  }
  vm.runInNewContext(script, ui)
  return ui.sourceBreakdown11(data, mode, locale)
}
const sample = {
  sources: [{ label: 'Science', n: 1, seconds: 180 }, { label: 'News', n: 4, seconds: 60 }],
  publishedSources: [{ label: 'News', n: 8 }, { label: 'Science', n: 2 }]
}
const reads = render(sample, 'reads')
assert.match(reads, /Share of active reading time/)
assert.match(reads, /Science.*75\.0%.*value="180" max="240".*1 story · 3 min/)
assert.match(reads, /News.*25\.0%.*4 stories · 1 min/)
const posts = render(sample, 'posts')
assert.match(posts, /Share of published stories/)
assert.match(posts, /News.*80\.0%.*value="8" max="10".*8 stories/)
assert.doesNotMatch(posts, / min|reading time/)
assert.match(render(sample, 'reads', 'de-DE'), /75,0\s*%.*1 Artikel · 3 min/)
assert.match(render({}, 'reads'), /No active reading time/)
assert.match(render({ publishedSources: [] }, 'posts'), /No stories/)
const rows = Array.from({ length: 10 }, (_, n) => ({ label: '<tag>' + n, n: 1, seconds: 11 }))
const many = render({ sources: rows }, 'reads')
assert.match(many, /10\.0%.*&lt;1 min/)
assert.match(many, /<details><summary>More sources \(2\).*&lt;tag&gt;9/)
assert.doesNotMatch(many, /<tag>|NaN|Infinity/)
assert.equal((many.match(/<progress /g) || []).length, 10)
console.log('Insights source checks passed')
