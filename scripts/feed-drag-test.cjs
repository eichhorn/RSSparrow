'use strict'
const assert=require('node:assert/strict')
const fs=require('node:fs')
const path=require('node:path')
const vm=require('node:vm')

// Test the same helpers used by drag/drop and the accessible context menu.
async function test(){
 const calls=[],messages=[],refreshes=[],saves=[],nav={addEventListener(){},setAttribute(){},removeAttribute(){},focus(){}}
 const owner={},groups=[{id:'gA',name:'A'},{id:'gB',name:'B'},{id:'gNew',name:'New'}]
 const item={id:'f17',key:17,name:'Daily',groups:['gA','gB']}
 const book={revision:3,groups,items:[item,{id:'f8',key:8,groups:[],is_virtual:true}]}
 let result
 const scope=vm.createContext({
  me:owner,book,baseline:structuredClone(book),filter:'f17',state:{closed:['gNew']},dialog:{open:false},
  document:{querySelector:()=>nav},$:()=>nav,groupID:g=>'g'+g,notify:m=>messages.push(m),
  t:x=>x,tr816:(de,en)=>en,select:async id=>refreshes.push(id),draw(){},async save(immediate){saves.push(immediate)},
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

 // Reordering a single appearance never changes catalog or article indices.
 book.items.push({id:'f3',key:3,name:'Zebra',groups:['gA','gB']},{id:'f2',key:2,name:'Apple',groups:['gA','gB']},
  {id:'f21',key:21,name:'Blue',groups:[]},{id:'f22',key:22,name:'Amber',groups:[]})
 scope.baseline=structuredClone(book)
 const original=structuredClone(book)
 const order=folder=>Array.from(scope.orderedFeedKeys(folder))
 const move=(id,folder,key,after=false)=>scope.moveSidebarFeed(source(id,folder),folder,{key,after})
 const priorCalls=calls.length
 assert.deepEqual(order('gA'),[2,17,3])
 await move('f3','gA',2)
 assert.equal(saves.at(-1),true)
 assert.deepEqual(order('gA'),[3,2,17])
 assert.deepEqual(order('gB'),[2,3])
 await move('f3','gA',2,true)
 assert.deepEqual(order('gA'),[2,3,17])
 await move('f21',loose,22)
 assert.deepEqual(order(loose),[21,22])
 const saved=saves.length
 await move('f21',loose,21)
 await move('f21',loose,17)
 await scope.moveSidebarFeed(a,'gA',{key:2})
 assert.equal(saves.length,saved,'ignore invalid, self and stale drops')
 assert.equal(calls.length,priorCalls)
 assert.deepEqual(structuredClone(book),original)
 assert.deepEqual(scope.baseline,original)

 const choose=name=>{
  const menu={}
  scope.feedOrderMenu({dataset:{filter:'f3'},closest:()=>({dataset:{dropFolder:'gA'}})},'f3',(_,en,fn)=>menu[en]=fn)
  menu[name]()
 }
 choose('Move up')
 assert.deepEqual(order('gA'),[3,2,17])
 choose('Move down')
 assert.deepEqual(order('gA'),[2,3,17])
 choose('Sort feeds alphabetically')
 assert.equal(scope.state.feedOrder.gA,undefined)
 assert.deepEqual(order('gA'),[2,17,3])
 const saver=scope.save
 scope.save=()=>Promise.reject(Error('failed'))
 await move('f3','gA',2)
 assert.deepEqual(order('gA'),[2,17,3],'failed preference writes must restore the prior order')
 scope.save=saver
 result={ok:true,revision:7,groups:['A']}
 await scope.moveSidebarFeed(source('f21',loose),'gA',{key:2})
 assert.deepEqual(order('gA'),[21,2,17,3])
 assert.deepEqual(order(loose),[22])
 book.items.push({id:'f25',key:25,name:'Aardvark',groups:['gA']})
 assert.deepEqual(order('gA'),[21,2,17,3,25],'new feeds follow a manual order')
 scope.renameFeedOrder('gA','C')
 assert.equal(scope.state.feedOrder.gA,undefined)
 assert.deepEqual(Array.from(scope.state.feedOrder.gC),[21,2,17,3])
 scope.renameFeedOrder('gC',null)
 assert.equal(scope.state.feedOrder.gC,undefined)

 // The folder list is independent of per-folder subscription positions.
 const folders=()=>Array.from(scope.orderedFolderIDs())
 const folderMenu=id=>{
  const menu={}
  const target={dataset:{filter:id},closest:selector=>selector==='.folder'?{}:null}
  scope.feedOrderMenu(target,id,(de,en,fn)=>menu[en]=fn)
  return menu
 }
 const beforeFolders=structuredClone(book),priorSaves=saves.length
 assert.deepEqual(folders(),['gA','gB','gNew',loose])
 scope.placeSidebarItem('gB',null,{key:'gA'})
 assert.deepEqual(folders(),['gB','gA','gNew',loose])
 scope.placeSidebarItem('gB',null,{key:'gNew',after:true})
 assert.deepEqual(folders(),['gA','gNew','gB',loose])
 scope.placeSidebarItem('gB',null,{key:'gB'})
 scope.placeSidebarItem('gB',null,{key:'gMissing'})
 assert.equal(saves.length,priorSaves+2)
 folderMenu(loose)['Move up']()
 assert.deepEqual(folders(),['gA','gNew',loose,'gB'])
 assert.deepEqual(Array.from(scope.orderedFolderIDs(false)),['gA','gNew','gB'])
 folderMenu(loose)['Move down']()
 assert.deepEqual(folders(),['gA','gNew','gB',loose])
 assert.deepEqual(structuredClone(book),beforeFolders)
 scope.save=()=>Promise.reject(Error('failed'))
 folderMenu('gB')['Sort folders alphabetically']()
 await Promise.resolve()
 assert.deepEqual(folders(),['gA','gNew','gB',loose])
 scope.save=saver
 book.groups.push({id:'gAbc',name:'Abc'})
 assert.deepEqual(folders(),['gA','gNew','gB',loose,'gAbc'])
 scope.renameFeedOrder('gNew','Z')
 assert.deepEqual(Array.from(scope.state.folderOrder),['gA','gZ','gB',loose])
 scope.renameFeedOrder('gZ','B')
 assert.deepEqual(Array.from(scope.state.folderOrder),['gA','gB',loose])
 scope.renameFeedOrder('gA',null)
 assert.deepEqual(Array.from(scope.state.folderOrder),['gB',loose])
 folderMenu('gB')['Sort folders alphabetically']()
 assert.equal(scope.state.folderOrder,undefined)
 assert.deepEqual(folders(),['gA','gAbc','gB','gNew',loose])
 console.log('Sidebar order, keyboard reset, membership, revision, rollback and rename checks passed')
}
test().catch(err=>{console.error(err);process.exitCode=1})
