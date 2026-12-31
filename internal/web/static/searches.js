'use strict'
let saved={items:[],unread:[],revision:0}, recentQueries=[], searchGeneration=0, appliedQuery='', activeSaved=''
const searchIcons=['search','star','clock','page','inbox','folder','gear','mail','lock','people']
const searchZone=()=>state.zone||Intl.DateTimeFormat().resolvedOptions().timeZone||'UTC'
const searchEndpoint=()=> 'searches?zone='+encodeURIComponent(searchZone())
const searchQuote=s=>JSON.stringify(s)
function clearSearch(){
 clearTimeout(searchTimer)
 activeSaved='';input.value='';$('#find').hidden=true
 $('#queryError').hidden=true;$('#suggestions').replaceChildren()
}
function resetSearches(){
 clearSearch();recentQueries=[];appliedQuery='';saved={items:[],unread:[],revision:0};searchGeneration++
}
async function refreshSearches(){
 const seq=++searchGeneration,owner=me,data=await request(searchEndpoint())
 if(seq!==searchGeneration||owner!==me||!me)return
 saved=data
 if(!book)return
 if(activeSaved&&!saved.items.some(x=>x.name===activeSaved)){activeSaved='';draw()}
 else drawSearches()
}
function drawSearches(){
 const modes=$('#modes40')
 modes.innerHTML=icon('spark')
 modes.title=tr816('Suchmodus · Klassisch oder intelligent','Search mode · Classic or smart')
 modes.setAttribute('aria-label',modes.title)
 modes.onclick=()=>search40()
 const de=tr816
 const edit=saved.items.find(x=>x.name===activeSaved)
 $('#querySave').textContent=edit?de('Bearbeiten','Edit'):de('Sichern','Save')
 $('#querySave').disabled=!edit&&!input.value.trim()
 $('#queryFilter').title=de('Filter hinzufügen','Add filter')
 $('#queryFilter').setAttribute('aria-label',$('#queryFilter').title)
 $('#queryFilter').innerHTML=icon('manage')
 $('nav .savedViews')?.remove()
 if(!saved.items.length)return
 const group=document.createElement('div')
 group.className='savedViews'
 group.innerHTML='<h3><span>'+de('Gespeichert','Saved Searches')+'</span><button>'+t('Verwalten')+'</button></h3>'
 group.querySelector('button').onclick=()=>manageQueries()
 saved.items.forEach((s,i)=>{
  const b=document.createElement('button')
  b.dataset.saved=i;b.title=s.query
  b.innerHTML=icon(searchIcons.includes(s.icon)?s.icon:'search')+'<span>'+esc(s.name)+'</span><small>'+(s.mode?'✦':Number(saved.unread[i])||'')+'</small>'
  b.onclick=()=>openSaved(s)
  b.oncontextmenu=e=>{e.preventDefault();editQuery(i)}
  if(s===edit&&s.query===input.value.trim()){
   b.className='selected';$('#heading').textContent=s.name
   $('nav [data-filter].selected')?.classList.remove('selected')
  }
  group.append(b)
 })
 $('nav h3').before(group)
}
function rememberQuery(){
 const q=input.value.trim()
 if(q&&q===appliedQuery)recentQueries=[q,...recentQueries.filter(x=>x!==q)].slice(0,6)
}
function openSaved(item){
 if(item.mode)return search40(item)
 clearSearch();activeSaved=item.name
 input.value=item.query;$('#find').hidden=false
 body.classList.remove('focus')
 return select('Alle Artikel')
}
function scopedQuery(){
 let scope=({archive:'is:archived',snoozed:'is:later','Ungelesen':'is:unread','Favoriten':'is:starred',updated:'is:updated',recent:'is:recent',[loose]:'is:unfiled'})[filter]
 if(/^f\d+$/.test(filter))scope='feed_id:'+filter.slice(1)
 if(filter.startsWith('g'))scope='folder:'+searchQuote(decodeURIComponent(filter.slice(1)))
 const q=input.value.trim()
 return scope?scope+' ('+q+')':q
}
async function storeQueries(items,revision){
 const owner=me
 await request(searchEndpoint(),'PUT',{revision,items})
 if(me!==owner)return false
 await refreshSearches()
 return me===owner
}
function manageQueries(){
 const {items,revision}=saved
 modal(tr816('Gespeicherte Suchen','Saved Searches'),'<div class="queryManager"></div><p class="problem" role="alert"></p>')
 items.forEach((s,i)=>{
  const row=document.createElement('div')
  row.innerHTML='<button>'+icon(searchIcons.includes(s.icon)?s.icon:'search')+'<span>'+esc(s.name)+'</span></button>'
  row.firstChild.onclick=()=>editQuery(i)
  for(const delta of [-1,1]){
   const b=document.createElement('button')
   b.innerHTML=icon(delta<0?'up':'down')
   b.title=delta<0?tr816('Nach oben','Move up'):tr816('Nach unten','Move down')
   b.disabled=!items[i+delta]
   b.onclick=async()=>{
    const next=items.slice();next.splice(i,1);next.splice(i+delta,0,s)
    if(await storeQueries(next,revision))manageQueries()
   }
   row.append(b)
  }
  $('.queryManager').append(row)
 })
}
function editQuery(i=-1,draft=null){
 const {items,revision}=saved,old=items[i],de=tr816
 clearTimeout(searchTimer)
 const smart=old?.mode?old:draft
 const q=draft?draft.query:old?(activeSaved===old.name?input.value:old.query):scopedQuery()
 if(!old&&items.length>=24)return notify(de('Maximal 24 Suchen','Limit of 24 searches'))
 modal(old?de('Suche bearbeiten','Edit search'):de('Suche speichern','Save search'),
 '<form id="queryEditor"><label>'+de('Name','Name')+'<input id="queryName" required maxlength="40"></label><label>'+de('Suchanfrage','Query')+'<input id="queryText" required maxlength="600"></label><div class="queryIcons"></div><p class="problem" role="alert"></p><div>'+
 (old?'<button type="button" id="queryDelete">'+de('Löschen','Delete')+'</button>':'')+'<button class="selected" type="submit">'+de('Speichern','Save')+'</button></div></form>')
 const ruleLink=document.createElement('button')
 ruleLink.type='button';ruleLink.id='queryRule';ruleLink.textContent=de('Als Regel verwenden','Use as rule')
 ruleLink.onclick=()=>rulesPage('new',{name:$('#queryName').value,query:$('#queryText').value})
 if(!smart)$('#queryEditor').append(ruleLink)
 $('#queryName').value=old?.name||''
 $('#queryText').value=q
 let chosen=old?.icon||'search'
 for(const k of searchIcons){
  const b=document.createElement('button')
  b.type='button';b.innerHTML=icon(k);b.title=k
  b.setAttribute('aria-pressed',String(k===chosen))
  b.onclick=()=>{$('.queryIcons [aria-pressed=true]').setAttribute('aria-pressed','false');chosen=k;b.setAttribute('aria-pressed','true')}
  $('.queryIcons').append(b)
 }
 $('#queryName').focus()
 if(old)$('#queryDelete').onclick=async()=>{
  if(!confirm(de('Gespeicherte Suche löschen?','Delete saved search?')))return
  const wasActive=activeSaved===old.name
  if(await storeQueries(items.filter(x=>x!==old),revision)){
   dialog.close()
   if(wasActive){clearSearch();await select('Alle Artikel')}
  }
 }
 $('#queryEditor').onsubmit=async e=>{
  e.preventDefault()
  const item={name:$('#queryName').value.trim(),query:$('#queryText').value.trim(),icon:chosen}
  if(smart)Object.assign(item,{mode:smart.mode,minimum:smart.minimum,natural:smart.natural})
  if(!item.name||!item.query||items.some(x=>x!==old&&x.name.toLowerCase()===item.name.toLowerCase())){
   $('.problem').textContent=de('Eindeutigen Namen und Anfrage eingeben.','Enter a unique name and a query.');return
  }
  const next=items.slice();next[old?i:items.length]=item
  if(await storeQueries(next,revision)){dialog.close();await openSaved(item)}
 }
}
function filterBuilder(){
 const de=tr816
 const fields=[
 ['is:',de('Status','Status'),[['unread',de('Ungelesen','Unread')],['read',de('Gelesen','Read')],['starred',de('Favoriten','Starred')],['updated',de('Aktualisiert','Updated')]]],
 ['feed_id:', 'Feed',book.items.map(f=>[f.key,f.name])],
 ['folder:',de('Ordner','Folder'),book.groups.map(g=>[searchQuote(g.name),g.name])],
 ['title:',de('Titel','Title'),'text'],['body:',de('Inhalt','Body'),'text'],
 ['after:',de('Ab','From'),'date'],['before:',de('Vor','Before'),'date'],
 ['published:>now-',de('Letzte','Last'),[['24h','24 h'],['7d',de('7 Tage','7 days')],['30d',de('30 Tage','30 days')]]],
 ['has:',de('Enthält','Contains'),[['image',de('Bild','Image')]]],
 ['reading-time:<',de('Kürzer als (Min.)','Shorter than (min)'),'number'],['reading-time:>',de('Länger als (Min.)','Longer than (min)'),'number']]
 modal(de('Filter hinzufügen','Add filter'),'<form id="queryBuilder"><div><select id="joinTerms" aria-label="Operator"><option>AND</option><option>OR</option><option>NOT</option></select><select id="fieldChoice" aria-label="Filter"></select></div><div id="fieldValue"></div><p>'+de('Für Wortgruppen Anführungszeichen verwenden. Beispiel','Use quotes for phrases. Example')+'<br><code>("Home Assistant" OR Zigbee) -beta</code></p><div><button class="selected">'+de('Anwenden','Apply')+'</button></div></form>')
 const choice=$('#fieldChoice')
 fields.forEach(([,name,values],i)=>{if(values.length)choice.add(new Option(name,i))})
 $('#joinTerms').options[1].disabled=!input.value.trim()
 choice.onchange=()=>{
  const values=fields[choice.value][2]
  const el=document.createElement(Array.isArray(values)?'select':'input')
  if(Array.isArray(values))for(const [v,label] of values)el.add(new Option(label,v))
  else{el.type=values;if(values==='number'){el.min=1;el.max=1440}}
  el.required=true;el.setAttribute('aria-label',fields[choice.value][1]);$('#fieldValue').replaceChildren(el)
 }
 choice.onchange()
 $('#queryBuilder').onsubmit=e=>{
  e.preventDefault()
  const el=$('#fieldValue').firstChild,v=el.value.trim()
  if(!v)return
  const term=fields[choice.value][0]+(el.type==='text'?searchQuote(v):v)
  const first=input.value.trim(),op=$('#joinTerms').value
  input.value=(first?'('+first+') '+(op==='OR'?'OR ':''):'')+(op==='NOT'?'-':'')+term
  dialog.close();input.focus();runQuery()
 }
}
function suggest(){
 const current=input.value,tail=current.split(/\s/).pop(),list=$('#suggestions')
 const options=current?['is:unread','is:starred','is:archived','is:later','is:updated','has:image','title:','body:','published:>now-1d','reading-time:<5',...book.groups.map(g=>'folder:'+searchQuote(g.name)),...book.items.map(f=>'feed:'+searchQuote(f.name))].filter(x=>tail&&x.startsWith(tail)&&x!==tail):recentQueries
 list.replaceChildren()
 for(const s of options.slice(0,6)){
  const b=document.createElement('button')
  b.textContent=s;b.onmousedown=e=>e.preventDefault()
  b.onclick=()=>{input.value=current.slice(0,current.length-tail.length)+s;input.focus();list.replaceChildren();if(!s.endsWith(':'))runQuery();else input.oninput()}
  list.append(b)
 }
}
async function runQuery(open=false){
 clearTimeout(searchTimer);$('#suggestions').replaceChildren()
 const value=input.value.trim(),owner=me,version=epoch+1
 await select(filter)
 if(epoch===version&&me===owner&&value===appliedQuery&&value===input.value.trim()){
  if(open){rememberQuery();if(visible.length)await openEntry(visible[0])}
 }
}
function highlightResults(){
 const terms=Array.from(appliedQuery.matchAll(/(?:^|[\s(])(?:(?:title|body|content):)?("[^"]+"|[^\s():]+)(?=$|[\s)])/gu),m=>m[1].replaceAll('"','')).filter(x=>!/^(-|AND$|OR$|NOT$)/.test(x)&&x)
 if(!terms.length)return
 const re=new RegExp('('+terms.map(x=>x.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')).join('|')+')','ig')
 for(const el of document.querySelectorAll('#rows .row b,#rows .summary')){
  const parts=el.textContent.split(re)
  if(parts.length>1)el.replaceChildren(...parts.map((s,i)=>{if(!(i%2))return s;const mark=document.createElement('mark');mark.textContent=s;return mark}))
 }
}
function setupSearch(){
 $('#queryFilter').onclick=filterBuilder
 $('#querySave').onclick=()=>editQuery(saved.items.findIndex(x=>x.name===activeSaved))
 input.onfocus=suggest
 input.onblur=e=>{if(!e.relatedTarget?.closest('#suggestions'))$('#suggestions').replaceChildren()}
 $('#suggestions').onfocusout=e=>{if(!e.relatedTarget?.closest('#suggestions')&&e.relatedTarget!==input)$('#suggestions').replaceChildren()}
 input.oninput=()=>{
  clearTimeout(searchTimer);epoch++;selection++;suggest()
  $('#querySave').disabled=!activeSaved&&!input.value.trim()
  $('[data-do=all]').disabled=true
  searchTimer=setTimeout(()=>select(filter),260)
 }
}
