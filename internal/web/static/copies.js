'use strict'

function copyPreferences(){
 const tr=tr816
 return '<label class="settingRow">'+tr('Dubletten','Duplicates')+'<select id="copyMode">'+
  [['smart',tr('Gleiche und ähnliche','Exact and near matches')],['exact',tr('Nur gleiche','Exact matches only')],['off',tr('Alle einzeln anzeigen','Show all separately')]]
   .map(([k,name])=>'<option value="'+k+'" '+(state.copies===k?'selected':'')+'>'+name+'</option>').join('')+
  '</select></label>'+note(tr('Vergleicht Links und Feedtexte innerhalb von sieben Tagen. Zähler und Lesestatus gelten pro Original.','Compares links and feed text within seven days. Counts and read status refer to individual articles.'))
}
function bindCopies(){
 const mode=$('#copyMode')
 mode.onchange=async()=>{
  const previous=state.copies,owner=me
  mode.disabled=true
  try{
   clearTimeout(saveTimer);await chain
   if(me!==owner)return
   await request('me','PATCH',{...state,copies:mode.value})
   if(me!==owner)return
   state.copies=mode.value
   await select(filter)
  }catch(err){mode.value=previous||'smart';report(err)}
  finally{mode.disabled=false}
 }
}
function copyOrder(){
 visible=[]
 entries.forEach((a,i)=>{
  if(a.parentIndex!=null)return
  visible.push(i)
  if(a.expanded)visible.push(...a.children19)
  else if(entries[current]?.parentIndex===i)visible.push(current)
 })
}
function copyBar(i){
 const a=entries[i],tr=tr816
 if(a.separate)return '<button class="copyRestore" data-restore="'+i+'">'+tr('Wieder gruppieren','Group again')+'</button>'
 if(!(a.copies>1))return ''
 const label=a.approximate?tr('ähnliche Artikel','similar articles'):tr('identische Links oder Texte','matching links or texts')
 const expanded=!!a.expanded
 return '<div class="copyBar"><button data-copies="'+i+'" aria-expanded="'+expanded+'">'+icon(expanded?'up':'down')+
  (a.ai_group?tr('KI · ','AI · '):'')+(a.event_group?coverageLabel(a):'<span>'+a.copies+' '+label+'</span>')+'</button>'+
  (expanded?'<button data-readcopies="'+i+'" title="'+tr('Gruppe als gelesen markieren','Mark group as read')+'" aria-label="'+tr('Gruppe als gelesen markieren','Mark group as read')+'">'+icon('checks')+'</button>':'')+'</div>'
}
function copyMore(i){
 const a=entries[i],parent=entries[a.parentIndex??i]
 return parent?.expanded&&parent.moreCopies&&parent.children19.at(-1)===i?'<button class="copyRestore" data-nextcopies="'+a.parentIndex+'">'+tr816('Weitere Originale','More originals')+'</button>':''
}
function groupQuery(a){
 if(input.value.trim()!==appliedQuery)throw Error(t('Bitte erneut laden'))
 const q=query(filter)
 if(a.event_group)q.set('event',a.event_group)
 else q.set('copies',a.copy_group)
 return q
}
async function toggleCopies(i,more=false){
 const a=entries[i]
 if(!a||a.loadingCopies)return
 if(!more&&a.children19){
  a.expanded=!a.expanded
 }else{
  a.loadingCopies=true
  try{
   const q=groupQuery(a)
   if(more)q.set('before',a.moreCopies)
   const page=await articlePage(q)
   if(a!==entries[i])return
   rememberFeedRows(page)
   const known=new Set(entries.map(row=>row.id))
   a.children19??=[]
   for(const row of page.items){
    if(known.has(row.id))continue
    const n=book.items.findIndex(f=>f.key===row.feed)
    if(n<0)continue
    a.children19.push(entries.length)
    entries.push(Object.assign([n,esc(row.title),esc(row.summary)],row,{parentIndex:i}))
   }
   a.moreCopies=page.before
   a.expanded=true
   if(!a.children19.length&&!dialog.open){delete a.children19;a.expanded=false;return select(filter)}
  }finally{a.loadingCopies=false}
 }
 copyOrder();draw()
 $('[data-copies="'+i+'"]')?.focus({preventScroll:true})
}
async function separateCopy(i,separate){
 const a=entries[i]
 if(!a)return
 await request('articles/'+a.id+'/separate','PUT',{separate})
 if(a===entries[i])await select(filter)
}
async function readCopies(i){
 const a=entries[i],version=epoch,owner=me
 if(!a||!(a.copy_group||a.event_group))return
 if(!state.skipConfirm&&!confirm(tr816('Alle Originale dieser Gruppe in der aktuellen Ansicht als gelesen markieren?','Mark all copies in this view as read?')))return
 const q=groupQuery(a)
 q.set('through',a.watermark)
 const result=await writeRead(request('articles/read?'+q,'POST'))
 if(me!==owner)return
 if(result.count)rememberUndo(result.undo,result.count+' · '+t('Als gelesen markiert'),true)
 else notify(tr816('Keine ungelesenen Artikel','No unread articles'))
 if(saved.items.length)refreshSearches()
 if(version===epoch&&a===entries[i])await select(filter)
}
