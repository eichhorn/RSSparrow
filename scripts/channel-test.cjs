const assert=require('node:assert/strict')
const plan=require('./channel.cjs')
assert.deepEqual(plan('0.4.0').aliases,['stable','latest'])
assert.deepEqual(plan('0.3.2.1','stable'),{
 version:'0.3.2.1',channel:'stable',image:'ghcr.io/eichhorn/rssparrow',aliases:['stable','latest'],publish:true
})
assert.deepEqual(plan('0.4.0-beta.1').aliases,['beta'])
assert.equal(plan('0.3.0-dev.15','demo').version,'0.3.0-demo.15')
for(const channel of ['dev','demo'])assert.equal(plan('0.3.0-dev.15',channel).publish,false)
for(const v of ['0.3.0.14','v0.4.0','0.4.0-beta.01','0.4.0-rc','0.4.0-demo.1','0.4.0+build','0.4.0-dev.2','0.4.0-beta.1'])
 assert.throws(()=>plan(v,'stable'))
for(const v of ['0.3.0.1','0.3.0.99','0.3.2.0','0.3.2.01','0.3.2.1.1','0.3.2.1-beta.1','0.3.2.1-dev.1','0.3.2.1-demo.1'])
 assert.throws(()=>plan(v))
for(const c of ['beta','demo','latest','dev']){
 assert.throws(()=>plan('0.4.0',c))
 assert.throws(()=>plan('0.3.2.1',c))
}

// GitHub returns tags in pages. Check every tag regardless of ordering.
const {assertNewer}=plan
assertNewer('0.3.0',['v0.3.0.14'])
assertNewer('0.3.2.1',['v0.4.0-beta.1','v0.3.2','v0.3.0.14','v0.5.0-dev.1','v0.6.0-demo.1'])
assertNewer('0.3.2.10',['v0.3.2.9'])
assertNewer('0.3.3',['v0.3.2.99'])
assertNewer('0.4.0-beta.10',['v0.4.0-beta.9','v0.3.2.1'])
for(const [version,tag] of [
 ['0.3.2.1','v0.3.2.1'],['0.3.2.1','v0.3.2.10'],['0.3.2.9','v0.3.2.10'],
 ['0.3.2','v0.3.2.1'],['0.3.2.99','v0.3.3'],['0.3.2.1','v0.4.0'],
 ['0.4.0-beta.9','v0.4.0-beta.10'],['0.4.0-beta.2','v0.4.0-beta.2']
]) assert.throws(()=>assertNewer(version,['v0.3.0',tag,'v0.3.1']),/must be newer/)
console.log('Channel isolation OK')
