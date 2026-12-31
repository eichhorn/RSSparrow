'use strict'
const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const fs = require('node:fs')
const vm = require('node:vm')
const script = fs.readFileSync('internal/web/static/instapaper-return.js','utf8')

async function test(){
 for(const mount of ['', '/demo']){
  for(const mode of ['connected','denied','unauthorized','duplicate','missing','unknown','network']){
   const state=randomUUID(),code=randomUUID()
   const pathname=mount+'/api/v1/instapaper/callback'
   const query=new URLSearchParams({state,code})
   if(mode==='denied'){query.delete('code');query.set('error','access_denied')}
   if(mode==='duplicate')query.append('state',state)
   if(mode==='missing')query.delete('state')
   const calls=[]
   let destination,cleaned
   const sandbox={
    URLSearchParams,
    location:{pathname,search:'?'+query,replace:path=>destination=path},
    history:{replaceState:(state,title,path)=>cleaned=path},
    fetch:async(url,params)=>{
     calls.push({url,params,cleaned})
     if(mode==='network')throw Error('offline')
     if(mode==='unauthorized')return {status:401,ok:false}
     return {status:200,ok:true,json:async()=>({result:mode==='unknown'?code:mode})}
    }
   }
   await vm.runInNewContext(script,sandbox)
   assert.equal(cleaned,pathname)
   assert.equal(calls.length,['duplicate','missing'].includes(mode)?0:1)
   for(const {url,params,cleaned} of calls){
    assert.equal(cleaned,pathname)
    assert.equal(url,'/api/v1/instapaper/finish')
    assert.equal(params.method,'POST')
    assert.equal(params.credentials,'same-origin')
    assert.equal(params.redirect,'error')
    assert.equal(params.cache,'no-store')
    assert.deepEqual(JSON.parse(params.body),{state,code:mode==='denied'?'':code,error:mode==='denied'?'access_denied':''})
   }
   const expected={connected:'connected',denied:'denied',unauthorized:'expired'}[mode]||'failed'
   assert.equal(destination,(mount||'/')+'#instapaper='+expected)
  }
 }
 console.log('Instapaper return keeps grant data out of reader URLs on both mounts')
}
test().catch(err=>{console.error(err);process.exitCode=1})
