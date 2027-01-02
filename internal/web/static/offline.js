const folders=document.querySelector("#folders")
const lib=library54,main=document.querySelector('main'),search=document.querySelector('input'),source=document.querySelector('#sources'),scope=document.querySelector('#scope')
let urls=[],snapshot
function renderShelf(){
 urls.forEach(url=>URL.revokeObjectURL(url));urls=[]
 const data=lib.read()||{items:[]},en=data.lang!=='de',l=(de,eng)=>en?eng:de
 document.documentElement.lang=en?'en':'de'
 snapshot=JSON.stringify(lib.read())
 main.replaceChildren()
 const rows=data.items
 function status(){
  const n=rows.filter(i=>i.after).length
  document.querySelector('header small').textContent=rows.length+l(' Artikel',' stories')+(n?' · ↻ '+n+l(' ausstehend',' pending'):'')
 }
 status()
 search.placeholder=l('Gespeicherte Artikel durchsuchen','Search saved stories')
 search.setAttribute('aria-label',search.placeholder)
 function options(el,list){
  const old=el.value
  el.replaceChildren(...list.map(([id,text])=>new Option(text,id)))
  if([...el.options].some(o=>o.value===old))el.value=old
  el.setAttribute('aria-label',list[0][1])
 }
 options(folders,[['',l('Alle Ordner','All folders')],...[...new Set(rows.flatMap(r=>r.folders||[]))].sort().map(v=>[v,v])])
 options(source,[['',l('Alle Quellen','All sources')],...new Map(rows.filter(r=>r.feed).map(r=>[r.feed,r.source]))])
 options(scope,[['',l('Alle Artikel','All stories')],['unread',l('Ungelesen','Unread')],['star','★ '+l('Favoriten','Starred')],['pending',l('Ausstehend','Pending')]])
 for(const item of rows){
  const flags=()=>item.after||item.before||[]
  if(folders.value&&!item.folders?.includes(folders.value)||source.value&&String(item.feed)!==source.value||scope.value==='unread'&&flags()[0]||scope.value==='star'&&!flags()[1]||scope.value==='pending'&&!item.after)continue
  if(!(item.title+' '+(item.source||'')).toLowerCase().includes(search.value.trim().toLowerCase()))continue
  const el=tag=>document.createElement(tag),row=el('details'),head=el('summary'),text=el('article'),actions=el('div'),remove=el('button')
  actions.className='actions'
  row.append(head,actions,text)
  const buttons=[]
  function paint(){
   const meta=el('small')
   meta.textContent=[item.source,item.published?new Date(item.published*1000).toLocaleDateString(document.documentElement.lang):'',flags()[0]?'':l('Ungelesen','Unread')].filter(Boolean).join(' · ')
   head.replaceChildren(meta,(item.conflict?'⚠ ':item.after?'↻ ':'')+(flags()[1]?'★ ':'')+item.title)
   buttons.forEach((b,i)=>b.setAttribute('aria-pressed',flags()[i]))
   status()
  }
  row.ontoggle=async()=>{
   if(!row.open||text.childNodes.length)return
   try{
    const body=await lib.load(data,item)
    if(!row.isConnected)return
    if(!body)throw Error()
    if(body.image){
     const img=el('img');img.alt='';img.src=URL.createObjectURL(body.image);urls.push(img.src);text.append(img)
    }
    text.append(body.text)
    for(const blob of body.media||[]){
     const img=el('img');img.alt='';img.src=URL.createObjectURL(blob);urls.push(img.src);text.append(img)
    }
   }catch{text.textContent=l('Bitte erneut synchronisieren.','Please sync again.')}
  }
  function save(){
   try{lib.write(data);snapshot=JSON.stringify(data);paint()}catch{renderShelf()}
  }
  if(item.before){
   for(const [i,name] of [l('Gelesen','Read'),l('Favorit','Starred')].entries()){
    const b=el('button');buttons.push(b);actions.append(b);b.textContent=name
    b.onclick=()=>{
     if(snapshot!==JSON.stringify(lib.read()))return renderShelf()
     const next=[...flags()];next[i]=!next[i]
     if(next.every((v,n)=>v===item.before[n]))delete item.after
     else item.after=next
     delete item.conflict;save()
    }
   }
   let start
   head.ontouchstart=e=>{start=e.touches.length===1?e.touches[0]:null}
   head.ontouchend=e=>{
    if(!start)return
    const p=e.changedTouches[0],action=lib.gesture(p.clientX-start.clientX,p.clientY-start.clientY)
    if(['read','star'].includes(action)){e.preventDefault();buttons[Number(action==='star')].click()}
   }
  }
  if(item.conflict)actions.append(item.conflict==='missing'?l('Artikel nicht mehr verfügbar.','Article removed.'):l('Konflikt. Im Reader erneut speichern.','Conflict. Save again online.'))
  remove.textContent=l('Entfernen','Remove')
  remove.onclick=()=>{
   if(snapshot!==JSON.stringify(lib.read()))return renderShelf()
   if(item.after&&!confirm(l('Änderung verwerfen?','Discard edit?')))return
   data.items=rows.filter(i=>i!==item);save();renderShelf()
   if(data.space)lib.prune(data).catch(()=>{})
  }
  actions.append(remove);paint();main.append(row)
 }
 if(!main.children.length)main.textContent=l('Keine passenden Artikel.','No matching stories.')
}
folders.onchange=search.oninput=source.onchange=scope.onchange=renderShelf
window.addEventListener('storage',e=>{if(!e.key||e.key==='rssparrow.shelf')renderShelf()})
window.addEventListener('pageshow',renderShelf)
window.addEventListener('online',()=>{if(lib.read()?.items.some(i=>i.after&&!i.conflict))location.replace('/')})
renderShelf()
