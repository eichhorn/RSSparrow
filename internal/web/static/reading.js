// Only explicit actions replace the last undo target.
let lastUndo,undoTimer,readingSession
const undoBar=document.createElement('div')
undoBar.id='undoBar';undoBar.hidden=true;undoBar.setAttribute('aria-live','polite');document.body.append(undoBar)
function forgetUndo(){lastUndo=null;undoBar.hidden=true;clearTimeout(undoTimer)}
function rememberUndo(operation,message,bulk=false){
 if(!operation)return
 lastUndo={operation,bulk,until:Date.now()+60000}
 const button=document.createElement('button');button.textContent=tr816('Rückgängig','Undo');button.onclick=undoLatest
 undoBar.replaceChildren(message,button);undoBar.hidden=false
 clearTimeout(undoTimer);undoTimer=setTimeout(()=>undoBar.hidden=true,10000)
}
async function undoLatest(){
 const op=lastUndo;forgetUndo()
 if(!op||Date.now()>op.until)return notify(tr816('Nichts rückgängig zu machen','Nothing to undo'))
 try{
  const {item,count,total}=await request('articles/undo','POST',{operation:op.operation})
  if(saved.items.length)refreshSearches()
  const a=item&&entries.find(e=>e.id===item.id)
  if(count&&a&&!op.bulk){
   const feed=book.items[a[0]]
   if(!a.archived&&!isLater21(a))feed.unread+=a.is_read-item.is_read;feed.stars+=item.starred-a.starred
   Object.assign(a,item);draw()
  }else await select(filter)
  notify(!count?tr816('Abgelaufen oder bereits geändert','Expired or already changed'):tr816('Rückgängig gemacht','Undone')+(op.bulk?' · '+count+'/'+total:''))
 }catch(err){notify(err.message)}
}
function positionIndicator(a){
 const value=Math.round(a.progress/100)
 return value>0&&value<100?'<span class="resumeDot" title="'+value+'%" aria-label="'+value+'%" style="--position:'+value+'%"></span>':''
}
function stopReading(){readingClock?.stop();readingClock=null;readingSession?.stop();readingSession=null;closeReaderMenu()}
async function beginReading(a){
 const reader=$('#reader'),session=readingSession={stop(){}}
 $('#articleMenu').onclick=e=>openReaderMenu(e.currentTarget)
 await renderArticle(a)
 if(readingSession!==session||!$('#duration'))return
 // The reader can open the menu before the full-text response arrives.
 // Reveal the item in place without moving keyboard focus.
 const details=readerPopup.querySelector('[data-text-details][hidden]')
 if(!readerPopup.hidden&&details&&hasTextDetails(a)){
  details.hidden=false
  readerPopup.style.top=Math.max(8,Math.min(readerPopup.offsetTop,innerHeight-readerPopup.offsetHeight-8))+'px'
 }
 wordStarts($('#reader .copy'));if(!preview71&&!readingClock)startClock(a)
 const full=$('#reader .fullArticle'),text=(full||$('#reader .copy p'))?.textContent||''
 const words=text.match(/\S+/gu)?.length||0
 if(words)$('#duration').textContent=' · '+Math.ceil(words/220)+tr816(' Min. Lesezeit',' min read')
 const mode=full?'full':'feed'
 a.positions??={}
 const saved=a.positions[mode]??={fraction:0,revision:0}
 let pending=false,busy=false,dirty=false,timer,failed=false,restoring=true,expected=0
 const range=()=>reader.scrollHeight-reader.clientHeight
 function restore(){
  if(!restoring||range()<=0)return
  reader.scrollTop=range()*saved.fraction/10000;expected=reader.scrollTop
  scheduleProgress()
 }
 const observer=new ResizeObserver(restore)
 observer.observe(reader);observer.observe(reader.querySelector('article'));restore()
 async function flush(){
  clearTimeout(timer)
  if(!dirty||failed)return
  if(busy){pending=true;return}
  busy=true;dirty=false
  try{
   const data=await request('articles/'+a.id+'/position','PATCH',{full:!!full,fraction:saved.fraction,revision:saved.revision})
   saved.revision=data.revision
  }catch(err){failed=true;if(session===readingSession)notify(tr816('Leseposition nicht gespeichert · ','Position not saved · ')+err.message)}
  finally{busy=false;if(pending){pending=false;flush()}}
 }
 function scroll(){
  if(range()<=0||reader.clientWidth===0||restoring&&Math.abs(reader.scrollTop-expected)<1)return
  restoring=false;observer.disconnect()
  saved.fraction=Math.max(0,Math.min(10000,Math.round(reader.scrollTop/range()*10000)))
  a.progress=Math.max(a.positions.feed?.fraction||0,a.positions.full?.fraction||0)
  dirty=true;clearTimeout(timer);timer=setTimeout(flush,500)
 }
 reader.addEventListener('scroll',scroll)
 session.flush=flush
 session.stop=()=>{observer.disconnect();reader.removeEventListener('scroll',scroll);flush()}
}
window.addEventListener('pagehide',()=>readingSession?.flush?.())
document.addEventListener('visibilitychange',()=>{if(document.hidden)readingSession?.flush?.()})

