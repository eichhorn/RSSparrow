'use strict'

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
async function moveSidebarFeed(source,to){
 if(feedMoving||dialog.open||!source||source.owner!==me||to===source.from)return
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
   if(state.closed.includes(to)){
    state.closed=state.closed.filter(id=>id!==to)
    save()
   }
   draw()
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
  marked?.classList.remove('feedTarget')
  marked=null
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
  const area=e.target.closest('[data-drop-folder]')
  if(!area||area.dataset.dropFolder===source.from){clearTarget();return}
  e.preventDefault()
  e.dataTransfer.dropEffect='move'
  const heading=area.classList.contains('children')?
   nav.querySelector('.folder[data-drop-folder="'+area.dataset.dropFolder+'"]'):area
  if(marked!==heading){
   clearTarget()
   marked=heading
   marked?.classList.add('feedTarget')
  }
 })
 nav.addEventListener('dragleave',e=>{if(!nav.contains(e.relatedTarget))clearTarget()})
 nav.addEventListener('drop',e=>{
  if(!source)return
  e.preventDefault()
  const picked=source,to=e.target.closest('[data-drop-folder]')?.dataset.dropFolder
  finish()
  if(to)moveSidebarFeed(picked,to)
 })
}

installFeedDrag(document.querySelector('#app aside nav'))
