'use strict'
const assert=require('node:assert/strict')
const fs=require('node:fs')
const path=require('node:path')
const vm=require('node:vm')

// Exercise the actual reader state across pages, searches and delayed writes.
async function test(){
 const scope=vm.createContext({
  window:{},defaults:{},english:{},loose:'Unfiled',input:{value:''},dialog:{close(){}},body:{dataset:{}},
  URLSearchParams,structuredClone,saved:{items:[]},esc:String,tr816:(_,en)=>en,t:String,$:()=>({}),
  healthNotifications(){},draw(){},rememberUndo(){},pulse70(){},isLater21:()=>false,searchZone:()=>'UTC',
  matchMedia:()=>({matches:true}),filter:'',current:-1,visible:[],temporaryFull:null,appliedQuery:''
 })
 const run=code=>vm.runInContext(code,scope)
 for(const file of ['app','copies'])run(fs.readFileSync(path.join(__dirname,'../internal/web/static/'+file+'.js'),'utf8'))
 run('me={}')
 const items=[1,2,3,4].map(id=>({id,feed:1,title:String(id),is_read:id===4,starred:false}))
 const ids=()=>Array.from(run('entries'),a=>a.id)
 let delay,release
 scope.request=async(path,method,payload)=>{
  const {pathname,searchParams:q}=new URL(path,'https://reader.example.org/')
  if(pathname==='/catalog')return {items:[1,2].map(id=>({id,groups:[],unread:2,stars:0})),groups:[]}
  if(method==='PATCH'){
   if(delay)await delay
   return Object.assign(items.find(a=>pathname==='/articles/'+a.id),payload)
  }
  if(pathname==='/articles/read'){
   if(delay)await delay
   assert.equal(q.get('view'),'unread')
   for(const a of items)a.is_read=true
   return {count:2}
  }
  const keep=payload?.keep||[]
  if(keep.length)assert.equal(pathname,'/articles/visit')
  const rows=items.filter(a=>a.feed===Number(q.get('feed'))&&a.id>Number(q.get('before'))&&
    (!q.has('q')||a.title===q.get('q'))&&(q.get('view')!=='unread'||!a.is_read||keep.includes(a.id)))
  return {items:rows.slice(0,2),before:rows.length>2?rows[1].id:null}
 }
 await scope.select('f1')
 assert.deepEqual(ids(),[1,2])
 await scope.changeFlag(0,'read')
 await scope.more()
 assert.deepEqual(ids(),[1,2,3])
 await scope.changeFlag(2,'read')
 scope.input.value='4'
 await scope.select('f1')
 assert.deepEqual(ids(),[4],'search includes old articles')
 scope.input.value=''
 await scope.select('f1',true)
 await scope.more()
 assert.deepEqual(ids(),[1,2,3],'a search must not add older articles to the visit')
 await scope.markRead()
 await scope.more()
 assert.deepEqual(ids(),[1,2,3],'bulk read preserves loaded pages')
 await scope.changeFlag(0,'read')
 await scope.select('f2')
 await scope.select('f1')
 assert.deepEqual(ids(),[1],'unread again')
 delay=new Promise(resolve=>{release=resolve})
 const reading=scope.changeFlag(0,'read',true),leaving=scope.select('f2')
 release()
 await Promise.all([reading,leaving])
 await scope.select('f1')
 assert.deepEqual(ids(),[])
 items[0].is_read=false
 await scope.select('f1',true)
 delay=new Promise(resolve=>{release=resolve})
 const marking=scope.markRead(),switching=scope.select('f2')
 release()
 await Promise.all([marking,switching])
 assert.equal(scope.filter,'f2','a late bulk action must not reopen the previous feed')
 console.log('Feed pagination, refresh, search isolation, bulk read and delayed read checks passed')
}
test().catch(err=>{console.error(err);process.exitCode=1})
