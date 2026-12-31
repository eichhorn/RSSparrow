'use strict'
const assert=require('node:assert/strict')
const fs=require('node:fs')
const path=require('node:path')
const vm=require('node:vm')

// Test the same helpers used by drag/drop and the accessible context menu.
async function test(){
 const calls=[],messages=[],refreshes=[],nav={addEventListener(){},setAttribute(){},removeAttribute(){}}
 const owner={},groups=[{id:'gA',name:'A'},{id:'gB',name:'B'},{id:'gNew',name:'New'}]
 const item={id:'f17',key:17,name:'Daily',groups:['gA','gB']}
 const book={revision:3,groups,items:[item,{id:'f8',key:8,groups:[],is_virtual:true}]}
 let result
 const scope=vm.createContext({
  me:owner,book,baseline:structuredClone(book),filter:'f17',state:{closed:['gNew']},dialog:{open:false},
  document:{querySelector:()=>nav},$:()=>nav,groupID:g=>'g'+g,notify:m=>messages.push(m),
  t:x=>x,tr816:(de,en)=>en,select:async id=>refreshes.push(id),draw(){},save(){},
  request:async(...args)=>{calls.push(JSON.parse(JSON.stringify(args)));if(result instanceof Error)throw result;return result}
 })
 for(const file of ['catalog','feed-drag']){
  vm.runInContext(fs.readFileSync(path.join(__dirname,'../internal/web/static',file+'.js'),'utf8'),scope)
 }
 const source=(id,from)=>scope.feedDragSource({dataset:{filter:id},closest:()=>({dataset:{dropFolder:from}})})
 const loose='Ohne Ordner'
 assert.equal(source('f8',loose),null)
 assert.equal(source('f17','gNew'),null)
 const a=source('f17','gA')
 assert.equal(scope.unfileLabel(a),'Remove from all folders')
 await scope.moveSidebarFeed(a,'gA')
 await scope.moveSidebarFeed(a,'unknown')
 scope.me={}
 await scope.moveSidebarFeed(a,'gNew')
 scope.me=owner
 assert.equal(calls.length,0)
 result={ok:true,revision:4,groups:['B','New']}
 await scope.moveSidebarFeed(a,'gNew')
 assert.deepEqual(calls[0],['feeds/17/move','POST',{revision:3,from:'A',to:'New'}])
 assert.equal(item.groups.join(),'gB,gNew')
 assert.equal(scope.baseline.items[0].groups.join(),'gB,gNew')
 assert.equal(scope.baseline.revision,4)
 assert.equal(scope.state.closed.length,0)
 assert.equal(refreshes.length,0)
 await scope.moveSidebarFeed(a,loose)
 assert.equal(calls.length,1,'stale source must not submit')
 result=new Error('failed')
 await scope.moveSidebarFeed(source('f17','gB'),loose)
 assert.equal(messages.at(-1),'failed')
 assert.equal(book.revision,4)
 assert.equal(item.groups.join(),'gB,gNew')
 result={ok:true,revision:5,groups:[]}
 await scope.moveSidebarFeed(source('f17','gB'),loose)
 assert.deepEqual(calls.at(-1)[2],{revision:4,from:'B',to:''})
 assert.equal(item.groups.length,0)
 scope.filter=loose
 result={ok:true,revision:6,groups:['A']}
 await scope.moveSidebarFeed(source('f17',loose),'gA')
 assert.deepEqual(calls.at(-1)[2],{revision:5,from:'',to:'A'})
 assert.deepEqual(refreshes,['gA'],'switch from disappearing unfiled to destination')
 console.log('Sidebar feed moves, revision checks and membership updates passed')
}
test().catch(err=>{console.error(err);process.exitCode=1})
