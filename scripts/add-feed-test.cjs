'use strict'
const fs = require('node:fs')
const vm = require('node:vm')
const assert = require('node:assert/strict')
const path = require('node:path')
const source = fs.readFileSync(path.join(__dirname, '../internal/web/static/add-feed.js'), 'utf8')
const picker = vm.runInNewContext(source + '\n;({feedTopics,selectedFeedTopics,rankFeedTopics,releaseAddress,bindReleases})')
for (const [provider, input, url] of [
 ['github','owner/project','https://github.com/owner/project/releases.atom'],
 ['github','https://github.com/owner/project/releases','https://github.com/owner/project/releases.atom'],
 ['github','https://github.com/owner/project.git','https://github.com/owner/project/releases.atom'],
 ['github','https://github.com/owner/project/releases.atom','https://github.com/owner/project/releases.atom'],
 ['gitlab','team/subgroup/project','https://gitlab.com/team/subgroup/project/-/tags?format=atom'],
 ['gitlab','https://gitlab.com/team/project/-/releases','https://gitlab.com/team/project/-/tags?format=atom'],
 ['gitlab','https://gitlab.com/team/project/','https://gitlab.com/team/project/-/tags?format=atom']
]) assert.equal(picker.releaseAddress(provider,input).url,url)
for(const raw of ['../project','user/foo/../../bar','a/b?token=123','https://github.com.evil.example/a/b',
 'https://other.invalid/repo','a/b/c','https://github.com/a/%2e%2e','user/repo#tag','user/repo?x','user/repo/extra']){
 assert.equal(picker.releaseAddress('github',raw),null)
}
assert.equal(picker.releaseAddress('unknown','owner/repo'),null)
const chosen=picker.selectedFeedTopics('Biologie, Politik')
const rank=picker.rankFeedTopics(chosen,'security cve')
assert.deepEqual([...rank.slice(0,2)].map(x=>x[0]),['politics','biology'])
assert.equal(rank[2][0],'security')
for(const [id,,, ,sources] of picker.feedTopics){
 assert.equal(picker.selectedFeedTopics(id).has(id),true)
 assert.ok(sources.length>=2)
 for(const [,url] of sources)assert.equal(new URL('https://'+url).protocol,'https:')
}
console.log('Add Feed source ranking and release addresses passed')

const app = fs.readFileSync(path.join(__dirname, '../internal/web/static/app.js'), 'utf8')
const localized = vm.runInNewContext(app.slice(0,app.indexOf('function report(')) + '\n;({feedErrors,english})',{defaults:{},english:{}})
for(const [code,match] of [
 ['feed_encoding',/encoding/], ['invalid_feed',/invalid data/], ['feed_too_large',/2 MB/]
]){
 const de=localized.feedErrors[code]
 assert.ok(de && de!==localized.feedErrors.no_feed)
 assert.match(localized.english[de],match)
}
console.log('Feed error messages available in German and English')
