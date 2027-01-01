'use strict'
const fs = require('node:fs')
const vm = require('node:vm')
const assert = require('node:assert/strict')
const path = require('node:path')
const source = fs.readFileSync(path.join(__dirname, '../internal/web/static/add-feed.js'), 'utf8')
const catalog = fs.readFileSync(path.join(__dirname, '../internal/web/static/catalog.js'), 'utf8')
const picker = vm.runInNewContext(catalog+'\n;'+source + '\n;({feedTopics,selectedFeedTopics,rankFeedTopics,releaseAddress,bindReleases,feedInputAddress,feedSearchQuery,address,upsert})',{URL,book:{items:[]},t:s=>s})
const sourcesByTitle=new Map(picker.feedTopics.flatMap(topic=>topic[4]))
for(const [input,website,title,feed] of [
 ['tagesschau.de','https://tagesschau.de/','tagesschau','www.tagesschau.de/xml/rss2/'],
 ['spiegel.de','https://spiegel.de/','DER SPIEGEL · Schlagzeilen','www.spiegel.de/schlagzeilen/index.rss'],
 ['https://golem.de','https://golem.de/','Golem.de','rss.golem.de/rss.php?feed=RSS2.0'],
 ['http://heise.de','http://heise.de/','heise online','www.heise.de/rss/heise-atom.xml']
]){
 assert.equal(picker.feedInputAddress(input),website)
 assert.equal(picker.feedSearchQuery(input),new URL(website).hostname)
 assert.equal(sourcesByTitle.get(title),feed)
}
assert.equal(sourcesByTitle.get('DER SPIEGEL · Politik'),'www.spiegel.de/politik/index.rss')
for(const [raw,expected] of [
 [' golem.de ', 'https://golem.de/'],
 ['www.GOLEM.de/', 'https://www.golem.de/'],
 ['//example.org/blog#section','https://example.org/blog'],
 ['example.org:443/path?next=https://example.com/a','https://example.org/path?next=https://example.com/a'],
 ['HTTP://Example.org:80/feed?section=A#topic','http://example.org/feed?section=A'],
 ['https://rss.golem.de/rss.php?feed=RSS2.0&topic=tech','https://rss.golem.de/rss.php?feed=RSS2.0&topic=tech'],
 ['www.technologyreview.com/feed/', 'https://www.technologyreview.com/feed/']
])assert.equal(picker.feedInputAddress(raw),expected)
for(const raw of ['','news','tech news','/feed.xml','https:///example.org','ftp://example.org','javascript:alert(1)','name@example.org',
 'https://person@example.org/feed','example.org:8443/path','example.org/path with spaces','example.org\\other','example.org/'+'a'.repeat(2000)]){
 assert.equal(picker.feedInputAddress(raw),'',raw.slice(0,40))
}
assert.equal(picker.address('golem.de'),'','OPML still requires absolute URLs')
for(const value of ['golem.de','www.golem.de','https://WWW.GOLEM.de/news/article.html?story=1']){
 assert.equal(picker.feedSearchQuery(value),'golem.de')
}
assert.equal(picker.feedSearchQuery(' Good News '),'good news')
const item=picker.upsert({url:picker.feedInputAddress('example.org/feed'),groups:[]})
assert.equal(item.url,'https://example.org/feed')
assert.throws(()=>picker.upsert({url:picker.feedInputAddress('https://example.org/feed#top'),groups:[]}),/schon abonniert/)
console.log('Website and feed input normalization passed')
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
 ['no_feed',/RSS or Atom/],
 ['feed_encoding',/encoding/], ['invalid_feed',/invalid data/], ['feed_too_large',/2 MB/]
]){
 const de=localized.feedErrors[code]
 assert.ok(de && (code==='no_feed'||de!==localized.feedErrors.no_feed))
 assert.match(localized.english[de],match)
}
console.log('Feed error messages available in German and English')
