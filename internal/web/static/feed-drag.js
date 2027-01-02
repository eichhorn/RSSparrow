'use strict'

// Sort only sidebar indices. Article rows refer to positions in book.items.
// Unranked subscriptions follow the saved order, sorted by display name.
function orderedFeedIndices(folder,indices){
 const positions=new Map(state.feedOrder?.[folder]?.map((key,i)=>[key,i]))
 const rank=item=>positions.get(item.key)??positions.size
 return indices.sort((i,j)=>{
  const a=book.items[i],b=book.items[j]
  return rank(a)-rank(b)||a.name.localeCompare(b.name,state.lang)||a.key-b.key
 })
}

function orderedFeedKeys(folder){
 const indices=book.items.flatMap((f,i)=>member(f,folder)?[i]:[])
 return orderedFeedIndices(folder,indices).map(i=>book.items[i].key)
}

function pruneFeedOrder(){
 if(!state.feedOrder)return false
 const feeds=new Map(book.items.map(f=>[f.key,f]))
 let changed=false
 for(const [folder,keys] of Object.entries(state.feedOrder)){
  const kept=keys.filter(key=>feeds.has(key)&&member(feeds.get(key),folder))
  if(kept.length===keys.length)continue
  changed=true
  if(kept.length)state.feedOrder[folder]=kept
  else delete state.feedOrder[folder]
 }
 return changed
}

// Only called after a successful catalog edit. On merge, keep the target's
// existing positions and append any explicitly ordered source members.
function renameFeedOrder(from,name){
 const keys=state.feedOrder?.[from]
 if(!keys)return
 delete state.feedOrder[from]
 if(name){
  const to=groupID(name)
  state.feedOrder[to]=[...new Set([...(state.feedOrder[to]||[]),...keys])]
 }
}

function setFeedOrder(folder,keys){
 const owner=me,previous=state.feedOrder?.[folder]
 state.feedOrder??={}
 if(keys)state.feedOrder[folder]=keys
 else delete state.feedOrder[folder]
 draw()
 // The preferences queue reports errors. Revert only this attempted change
 // if the user hasn't moved the feed again in the meantime.
 save(true).catch(()=>{
  if(me!==owner||state.feedOrder?.[folder]!==keys)return
  if(previous)state.feedOrder[folder]=previous
  else delete state.feedOrder[folder]
  draw()
 })
}

function placeSidebarFeed(key,folder,placement){
 const keys=orderedFeedKeys(folder)
 const from=keys.indexOf(key),anchor=keys.indexOf(placement.key)
 if(from<0||anchor<0||from===anchor)return
 const to=anchor+(placement.after?1:0)-(from<anchor?1:0)
 if(to===from)return
 keys.splice(from,1)
 keys.splice(to,0,key)
 setFeedOrder(folder,keys)
 return true
}

function feedOrderMenu(target,id,add){
 const source=feedDragSource(target)
 const folder=source?.from||id
 const restoreFocus=()=>{
  const area=source?'.children':'.folder'
  $('nav '+area+'[data-drop-folder="'+folder+'"] [data-filter="'+id+'"]')?.focus()
 }
 if(source){
  const keys=orderedFeedKeys(folder),i=keys.indexOf(source.key)
  const move=step=>{
   moveSidebarFeed(source,folder,{key:keys[i+step],after:step>0})
   restoreFocus()
  }
  if(i>0)add('Nach oben','Move up',()=>move(-1))
  if(i>=0&&i<keys.length-1)add('Nach unten','Move down',()=>move(1))
 }
 if(state.feedOrder?.[folder])add('Feeds alphabetisch sortieren','Sort feeds alphabetically',()=>{
  setFeedOrder(folder)
  restoreFocus()
 })
}

// A source is one appearance of a subscription. When a feed has several
// folders, only the membership the reader picked up should change.
function feedDragSource(button){
 const from=button.closest('.children')?.dataset.dropFolder
 const item=book?.items.find(f=>f.id===button.dataset.filter)
 if(!me||!item?.key||!from||!member(item,from))return null
 return {owner:me,revision:book.revision,key:item.key,name:item.name,from,groups:[...item.groups]}
}

function feedMoveRequest(source,to){
 if(!source||source.owner!==me||book?.revision!==source.revision||to===source.from)return null
 const item=book.items.find(f=>f.key===source.key)
 if(!item||!member(item,source.from))return null
 const name=id=>id===loose?'':book.groups.find(g=>g.id===id)?.name
 const from=name(source.from),destination=name(to)
 if(from===undefined||destination===undefined)return null
 return {revision:source.revision,from,to:destination}
}

function unfileLabel(source){
 return source.groups.length>1?tr816('Aus allen Ordnern entfernen','Remove from all folders'):t(loose)
}

