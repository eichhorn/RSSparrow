Object.assign(english,{
 'Abonnements':'Subscriptions','Verwalten':'Manage','Neuer Ordner':'New folder','Ohne Ordner':'Unfiled',
 'Ordner bearbeiten':'Edit folder','Feed bearbeiten':'Edit feed','Speichern':'Save','Name':'Name','Löschen':'Delete',
 'Suchen …':'Search …','Stumm':'Muted','Stummschalten':'Mute','Aktivieren':'Unmute','Abbestellen':'Unsubscribe',
 'Verschieben':'Move','Auswahl':'Selection','Alle auswählen':'Select all','Zurück':'Back','Weiter':'Continue',
 'Ordner löschen?':'Delete folder?','Die Abos bleiben erhalten.':'Subscriptions will be kept.',
 'Ordner zusammenführen?':'Merge folders?','Der Zielordner existiert bereits.':'The destination folder already exists.',
 'Name fehlt':'A name is required','Ordner fehlt':'Folder missing','Dieser Ordner existiert bereits.':'That folder already exists.',
 'Diese Feed-URL ist schon abonniert.':'This feed URL is already subscribed.',
 'Bitte eine gültige Feed-URL eingeben.':'Enter a valid feed URL.',
 'Abo entfernen?':'Unsubscribe?','Die ausgewählten Abos und ihre Artikel verschwinden aus dem Reader.':'Selected subscriptions and their articles will disappear from the reader.',
 'Nur lokal. Neue Abos zeigen einen Beispielartikel.':'Local only. New subscriptions show a sample article.',
 'Mehrere Ordner möglich':'Select one or more folders','Optional':'Optional',
 'Stumme Feeds erscheinen nur im eigenen Feed und in den Favoriten.':'Muted feeds appear only in their individual feed and in Starred.',
 'Ungültige OPML-Datei.':'Invalid OPML file.','Datei zu groß.':'File too large.',
 'Keine Abonnements gefunden.':'No subscriptions found.','OPML importieren':'Import OPML','OPML exportieren':'Export OPML',
 'Datei auswählen oder hier ablegen':'Choose a file or drop it here','Import prüfen':'Review import','Importieren':'Import',
 'Neue Abos':'New subscriptions','Bereits abonniert':'Already subscribed','Wiederholte URLs':'Repeated URLs',
 'Übersprungen':'Skipped','Bestehende Namen bleiben erhalten. Ordner werden ergänzt.':'Existing names are kept. Folder memberships are added.',
 'Unterordner werden als Pfade übernommen.':'Nested folders become path labels.',
 'Demo-Abos einschließen (Beispiel-URLs)':'Include demo subscriptions (example URLs)',
 'Der Export enthält vollständige Feed-URLs. Datei vertraulich behandeln.':'The export includes complete feed URLs. Keep this file private.',
 'Alte Abos ohne vollständige URL werden ausgelassen.':'Legacy subscriptions without a full URL are omitted.',
 'Lokal gespeichert':'Saved locally','Nur für diese Sitzung gespeichert':'Saved for this session only',
 'Verschieben ersetzt alle bisherigen Ordnerzuordnungen.':'Moving replaces all existing folder memberships.',
 'Bisher wurde nur die Domain gespeichert. Bitte die vollständige Feed-URL ergänzen.':'Only the domain was stored. Enter the complete feed URL.',
 'Echte Abos':'Non-demo subscriptions','Keine Treffer':'No results','Sortieren':'Sort','Alle Ordner':'All folders',
 'Dieser Name ist reserviert.':'This name is reserved.'
})
const esc=escapeText
function button(label,command,cls=''){
 return '<button type="button" class="'+cls+'" data-action="'+command+'">'+esc(t(label))+'</button>'
}
function panel(title,html,handlers={},tab){
 const current=tab||(dialog.open && dialog.querySelector('.settingsNav .selected')?.dataset.tab)
 const content='<div class="manager">'+html+'<p class="problem" role="alert"></p></div>'
 if(current==='subs'||current==='files')settingsFrame(current,content,tab?'':t(title))
 else {modal(t(title),content);dialog.classList.add('wide')}
 dialog.scrollTop=0
 dialog.querySelectorAll('[data-action]').forEach(b=>b.onclick=e=>{
  e.stopPropagation()
  handlers[b.dataset.action]?.(b)
 })
}
function problem(message){$('.problem').textContent=message}
function confirmChange(title,description,back,apply){
 panel(title,'<p>'+esc(description)+'</p><div class="actions">'+button('Abbrechen','back')+button('Bestätigen','apply','selected')+'</div>',{back,apply})
}
function choices(value){
 return book.groups.map(g=>'<option value="'+esc(g.id)+'" '+(g.id===value?'selected':'')+'>'+esc(groupLabel(g))+'</option>').join('')
}
function manage(tab='subs'){
 const tabs={subs:'Abonnements',groups:'Ordner'}
 const actions={subs:()=>manage(),groups:()=>manage('groups'),files:()=>manage('files'),add:()=>feedEditor(-1,true),create:()=>groupEditor()}
 let html=tab==='files'?'':'<div class="tabs">'+Object.entries(tabs).map(([id,label])=>button(label,id,tab===id?'selected':'')).join('')+'</div>'
 if(tab==='groups'){
  html+=button('Neuer Ordner','create','selected')
  const sizes=new Map()
  for(const item of active())for(const id of item.groups)sizes.set(id,(sizes.get(id)||0)+1)
  book.groups.forEach((g,i)=>{
   html+='<button type="button" class="record" data-action="g'+i+'">'+folderSign(state.folderIcons?.[g.id])+'<span>'+esc(groupLabel(g))+'</span><small>'+(sizes.get(g.id)||0)+'</small>'+icon('left')+'</button>'
   actions['g'+i]=()=>groupEditor(g.id)
  })
 }else if(tab==='files'){
  const real=active().filter(r=>!r.demo&&r.url).length
  html+='<h3>'+t('OPML importieren')+'</h3><label id="drop">'+t('Datei auswählen oder hier ablegen')+'<small>OPML · XML · UTF-8 · 2 MB</small><input type="file" id="file" accept=".opml,.xml,text/xml,application/xml"></label><p>'+t('Unterordner werden als Pfade übernommen.')+'</p><h3>'+t('OPML exportieren')+'</h3><p>'+real+' '+t('Abonnements')+'</p><p>'+t('Der Export enthält vollständige Feed-URLs. Datei vertraulich behandeln.')+'</p>'+(active().some(r=>!r.url)?'<p>'+t('Alte Abos ohne vollständige URL werden ausgelassen.')+'</p>':'')+button('OPML exportieren','export','selected')
  actions.export=downloadOPML
 }else{
  html+='<div class="tools"><input type="search" id="query" aria-label="'+t('Suche')+'" placeholder="'+t('Suchen …')+'">'+button('Feed hinzufügen','add','selected')+'</div><div class="tools"><select id="scope" aria-label="'+t('Ordner')+'"><option value="">'+t('Alle Ordner')+'</option><option value="loose">'+t(loose)+'</option>'+choices()+'</select><select id="sort" aria-label="'+t('Sortieren')+'"><option>'+t('Name')+'</option><option>'+t('Ordner')+'</option></select></div>'+healthFilter()+'<div id="bulk"></div><div id="records"></div>'
 }
 panel('Verwalten',html,actions,tab==='files'?'files':'subs')
 if(tab==='subs')listSubscriptions()
 if(tab==='files')setupFile()
}
function listSubscriptions(){
 const query=$('#query'),scope=$('#scope'),sort=$('#sort'),list=$('#records'),bulk=$('#bulk')
 const health=$('#healthFilter')
 let metrics={}
 function render(){
  const q=query.value.toLowerCase().trim()
  const groups=new Map(book.groups.map(g=>[g.id,groupLabel(g)]))
  const labels=r=>r.groups.map(id=>groups.get(id)).join(', ')||t(loose)
  const indices=book.items.map((r,i)=>i).filter(i=>{
   const r=book.items[i]
   return !r.removed&&!r.is_virtual&&(!health.value||metrics[r.key]?.state===health.value)&&(!scope.value||member(r,scope.value==='loose'?loose:scope.value))&&[r.name,r.url,labels(r)].join(' ').toLowerCase().includes(q)
  })
  const sortKeys=new Map(indices.map(i=>[i,(sort.selectedIndex?labels(book.items[i]):'')+book.items[i].name]))
  const order=i=>sortKeys.get(i)
  indices.sort((a,b)=>order(a).localeCompare(order(b),state.lang))
  list.innerHTML=indices.map(i=>{
   const r=book.items[i]
   return '<div class="line"><input type="checkbox" aria-label="'+esc(r.name)+'" value="'+i+'"><button class="record" data-edit="'+i+'">'+badge(i)+'<span>'+esc(r.name)+'<small>'+esc(labels(r))+'</small><small data-health-row="'+r.key+'">'+healthSummary(metrics[r.key])+'</small></span>'+(r.demo?'<small>Demo</small>':'')+(r.muted?'<small>'+t('Stumm')+'</small>':'')+'<span class="feedTrend" data-history="'+r.key+'"></span>'+icon('left')+'</button></div>'
  }).join('')||'<p>'+t('Keine Treffer')+'</p>'
  loadTrends()
  list.querySelectorAll('[data-edit]').forEach(b=>b.onclick=()=>feedEditor(+b.dataset.edit,true))
  function update(){
   const selected=Array.from(list.querySelectorAll('input:checked'),el=>+el.value)
   bulk.innerHTML='<label><input id="every" aria-label="'+t('Alle auswählen')+'" type="checkbox"> '+selected.length+' / '+indices.length+'</label>'+(selected.length?button('Verschieben','move')+button('Stummschalten','mute')+button('Aktivieren','unmute')+button('Abbestellen','remove','danger'):'')
   const every=$('#every')
   every.checked=!!indices.length&&selected.length===indices.length
   every.indeterminate=!!selected.length&&!every.checked
   every.onchange=()=>{list.querySelectorAll('input').forEach(el=>el.checked=every.checked);update()}
   bulk.querySelectorAll('button').forEach(b=>b.onclick=()=>{
    const action=b.dataset.action
    if(action==='remove')return unsubscribe(selected)
    if(action==='move')return panel(t('Verschieben')+' · '+selected.length,'<select id="destination"><option value="">'+t(loose)+'</option>'+choices()+'</select><p>'+t('Verschieben ersetzt alle bisherigen Ordnerzuordnungen.')+'</p><div class="actions">'+button('Abbrechen','cancel')+button('Verschieben','ok','selected')+'</div>',{cancel:()=>manage(),ok:()=>{updateMany(selected,'move',$('#destination').value);done(filter,'subs')}})
    updateMany(selected,action);done(filter,'subs')
   })
  }
  list.onchange=update;update()
 }
 query.oninput=scope.onchange=sort.onchange=health.onchange=render
 request('health/feeds').then(data=>{
  if(!list.isConnected)return
  metrics=data
  health.disabled=false
  for(const node of list.querySelectorAll('[data-health-row]'))node.innerHTML=healthSummary(metrics[node.dataset.healthRow])
 }).catch(()=>{if(list.isConnected)problem(t('Abruf fehlgeschlagen'))})
 render()
}
function unsubscribe(indices){
 confirmChange('Abo entfernen?',indices.length+' · '+tr816('Die ausgewählten Abos und alle zugehörigen Artikel inklusive archivierter und für später gespeicherter Artikel werden gelöscht.','The selected subscriptions and all their articles, including archived articles and those saved for later, will be deleted.'),()=>manage(),()=>{updateMany(indices,'unsubscribe');done(filter,'subs')})
}
function cleanupOptions(mode='off'){
 const l=tr816
 const choices=[['off',l('Aus','Off')],['ads',l('Werbeblöcke','Ad blocks')],['labels',l('Werbeblöcke und Hinweise','Ad blocks and labels')]]
 return '<label>'+l('Bisherige Volltextbereinigung','Legacy full-text cleanup')+'<select id="cleanupMode" aria-describedby="cleanupHint">'+choices.map(([value,label])=>'<option value="'+value+'" '+(value===mode?'selected':'')+'>'+label+'</option>').join('')+'</select></label><p id="cleanupHint">'+l('Entfernt markierte Werbeblöcke und optional einzelne Hinweise wie „Anzeige“. Nur in der Volltextansicht.','Removes marked ad blocks and optionally standalone labels like “Advertisement”. Only in full-text view.')+'</p>'
}
function feedEditor(i=-1,fromManager=false){
 const r=book.items[i],selected=r?.groups??[filter]
 const cancel=()=>fromManager?manage():dialog.close()
 panel(r?'Feed bearbeiten':'Feed hinzufügen','<form id="editFeed">'+(r?'<span data-detail data-history="'+r.key+'"></span>'+unavailable(r):'')+'<label>'+t('Website oder Feed-URL')+'<input type="text" inputmode="url" autocapitalize="none" spellcheck="false" required id="url" value="'+esc(r?.url||'')+'" placeholder="example.org" autocomplete="off"></label><div id="feedChoices" aria-live="polite"></div><label>'+t('Name')+'<input id="feedName" placeholder="'+t('Optional')+'" value="'+esc(r?.name||'')+'"></label><label>'+tr816('Feed-Symbol','Feed icon')+'<input type="file" id="artFile" accept="image/png,image/svg+xml,image/webp"></label>'+(r?.artwork?'<label>'+t('Zurücksetzen')+'<input id="clearArt" type="checkbox"></label>':'')+'<p>'+(r?'<button type="button" id="openHealth">'+tr816('Feed-Diagnose','Feed health')+'</button><button type="button" id="openAccess">'+tr816("Bezahlschranke & Abo","Paywall & subscription")+'</button><button type="button" id="feedVersions">'+t('Artikelverlauf')+'</button><button type="button" id="openConsent">'+t('Volltext-Cookies')+' …</button><button type="button" id="refresh">↻ '+t('Aktualisieren')+'</button>':'')+'</p>'+fields73(r?.ad_override||'inherit',true)+(r?.cleanup&&r.cleanup!=='off'?cleanupOptions(r.cleanup):'')+'<fieldset><legend>'+t('Ordner')+' · '+t('Mehrere Ordner möglich')+'</legend>'+book.groups.map(g=>'<label><input type="checkbox" value="'+esc(g.id)+'" '+(selected.includes(g.id)?'checked':'')+'>'+esc(groupLabel(g))+'</label>').join('')+'</fieldset><input id="newGroup" placeholder="+ '+t('Neuer Ordner')+'"><label>'+t('Stumm')+'<input type="checkbox" id="muted" '+(r?.muted?'checked':'')+'></label><label>'+tr816('Priorität','Priority')+prioritySelect22('priority22',r?.priority)+'</label><p>'+t('Stumme Feeds erscheinen nur im eigenen Feed und in den Favoriten.')+'</p><div class="actions">'+(r?button('Abbestellen','remove','danger'):'')+button('Abbrechen','cancel')+'<button type="submit" class="selected">'+t(r?'Speichern':'Hinzufügen')+'</button></div></form>',{cancel,remove:()=>unsubscribe([i])})
 loadTrends()
 if(r){
  $('#refresh').disabled=!!r.paused
  $('#openHealth').onclick=()=>healthPanel(r,()=>feedEditor(i,fromManager))
 }
 if(r)$('#openAccess').onclick=()=>accessPanel(r,()=>feedEditor(i,fromManager))
 if(r)$('#feedVersions').onclick=()=>versionPage(r.key)
 $('#url').oninput=()=>{problem('');$('#feedChoices').replaceChildren()}
 bind73()
 $('#editFeed').onsubmit=async e=>{
  e.preventDefault()
  const groups=Array.from(dialog.querySelectorAll('fieldset input:checked'),el=>el.value)
  const newName=clean($('#newGroup').value)
  try{
   const artwork=await readArtwork()
   const inputURL=feedInputAddress($('#url').value)
   if(!inputURL)throw Error(tr816('Bitte eine gültige Domain oder Feed-URL eingeben.','Enter a valid domain or feed URL.'))
   const item=upsert({name:$('#feedName').value,url:inputURL,groups,muted:$('#muted').checked},i)
   item.priority=$('#priority22').value
   item.ad_override=value73()
   item.cleanup=item.ad_override==='inherit'?($('#cleanupMode')?.value||'off'):'off'

   if(artwork!==undefined)item.iconUpload=artwork
   if(!clean($('#feedName').value))item.name=''
   if(newName)item.groups=[...new Set([...groups,ensureGroup(newName)])]
   state.closed=state.closed.filter(k=>!item.groups.includes(k)&&k!==loose)
   const submit=e.target.querySelector('[type=submit]'),label=submit.textContent
   problem('');submit.textContent=t('Feed wird geprüft …');submit.disabled=true
   try{await done(fromManager?filter:item.id,fromManager?'subs':null)}finally{submit.textContent=label;submit.disabled=false}
  }catch(err){problem(err.message)}
 }
 if(r)$('#openConsent').onclick=()=>consentPanel(i,()=>feedEditor(i,fromManager))
 if(r)$('#refresh').onclick=async()=>{await request('feeds/'+r.key+'/refresh','POST');dialog.close();notify(t('Abruf vorgemerkt'))}
 if(!r)bindFeedSources($('#editFeed'),cancel)
 $('#url').focus()
}
function groupEditor(id){
 const g=book.groups.find(g=>g.id===id)
 const back=()=>manage('groups')
 const change=name=>{
  const sign=$('#signs')?.dataset.value??state.folderIcons?.[id]
  const target=changeGroup(id,name)
  done(filter===id?target:filter,'groups',()=>{
   renameFeedOrder(id,name)
   commitSign(id,name,sign)
  })
 }
 panel(g?'Ordner bearbeiten':'Neuer Ordner','<form id="editGroup"><section id="signs"></section><label>'+t('Name')+'<input id="groupName" required value="'+esc(g?.name||'')+'"></label><div class="actions">'+(g?button('Löschen','delete','danger'):'')+button('Abbrechen','cancel')+'<button class="selected">'+t('Speichern')+'</button></div></form>',{cancel:back,delete:()=>confirmChange('Ordner löschen?',t('Die Abos bleiben erhalten.'),back,()=>change(null))})
 pickSign(g)
 $('#editGroup').onsubmit=e=>{
  e.preventDefault()
  const name=clean($('#groupName').value)
  if(!name)return problem(t('Name fehlt'))
  if(book.groups.some(other=>other!==g&&other.name===name)){
   if(!g)return problem(t('Dieser Ordner existiert bereits.'))
   return confirmChange('Ordner zusammenführen?',t('Der Zielordner existiert bereits.'),back,()=>change(name))
  }
  if(g)change(name)
  else{const sign=$('#signs').dataset.value;ensureGroup(name);done(filter,'groups',()=>commitSign(null,name,sign))}
 }
 $('#groupName').focus()
}
function setupFile(){
 const drop=$('#drop')
 async function load(file){
  if(!file)return
  try{
   if(file.size>2000000)throw Error(t('Datei zu groß.'))
   const xml=new TextDecoder('utf-8',{fatal:true}).decode(await file.arrayBuffer())
   if(!dialog.open||drop!==$('#drop'))return
   const plan=parseOPML(xml)
   const counts=[['Neue Abos',plan.rows.length-plan.existing],['Bereits abonniert',plan.existing],['Ordner',plan.groups.length],['Wiederholte URLs',plan.repeated],['Übersprungen',plan.skipped]]
   panel('Import prüfen','<p>'+esc(file.name)+'</p>'+counts.map(([label,count])=>'<label>'+t(label)+'<b>'+count+'</b></label>').join('')+'<div id="preview">'+plan.rows.slice(0,40).map(r=>'<p>'+esc(r.name)+'<small>'+esc(r.groups.join(', ')||t(loose))+'</small></p>').join('')+(plan.rows.length>40?'…':'')+'</div><p>'+t('Bestehende Namen bleiben erhalten. Ordner werden ergänzt.')+'</p><div class="actions">'+button('Abbrechen','cancel')+button('Importieren','ok','selected')+'</div>',{cancel:()=>manage('files'),ok:()=>{applyOPML(plan);done(filter,'subs')}})
  }catch(err){if(drop===$('#drop'))problem(err instanceof TypeError?t('Ungültige OPML-Datei.'):err.message)}
 }
 $('#file').onchange=e=>{load(e.target.files[0]);e.target.value=''}
 drop.ondragover=e=>{e.preventDefault();drop.classList.add('selected')}
 drop.ondragleave=()=>drop.classList.remove('selected')
 drop.ondrop=e=>{e.preventDefault();drop.classList.remove('selected');load(e.dataTransfer.files[0])}
}
function downloadOPML(){location.assign('/api/v1/opml')}

function showFeedChoices(choices){
 const list=$('#feedChoices')
 list.replaceChildren()
 const heading=document.createElement('strong')
 heading.textContent=tr816('Feed auswählen und anschließend bestätigen','Choose a feed, then confirm')
 list.append(heading)
 for(const choice of choices){
  const button=document.createElement('button'),detail=document.createElement('small')
  button.type='button'
  button.textContent=(choice.title||new URL(choice.url).hostname)+' · '+choice.count+' '+tr816('Artikel',choice.count===1?'article':'articles')
  detail.textContent=choice.url
  button.append(detail)
  button.onclick=()=>{
   $('#url').value=choice.url
   list.replaceChildren()
   $('#editFeed [type=submit]').focus()
  }
  list.append(button)
 }
 requestAnimationFrame(()=>list.querySelector('button')?.focus())
}