const readerPopup=document.createElement('div')
readerPopup.id='readerPopup';readerPopup.hidden=true;readerPopup.setAttribute('role','menu');document.body.append(readerPopup)
const menuTargets='.row[data-id],nav [data-filter],nav [data-folder],#articleMenu'
let menuOrigin,holdTimer,holdStart,heldUntil=0
function closeReaderMenu(refocus=false){
 readerPopup.hidden=true
 if(refocus)menuOrigin?.focus({preventScroll:true})
 menuOrigin=null
}
function keyboardContext(){
 const target=document.activeElement.closest(menuTargets)||$('#articleMenu')||$('.row.selected')
 if(target)openReaderMenu(target)
}
function openReaderMenu(target,x,y){
 if(dialog.open||!me||!target.isConnected)return
 const rect=target.getBoundingClientRect()
 menuOrigin=target;readerPopup.replaceChildren()
 function add(de,en,fn){
  const button=document.createElement('button');button.setAttribute('role','menuitem');button.textContent=tr816(de,en)
  button.onclick=async()=>{
   closeReaderMenu(true)
   if(!target.isConnected)return
   try{await fn()}catch(err){notify(err.message)}
  }
  readerPopup.append(button)
  return button
 }
 const d=target.dataset,id=d.filter||d.folder
 if(id){
  const index=book.items.findIndex(f=>f.id===id)
  const visit=()=>{clearSearch();return select(id)}
  add('Öffnen','Open',visit)
  if(index>=0){
   const all=feedVisit?.id===id&&feedVisit.all
   add(all?'Nur ungelesene Artikel':'Alle Artikel anzeigen',all?'Show unread only':'Show all articles',()=>{clearSearch();return select(id,false,!all)})
  }
  if(index>=0||id.startsWith('g'))add('Regel erstellen','Create rule',()=>rulesPage('new',index>=0?{feed:book.items[index].key}:{folder:decodeURIComponent(id.slice(1))}))
  if(index>=0||id==='Ungelesen')add('Noise Control','Noise Control',()=>noisePage())
  if(index>=0&&feedDragSource(target)&&book.groups.length)add('In Ordner verschieben …','Move to folder…',()=>chooseFeedFolder(target))
  feedOrderMenu(target,id,add)
  if(index>=0)add('Feed bearbeiten','Edit feed',()=>feedEditor(index))
  if(id.startsWith('g')&&id!==loose)add('Ordner bearbeiten','Edit folder',()=>groupEditor(id))
  add('Alle als gelesen markieren','Mark all as read',async()=>{await visit();if(filter===id)act('all')})
 }else{
  const i=d.id===undefined?current:Number(d.id),a=entries[i]
  if(!a)return
  add(a.archived?'Wiederherstellen':'Archivieren',a.archived?'Restore':'Archive',()=>file21(i,a.archived?'restore':'archive'))
  add(...laterLabels21(a),()=>toggleLater21(i))
  add(a.wake?'Termin ändern …':'Später lesen bis …',a.wake?'Edit return date …':'Read later until …',()=>snooze21(i))
  if(a.copies>1&&!a.archived)add('Gruppe archivieren','Archive group',()=>file21(i,'archive',{},true))
  if(a.event_group)add('Alle Quellen','All sources',()=>showCoverage(a.parentIndex??i))
  if(a.copy_group||a.event_group){
   if(a.copies>1)add('Gruppe als gelesen markieren','Mark group as read',()=>readCopies(i))
   add('Einzeln anzeigen','Show separately',()=>separateCopy(i,true))
  }
  if(a.separate)add('Wieder gruppieren','Group again',()=>separateCopy(i,false))
  if(i!==current)add('Artikel öffnen','Open article',()=>openEntry(i))
  add(a.is_read?'Als ungelesen markieren':'Als gelesen markieren',a.is_read?'Mark unread':'Mark read',()=>changeFlag(i,'read'))
  add(a.starred?'Favorit entfernen':'Als Favorit markieren',a.starred?'Unstar':'Star',()=>changeFlag(i,'star'))
  if(/^https?:\/\//i.test(a.url)){
   add('Original öffnen ↗','Open original ↗',()=>window.open(a.url,'_blank','noopener,noreferrer'))
   add('Link kopieren','Copy link',async()=>{await navigator.clipboard.writeText(a.url);notify(tr816('Link kopiert','Link copied'))})
   if(i===current){
    add('Teilen …','Share …',sharePage)
    add(excerpt(i)?'Volltext':'Feed-Text',excerpt(i)?'Full content':'Feed content',toggleContent)
    if(!excerpt(i)&&(articleRequest||hasTextDetails(a))){
     const details=add('Volltextdetails …','Full-text details…',()=>showTextDetails(a))
     details.dataset.textDetails=''
     details.setAttribute('aria-haspopup','dialog')
     details.hidden=!hasTextDetails(a)
    }
   }
  }
  if(!book.items[a[0]].is_virtual)add('Zum Feed','Show feed',()=>{clearSearch();return select(book.items[a[0]].id)})
  if(i===current)add('Zum Anfang','Back to top',()=>$('#reader').scrollTop=0)
 }
 readerPopup.hidden=false
 readerPopup.style.left=Math.max(8,Math.min(x??rect.left,innerWidth-readerPopup.offsetWidth-8))+'px'
 readerPopup.style.top=Math.max(8,Math.min(y??rect.bottom,innerHeight-readerPopup.offsetHeight-8))+'px'
 readerPopup.firstChild.focus({preventScroll:true})
}
document.addEventListener('contextmenu',e=>{
 const target=e.target.closest(menuTargets)
 if(!target||e.shiftKey||dialog.open)return
 e.preventDefault();clearTimeout(holdTimer);openReaderMenu(target,e.clientX,e.clientY)
})
document.addEventListener('pointerdown',e=>{
 if(!readerPopup.contains(e.target))closeReaderMenu()
 clearTimeout(holdTimer)
 const target=e.target.closest(menuTargets)
 if(e.pointerType!=='touch'||!target)return
 holdStart=e
 holdTimer=setTimeout(()=>{heldUntil=Date.now()+650;openReaderMenu(target,e.clientX,e.clientY)},520)
})
document.addEventListener('pointermove',e=>{if(holdStart&&Math.hypot(e.clientX-holdStart.clientX,e.clientY-holdStart.clientY)>9)clearTimeout(holdTimer)})
for(const type of ['pointerup','pointercancel'])document.addEventListener(type,()=>{clearTimeout(holdTimer);holdStart=null})
document.addEventListener('click',e=>{if(Date.now()<heldUntil&&e.target.closest(menuTargets)){e.preventDefault();e.stopImmediatePropagation()}},true)
window.addEventListener('resize',()=>closeReaderMenu())
for(const event of ['wheel','touchmove'])document.addEventListener(event,e=>{
 if(!readerPopup.hidden&&!readerPopup.contains(e.target))closeReaderMenu()
},{passive:true})
document.addEventListener('keydown',e=>{
 if(readerPopup.hidden){
  const target=e.target.closest?.(menuTargets)
  const menuKey=e.key==='ContextMenu'||binding('context')===keyText(e)||
   (binding('context')==='Shift+F10'&&e.shiftKey&&e.code==='F10'&&!e.altKey&&!e.ctrlKey&&!e.metaKey)
  if(me&&!dialog.open&&target&&menuKey){
   e.preventDefault();e.stopImmediatePropagation();openReaderMenu(target)
  }
  return
 }
 e.stopImmediatePropagation()
 if(e.key==='Escape'||e.key==='Tab'){e.preventDefault();closeReaderMenu(true);return}
 const items=[...readerPopup.children].filter(button=>!button.hidden),i=items.indexOf(document.activeElement)
 const next={ArrowDown:i+1,ArrowUp:i-1,Home:0,End:items.length-1}[e.key]
 if(Number.isInteger(next)){e.preventDefault();items[(next+items.length)%items.length].focus()}
},true)