let feedMoving=false
async function moveSidebarFeed(source,to,placement){
 if(feedMoving||dialog.open||!source||source.owner!==me)return
 if(to===source.from){
  if(placement&&source.revision===book.revision)placeSidebarFeed(source.key,to,placement)
  return
 }
 const payload=feedMoveRequest(source,to)
 if(!payload)return notify(t('Bitte erneut laden'))
 feedMoving=true
 const nav=$('nav')
 nav.setAttribute('aria-busy','true')
 try{
  const result=await request('feeds/'+source.key+'/move','POST',payload)
  if(me!==source.owner)return
  if(!result.ok||!Array.isArray(result.groups)||!Number.isSafeInteger(result.revision))throw Error(t('Bitte erneut laden'))
  if(!dialog.open&&book.revision===source.revision){
   // Apply only the confirmed membership, preserving the open story and
   // article index. Keep the edit baseline in step for the next catalog save.
   const groups=result.groups.map(groupID)
   for(const catalog of [book,baseline]){
    catalog.items.find(f=>f.key===source.key).groups=[...groups]
    catalog.revision=result.revision
   }
   const pruned=pruneFeedOrder(),expand=state.closed.includes(to)
   if(expand)state.closed=state.closed.filter(id=>id!==to)
   if(!placement||!placeSidebarFeed(source.key,to,placement)){
    if(pruned||expand)save(true)
    draw()
   }
   // Only reload a view whose contents changed. Unfiled disappears when
   // its last subscription moves into a folder.
   const wasMember=filter===loose?!source.groups.length:source.groups.includes(filter)
   const isMember=filter===loose?!groups.length:groups.includes(filter)
   if(wasMember!==isMember){
    const next=filter===loose&&!active().some(f=>member(f,loose))?to:filter
    await select(next)
   }
  }
  if(me===source.owner)notify(source.name+' → '+(payload.to||t(loose)))
 }catch(err){
  if(me===source.owner){
   notify(err instanceof TypeError?t('Fehler beim Speichern'):err.message)
   if(!dialog.open&&err.message===t('Bitte erneut laden'))select(filter,true).catch(report)
  }
 }finally{
  nav.removeAttribute('aria-busy')
  feedMoving=false
 }
}

// Keyboard and touch use the same move semantics through the context menu.
function chooseFeedFolder(button){
 const source=feedDragSource(button)
 if(!source||feedMoving)return
 const options=book.groups.filter(g=>g.id!==source.from)
  .sort((a,b)=>a.name.localeCompare(b.name,state.lang))
  .map(g=>'<option value="'+esc(g.id)+'">'+esc(groupLabel(g))+'</option>')
 if(source.from!==loose)options.push('<option value="'+esc(loose)+'">'+esc(unfileLabel(source))+'</option>')
 if(!options.length)return
 modal(tr816('Feed verschieben','Move feed'),'<form class="manager" id="feedDestination">'+
  '<label>'+esc(source.name)+'<select required>'+options.join('')+'</select></label>'+
  '<div class="actions"><button type="button" data-do="dismiss">'+t('Abbrechen')+'</button>'+
  '<button class="selected" type="submit">'+t('Verschieben')+'</button></div></form>')
 const picker=$('#feedDestination select')
 picker.focus()
 picker.form.onsubmit=e=>{
  e.preventDefault()
  const to=picker.value
  dialog.close()
  moveSidebarFeed(source,to)
 }
}

// Delegate to the persistent nav. Its buttons are replaced on every redraw.
function installFeedDrag(nav){
 let source,origin,marked,extra
 const clearTarget=()=>{
  marked?.classList.remove('feedTarget','feedBefore','feedAfter')
  marked=null
 }
 const destination=e=>{
  const area=e.target.closest('[data-drop-folder]')
  if(!area)return
  const to=area.dataset.dropFolder,button=e.target.closest('.children button[draggable=true]')
  if(button){
   const item=book.items.find(f=>f.id===button.dataset.filter)
   if(!item||button===origin)return
   const rect=button.getBoundingClientRect()
   const after=e.clientY>=rect.top+rect.height/2
   return {to,mark:button,style:after?'feedAfter':'feedBefore',placement:{key:item.key,after}}
  }
  if(to===source.from)return
  const mark=area.classList.contains('children')?
   nav.querySelector('.folder[data-drop-folder="'+to+'"]'):area
  return {to,mark,style:'feedTarget'}
 }
 const finish=()=>{
  clearTarget()
  origin?.classList.remove('feedOrigin')
  extra?.remove()
  source=origin=extra=null
  nav.classList.remove('feedDragging')
 }
 nav.addEventListener('dragstart',e=>{
  const button=e.target.closest('.children button[draggable=true]')
  if(!button)return
  source=feedDragSource(button)
  if(!source||feedMoving||dialog.open||!e.dataTransfer){finish();e.preventDefault();return}
  origin=button
  button.addEventListener('dragend',finish,{once:true})
  // Never expose feed names, private feed URLs or identifiers outside the app.
  e.dataTransfer.effectAllowed='move'
  e.dataTransfer.setData('application/x-rssparrow-feed','move')
  nav.classList.add('feedDragging')
  origin.classList.add('feedOrigin')
  const unfiled=nav.querySelector('.folder[data-drop-folder="'+loose+'"]')
  if(source.from!==loose&&(!unfiled||source.groups.length>1)){
   extra=document.createElement('div')
   extra.className=unfiled?'feedDropHint':'feedUnfiled'
   extra.dataset.dropFolder=loose
   extra.textContent=unfileLabel(source)
   if(unfiled)unfiled.after(extra)
   else nav.append(extra)
  }
 })
 nav.addEventListener('dragover',e=>{
  if(!source)return
  const dest=destination(e)
  if(!dest){clearTarget();return}
  e.preventDefault()
  e.dataTransfer.dropEffect='move'
  if(marked!==dest.mark||!marked?.classList.contains(dest.style)){
   clearTarget()
   marked=dest.mark
   marked?.classList.add(dest.style)
  }
 })
 nav.addEventListener('dragleave',e=>{if(!nav.contains(e.relatedTarget))clearTarget()})
 nav.addEventListener('drop',e=>{
  if(!source)return
  e.preventDefault()
  const picked=source,dest=destination(e)
  finish()
  if(dest)moveSidebarFeed(picked,dest.to,dest.placement)
 })
}

installFeedDrag(document.querySelector('#app aside nav'))
