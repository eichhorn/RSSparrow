const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')

const state = {lang:'en'}
const source = fs.readFileSync(path.join(__dirname,'../internal/web/static/consent.js'),'utf8')
const {consentStatus,consentPoint,consentDurationOptions} = vm.runInNewContext(
 source+'\n;({consentStatus,consentPoint,consentDurationOptions})',
 {english:{},feedErrors:{},state,tr816:(de,en)=>state.lang==='en'?en:de}
)
const active = {active:true,configured:true,host:'example.invalid',until:0}
assert.equal(consentStatus(active),'Active · unlimited · example.invalid')
assert.match(consentStatus({...active,until:1893499200}),/^Active until .*2030 · example.invalid$/)
assert.equal(consentStatus({...active,active:false}),'Expired or unreadable')
assert.equal(consentStatus({}),'Off · no cookies saved')
assert.match(consentDurationOptions(),/^<option value="0" selected>Unlimited<\/option>/)
assert.equal(consentDurationOptions().match(/ selected/g).length,1)
assert.deepEqual([...consentDurationOptions().matchAll(/value="(\d+)"/g)].map(m=>Number(m[1])),[0,1,7,30,90])
state.lang='de'
assert.equal(consentStatus(active),'Aktiv · unbegrenzt · example.invalid')
assert.match(consentDurationOptions(),/^<option value="0" selected>Unbegrenzt<\/option>/)

// The isolated browser uses a fixed viewport, even on a narrow phone.
for(const width of [320,960]){
 const rect={left:35,top:58,width,height:width*.75}
 const click=(x,y)=>({...consentPoint(rect,{clientX:rect.left+x,clientY:rect.top+y})})
 assert.deepEqual(click(width*.5,rect.height*.25),{x:480,y:180})
 assert.deepEqual(click(-.4,-.2),{x:0,y:0})
 assert.deepEqual(click(width,rect.height),{x:959,y:719})
}
console.log('Full-text cookie UI tests passed')
