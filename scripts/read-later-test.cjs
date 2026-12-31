const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')

// Test rendering, query scope and filing operations without a live account.
async function checkReadLater(){
 const calls=[], undo=[]
 const scope=vm.createContext({
  setInterval(){}, document:{addEventListener(){}}, english:{}, state:{lang:'en',zone:'Europe/Berlin'}, input:{value:'orbit'},
  me:{}, filter:'snoozed', entries:[{id:17}], book:{archived:0,snoozed:2},
  tr816:(de,en)=>scope.state.lang==='en'?en:de, icon:name=>'['+name+']', esc:s=>s,
  $:()=>null, body:{classList:{remove(){}}},
  request:async(path,method,payload)=>{
   assert.equal(path,'articles/17/organize')
   assert.equal(method,'POST')
   calls.push({...payload})
   return {count:1,undo:'op',instapaper:scope.syncResult}
  },
  rememberUndo:(operation,message,bulk)=>undo.push({operation,message,bulk}),
  select:async filter=>assert.equal(filter,scope.filter)
 })
 const read=name=>fs.readFileSync(path.join(__dirname,'../internal/web/static',name+'.js'),'utf8')
 for(const name of ['regional','organize','searches'])vm.runInContext(read(name),scope)
 scope.loose='unfiled'
 scope.refreshSearches=()=>{}
 assert.equal(scope.scopedQuery(),'is:later (orbit)')
 const names=new Map(),counts=new Map()
 const nav=scope.filingNav((id,symbol)=>symbol+names.get(id),names,counts)
 assert.equal(nav,'[bookmark]Read later[archive]Archive')
 assert.equal(counts.get('snoozed'),2)
 assert.equal(scope.laterLabels21(scope.entries[0])[1],'Read later')
 await scope.toggleLater21(0)
 scope.entries[0].later=true
 assert.equal(scope.laterLabels21(scope.entries[0])[1],'Remove from Read later')
 assert.equal(scope.markers21(scope.entries[0]),'')
 scope.filter='Favoriten'
 assert.match(scope.markers21(scope.entries[0]),/\[bookmark\]Read later/)
 await scope.toggleLater21(0)
 const options={local:'2028-03-26T09:30',zone:scope.state.zone,unread:true}
 await scope.file21(0,'snooze',options)
 scope.entries[0]={id:17,wake:Date.parse('2028-03-26T07:30:00Z')/1000}
 assert.equal(scope.isLater21(scope.entries[0]),true)
 assert.match(scope.markers21(scope.entries[0]),/\[clock\].*9:30/)
 await scope.file21(0,'later')
 assert.match(undo.at(-1).message,/Still saved/)
 await scope.toggleLater21(0)
 assert.deepEqual(calls,[{action:'later'},{action:'restore'},{action:'snooze',...options},{action:'later'},{action:'restore'}])
 assert.equal(undo.length,calls.length)
 assert.ok(undo.every(u=>u.operation==='op'&&u.bulk))
 // The server alone knows if this account is linked. Requests are always local filing actions.
 scope.entries[0]={id:17}
 for(const [result,hint] of [[undefined,/^Saved for later$/],['queued',/Instapaper sync queued/],['sent',/Sent to Instapaper/],['failed',/unconfirmed/],['expired',/Reconnect Instapaper/],['skipped',/Local only · Link not sent to Instapaper/]]){
  scope.syncResult=result
  await scope.toggleLater21(0)
  assert.deepEqual(calls.at(-1),{action:'later'})
  assert.match(undo.at(-1).message,hint)
 }
 scope.syncResult=undefined
 scope.entries[0].later=true
 await scope.file21(0,'snooze',options)
 assert.deepEqual(calls.at(-1),{action:'snooze',...options})
 await scope.toggleLater21(0)
 assert.deepEqual(calls.at(-1),{action:'restore'})
 // Existing time preferences apply across calendar boundaries.
 scope.state.morning='07:15'
 scope.state.lang='de'
 const presets=scope.presets21(new Date('2028-01-30T23:10:00Z'))
 assert.equal(presets[1][1],'2028-02-01T07:15')
 assert.equal(presets[4][1],'2028-02-29T07:15')
 scope.filingNav((id,symbol)=>symbol+names.get(id),names,counts)
 assert.equal(names.get('snoozed'),'Später lesen')
 console.log('Read later navigation, save, return date and undo checks passed')
}
checkReadLater().catch(err=>{console.error(err);process.exitCode=1})
