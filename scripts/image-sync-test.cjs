'use strict'
const vm=require('node:vm'),fs=require('node:fs'),assert=require('node:assert/strict')
const code=fs.readFileSync('internal/web/static/mobile.js','utf8')
async function run(status,expected){
 const shelf={owner:1,login:'reader',space:'a',items:[]}
 const bodies={},rows=[3,2,2,1,3].map((count,i)=>{
  const id=i+1
  bodies[id]={text:'story',media:Array.from({length:count},(_,j)=>'/api/v1/articles/'+id+'/images/'+j)}
  return {id,saved:true}
 })
 let calls=0,stored=0
 const events={addEventListener(){}}
 const scope={window:events,document:events,navigator:{onLine:true},me:{id:1,login:'reader'},
  AbortSignal,state:{lang:'en'},tr816:(de,en)=>en,$:()=>null,notify:assert.fail,
  request:async path=>path.includes('&ids=')?bodies:rows,
  fetch:async()=>{calls++;return {status,ok:status<300,headers:{get:()=>status===200?'image/png':null},blob:async()=>({size:1})}},
  library54:{read:()=>shelf,prefs:()=>({gallery:true,full:true,limit:12,mb:1}),
   usage:()=>0,size:()=>5,bytes:()=>5,write:()=>{},prune:async()=>{},
   put:async(s,row,text,image,media)=>{assert.equal(text,'story');stored+=media.length}}}
 await vm.runInNewContext(code+'\ndownload54(true)',scope)
 assert.equal(calls,expected)
 assert.equal(shelf.items.length,5)
 assert.equal(stored,status===200?11:0)
}
Promise.all([run(204,11),run(200,11),run(404,3),run(403,3)]).then(()=>console.log('Offline gallery and text sync passed'))
