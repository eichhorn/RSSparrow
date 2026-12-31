'use strict'
const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')

// Test both views without opening an external service or using credentials.
async function test(){
 const read=name=>fs.readFileSync(path.join(__dirname,'../internal/web/static',name+'.js'),'utf8')
 const callback='https://reader.example.org/demo/api/v1/instapaper/callback'
 let cfg={storage:true,configured:false,connected:false,admin:false,callback}
 const state=randomUUID(),clientId=randomUUID()
 const destination='https://www.instapaper.com/oauth2/authorize?'+new URLSearchParams({response_type:'code',client_id:clientId,redirect_uri:callback,state})
 const calls=[],syncCalls=[],closes=[],refreshes=[],timers=new Map()
 let allowRemoval=false,redirected='',lang='en',changed='',timer=0,failSync=false,failStatus=false
 function tick(ms){
  const [id,job]=[...timers][0]
  assert.equal(job.ms,ms)
  timers.delete(id)
  return job.task()
 }
 const scope=vm.createContext({
  URL,icon:key=>key,tr816:(de,en)=>lang==='en'?en:de,canAdmin:()=>cfg.admin,
  esc:text=>String(text).replaceAll('<','&lt;'),note:text=>text,
  absoluteStamp:unix=>new Date(unix*1000).toISOString(),
  me:{},epoch:2,selection:4,current:-1,preview71:null,filter:'snoozed',input:{value:''},appliedQuery:'',
  select:async(...args)=>refreshes.push(args), report:assert.fail, document:{hidden:false},
  setTimeout:(task,ms)=>{timers.set(++timer,{task,ms});return timer},clearTimeout:id=>timers.delete(id),
  location:{hash:'#instapaper=connected',assign:url=>redirected=url},
  history:{replaceState:(state,title,url)=>changed=url},
  dialog:{open:true,addEventListener(name,fn){assert.equal(name,'close');closes.push(fn)}},
  confirm:prompt=>{assert.match(prompt,/entire instance.*\(7\)/);return allowRemoval},
  request:async(route,method,data)=>{
   if(!method){assert.equal(route,'instapaper');if(failStatus)throw Error('offline');return cfg}
   if(route==='instapaper/sync'){
    assert.equal(method,'POST')
    syncCalls.push({...data})
    if(failSync)throw Error('offline')
    cfg={...cfg,sync:{...cfg.sync,running:true}}
    return {ok:true}
   }
   calls.push([route,method])
   if(route==='instapaper/connect')return {url:destination}
   if(route==='admin/instapaper'&&method==='PUT'){
    assert.equal(data.clientId,clientId)
    assert.equal(data.clientSecret,secret)
    cfg={...cfg,configured:true,revision:42,connections:7}
   }else if(route==='admin/instapaper'&&method==='DELETE'){
    assert.equal(data.revision,42)
    cfg={...cfg,configured:false}
   }else if(route==='instapaper'&&method==='DELETE')cfg={...cfg,connected:false,username:''}
   else assert.fail('Unexpected request')
   return {ok:true}
  }
 })
 vm.runInContext(read('instapaper'),scope)
 assert.equal(scope.instapaperReturn(),'connected')
 assert.equal(changed,'/')
 changed=''
 scope.location.hash='#notifications'
 assert.equal(scope.instapaperReturn(),'')
 assert.equal(changed,'')
 assert.equal(scope.instapaperDestination(destination,callback),destination)
 for(const bad of [
  destination.replace('https:','http:'),destination.replace('.com/', '.com.example.org/'),
  destination.replace('https://','https://other@'),destination.replace('/authorize','/token'),
  destination.replace('state=', 'code='),destination.replace('type=code','type=token'),
  destination+'&state='+state,destination+'#fragment'
 ])assert.throws(()=>scope.instapaperDestination(bad,callback))
 assert.throws(()=>scope.instapaperDestination(destination,callback.replace('/demo/','/')))
 for(const result of ['denied','failed','expired'])assert.match(scope.instapaperPanel(cfg,result),/cancelled|failed|expired/)
 assert.doesNotMatch(scope.instapaperPanel(cfg,'connected'),/Account connected|ipSecret|ipConnect|ipDisconnect/)
 lang='de'
 assert.match(scope.instapaperPanel({...cfg,configured:true},''),/Verbinden/)
 lang='en'
 const nodes={}
 const root={
  isConnected:true,focus(){},scrollIntoView(){},
  set innerHTML(markup){
   this.html=markup
   for(const selector of Object.keys(nodes))delete nodes[selector]
   for(const [,id] of markup.matchAll(/ id="(\w+)"/g))nodes['#'+id]={value:'',focus(){this.focused=true}}
   if(markup.includes('<form')){
    const client=nodes['#ipClient'],secret=nodes['#ipSecret']
    nodes.form={hidden:true,closest:()=>({}),reset(){client.value=secret.value=''}}
   }
   nodes['.ipFeedback']={classList:{add(){},remove(){}}}
  },
  querySelector:key=>nodes[key],querySelectorAll:()=>Object.values(nodes)
 }
 const reader=scope.instapaperPanel({...cfg,configured:true},'')
 assert.match(reader,/Select Connect/)
 assert.match(reader,/directly to Instapaper/)
 assert.doesNotMatch(reader,/ipBack|ipClient|ipSecret|Consumer Key|ipNext|applications\/create/)
 cfg.admin=true
 await scope.loadInstapaper(root)
 assert.match(root.html,/applications\/create/)
 assert.match(root.html,/\/demo\/api\/v1\/instapaper\/callback/)
 assert.match(root.html,/Owner Only/)
 assert.match(root.html,/Step 1 of 3/)
 assert.match(root.html,/only shows it once/)
 assert.match(root.html,/public domain name/)
 assert.equal(nodes.form.hidden,true)
 await nodes['#ipNext'].onclick()
 assert.equal(nodes.form.hidden,false)
 assert.ok(nodes['#ipClient'].focused)
 nodes['#ipSecret'].value=randomUUID()
 await nodes['#ipBack'].onclick()
 assert.equal(nodes.form.hidden,true)
 assert.equal(nodes['#ipSecret'].value,'')
 assert.equal(calls.length,0)
 await nodes['#ipNext'].onclick()
 const secret=randomUUID(),secretField=nodes['#ipSecret']
 nodes['#ipClient'].value=clientId
 secretField.value=secret
 await nodes.form.onsubmit({preventDefault(){}})
 assert.equal(secretField.value,'')
 assert.equal(root.html.includes(secret),false)
 assert.ok(nodes['#ipConnect'])
 assert.match(root.html,/Step 3 of 3/)
 assert.doesNotMatch(root.html,/ipClient|ipSecret/)
 assert.equal(redirected,'')
 await nodes['#ipConnect'].onclick()
 assert.equal(redirected,destination)
 cfg={...cfg,connected:true,username:'<img>',sync:{running:true,lastSuccess:null,lastIssue:'',linked:0,pending:1,skipped:1}}
 await scope.loadInstapaper(root,'connected')
 assert.match(root.html,/Account connected/)
 assert.doesNotMatch(root.html,/<img>|ipSecret|ipConnect/)
 assert.match(root.html,/Importing your reading list/)
 assert.match(root.html,/every 15 minutes/)
 assert.match(root.html,/id="ipSync" disabled/)
 assert.match(root.html,/id="ipIncludeLocal" disabled/)
 assert.doesNotMatch(root.html,/id="ipIncludeLocal"[^>]*checked/)
 const button=nodes['#ipSync'], checkbox=nodes['#ipIncludeLocal'], progress=nodes['#ipSyncProgress']
 cfg={...cfg,sync:{...cfg.sync,running:false,lastSuccess:'2026-07-12T08:03:00Z',linked:14}}
 await tick(2000)
 assert.match(progress.innerHTML,/Last synced · 2026-07-12/)
 assert.match(progress.innerHTML,/14 linked · 1 pending · 1 local only/)
 assert.equal(button.disabled,false)
 assert.equal(checkbox.disabled,false)
 await Promise.all([button.onclick(),button.onclick()])
 assert.deepEqual(syncCalls,[{}])
 assert.equal(button.disabled,true)
 assert.equal(checkbox.disabled,true)
 cfg={...cfg,sync:{...cfg.sync,running:false,lastIssue:'limited'}}
 await tick(2000)
 assert.match(progress.innerHTML,/limiting requests/)
 assert.equal(button.disabled,true)
 assert.equal(checkbox.disabled,true)
 cfg={...cfg,sync:{...cfg.sync,lastIssue:''}}
 await tick(30000)
 checkbox.checked=true
 await button.onclick()
 assert.deepEqual(syncCalls,[{},{includeLocal:true}])
 assert.equal(checkbox.checked,false)
 failStatus=true
 await tick(2000)
 assert.match(progress.textContent,/Status unavailable/)
 failStatus=false
 cfg={...cfg,sync:{...cfg.sync,running:false,lastIssue:''}}
 await tick(10000)
 failSync=true
 await button.onclick()
 assert.match(progress.textContent,/unconfirmed/)
 assert.equal(button.disabled,false)
 assert.deepEqual(syncCalls,[{},{includeLocal:true},{}])
 failSync=false
 assert.equal(refreshes.length,0)
 scope.dialog.open=false
 for(const close of closes.splice(0))close()
 assert.equal(timers.size,0)
 assert.deepEqual(refreshes,[['snoozed',true]])
 scope.dialog.open=true
 scope.current=3
 lang='de'
 await scope.loadInstapaper(root)
 assert.match(root.html,/Jetzt abgleichen/)
 assert.match(root.html,/14 verknüpft · 1 ausstehend · 1 nur lokal/)
 assert.match(scope.instapaperProgress({...cfg.sync,lastIssue:'paused'}),/Abgleich pausiert/)
 assert.match(scope.instapaperProgress({...cfg.sync,lastIssue:'failed'}),/Abgleich fehlgeschlagen/)
 assert.match(scope.instapaperProgress({...cfg.sync,lastIssue:'retry'}),/erneut/)
 lang='en'
 await nodes['#ipSync'].onclick()
 scope.dialog.open=false
 for(const close of closes.splice(0))close()
 assert.equal(refreshes.length,1,'must not replace an actively read article')
 assert.equal(timers.size,0)
 scope.dialog.open=true
 await scope.loadInstapaper(root)
 await nodes['#ipDisconnect'].onclick()
 assert.equal(timers.size,0)
 assert.match(root.html,/Reconnect/)
 assert.doesNotMatch(root.html,/ipSync|ipIncludeLocal/)
 const before=calls.length
 await nodes['#ipRemove'].onclick()
 assert.equal(before,calls.length)
 allowRemoval=true
 await nodes['#ipRemove'].onclick()
 assert.deepEqual(calls,[
  ['admin/instapaper','PUT'],['instapaper/connect','POST'],['instapaper','DELETE'],['admin/instapaper','DELETE']
 ])
 assert.match(root.html,/App removed/)
 assert.doesNotMatch(scope.instapaperPanel({...cfg,storage:false},''),/ipSecret|ipConnect/)
 console.log('Instapaper setup, OAuth validation, sync polling, manual backfill consent, recovery, navigation and disconnect passed')
}
test().catch(err=>{console.error(err);process.exitCode=1})
