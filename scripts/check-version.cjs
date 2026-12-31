'use strict'
const fs=require('node:fs')
const assert=require('node:assert/strict')
const read=file=>fs.readFileSync(file,'utf8')
const version=read('VERSION').trim()
require('./channel.cjs')(version)
for(const [file,fragment] of [
 ['internal/release/release.go','const SourceVersion = "'+version+'"'],
 ['internal/web/static/settings.js','__RELEASE_VERSION__'],
 ['internal/web/static/settings.js','__RELEASE_CHANNEL__'],
 ['internal/feeds/http.go','"RSSparrow/" + release.Version'],
 ['docs/roadmap.md','v'+version],
 ['CHANGELOG.md','v'+version]
]) assert.ok(read(file).includes(fragment),file+' must match VERSION')
for(const [folder,tag] of Object.entries({quickstart:'stable',beta:'beta',dev:'dev',demo:'demo'})){
 const yaml=read('deploy/'+folder+'/compose.yaml')
 const registry=['stable','beta'].includes(tag)?'ghcr.io/eichhorn/':''
 assert.equal(yaml.match(/^  image: (.+)$/m)[1],registry+'rssparrow:'+tag)
 assert.equal(yaml.includes('rssparrow_demo'),tag==='demo')
 assert.equal(yaml.includes('DEMO: "true"'),tag==='demo')
}
assert.equal(read('LICENSE'),read('internal/web/static/agpl.txt'))
console.log('Version references match '+version)

const settings=read('internal/web/static/settings.js')
for(const match of read('internal/web/static/notices.txt').matchAll(/^===== (.+?) · https:\/\/pkg\.go\.dev\//gm)){
 assert.ok(settings.includes("['"+match[1]+"',"),'Review license and About entry for '+match[1])
}
