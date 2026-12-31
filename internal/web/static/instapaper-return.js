'use strict'
// OAuth returns through a top-level GET. The same-site POST below carries
// the existing Strict session. Never cache or display any grant data.
;(async()=>{
 const q=new URLSearchParams(location.search)
 const home=location.pathname.replace(/\/api\/v1\/instapaper\/callback$/,'')||'/'
 const payload={}
 let valid=true
 for(const key of ['state','code','error']){
  const values=q.getAll(key)
  if(values.length>1)valid=false
  payload[key]=values[0]||''
 }
 history.replaceState(null,'',location.pathname)
 let result='failed'
 try{
  if(valid && payload.state){
   const response=await fetch('/api/v1/instapaper/finish',{
    method:'POST',credentials:'same-origin',cache:'no-store',redirect:'error',
    headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)
   })
   if(response.status===401)result='expired'
   else if(response.ok){
    const data=await response.json()
    if(['connected','denied','expired'].includes(data.result))result=data.result
   }
  }
 }catch{}
 location.replace(home+'#instapaper='+result)
})()
