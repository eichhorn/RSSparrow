// The small manifest doubles as the durable edit queue. Bodies never go into the HTTP cache.
const library54=(()=>{
 const key='rssparrow.shelf'
 const defaults={auto:true,days:7,limit:500,full:true,gallery:false,images:false,unread:true,stars:true,mb:250}
 const read=()=>JSON.parse(localStorage.getItem(key)||'null')
 const prefs=s=>({...defaults,...s?.options})
 const size=text=>new Blob([text||'']).size
 const bytes=row=>(row.bytes||size(row.text))+(row.picture||0)
 const usage=rows=>rows.reduce((n,r)=>n+bytes(r),0)
 function write(s){
  if(!s||s.space!==read()?.space||s.owner!==read()?.owner)throw Error('Offline library changed')
  localStorage.setItem(key,JSON.stringify(s))
 }
 function open(space){
  return new Promise((resolve,reject)=>{
   const req=indexedDB.open('rssparrow-'+space,1)
   req.onupgradeneeded=()=>req.result.createObjectStore('articles')
   req.onerror=()=>reject(req.error)
   req.onsuccess=()=>resolve(req.result)
  })
 }
 async function run(s,mode,fn){
  const db=await open(s.space)
  try{
   if(read()?.space!==s.space){indexedDB.deleteDatabase('rssparrow-'+s.space);throw Error('Expired library')}
   return await new Promise((resolve,reject)=>{
    const tx=db.transaction('articles',mode)
    tx.onabort=()=>reject(tx.error)
    const result=fn(tx.objectStore('articles'))
    tx.oncomplete=()=>resolve(result?.result)
   })
  }finally{db.close()}
 }
 const load=(s,r)=>r.key?run(s,'readonly',store=>store.get(r.key)):{text:r.text}
 async function put(s,row,text,image,media=[]){
  row.key=crypto.randomUUID()
  row.bytes=size(text);row.picture=media.reduce((n,x)=>n+x.size,image?.size||0)
  await run(s,'readwrite',store=>store.put({text,image,media},row.key))
 }
 const prune=s=>run(s,'readwrite',store=>{
  const request=store.getAllKeys()
  request.onsuccess=()=>{
   const used=new Set(read()?.items.map(x=>x.key))
   for(const k of request.result)if(!used.has(k))store.delete(k)
  }
 })
 function clear(){
  const s=read()
  localStorage.removeItem(key)
  if(s?.space)indexedDB.deleteDatabase('rssparrow-'+s.space)
 }
 function gesture(dx,dy){
  if(Math.abs(dx)<72||Math.abs(dx)<Math.abs(dy)*1.8)return ''
  return localStorage.getItem(dx>0?'rssparrow.right':'rssparrow.left')||(dx>0?'read':'star')
 }
 return {read,write,prefs,clear,usage,load,put,prune,gesture,bytes,size}
})()
