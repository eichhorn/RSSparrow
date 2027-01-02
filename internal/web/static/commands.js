Object.assign(english,{'Lesen':'Reading','Später lesen und Sortierung':'Read later and order','Navigation und Aktionen':'Navigation and actions','Teilen':'Sharing','Dienste':'Services'})
const tr816=(de,en)=>state.lang==='en'?en:de
const hotkeys={archive:'e',snooze:'z',undo:'Mod+z',context:'Shift+F10',next:'j',prev:'k',star:'s',read:'m',focus:'f',search:'/',sidebar:'b',content:'c',all:'Shift+a',help:'?',share:'h',palette:'Mod+k',nextArrow:'ArrowDown',prevArrow:'ArrowUp',prefix:'g',allView:'a',unreadView:'u',starView:'s',pageDown:'Space',pageUp:'Shift+Space'}
const keyNames={archive:['Archiv umschalten','Toggle archive'],snooze:['Später lesen','Read later'],undo:['Rückgängig','Undo'],context:['Kontextmenü','Context menu'],next:['Weiter','Next'],prev:['Zurück','Previous'],star:['Favorit','Star'],read:['Lesestatus','Read status'],focus:['Fokus','Focus'],search:['Suche','Search'],sidebar:['Seitenleiste','Sidebar'],content:['Volltext','Full content'],all:['Alle als gelesen','Mark all read'],help:['Hilfe','Help'],share:['Teilen','Share'],palette:['Befehlspalette','Command palette'],nextArrow:['Weiter (2)','Next (2)'],prevArrow:['Zurück (2)','Previous (2)'],prefix:['Navigation','Navigation'],allView:['Alle Artikel','All articles'],unreadView:['Ungelesen','Unread'],starView:['Favoriten','Starred'],pageDown:['Runterscrollen','Scroll down'],pageUp:['Hochscrollen','Scroll up']}
const binding=k=>state.keys?.[k]??hotkeys[k]
const keyText=e=>(e.metaKey||e.ctrlKey?'Mod+':'')+(e.altKey?'Alt+':'')+(e.shiftKey&&e.key!=='?'?'Shift+':'')+(e.key===' '?'Space':e.key.length===1?e.key.toLowerCase():e.key)
function keyPage(){
 settingsFrame('keys',note(tr816('Feld wählen und neue Tasten drücken. Rücktaste deaktiviert das Kürzel. Mod steht für ⌘ oder Strg.','Select a field and press a shortcut. Backspace disables it. Mod means ⌘ or Ctrl.'))+Object.keys(hotkeys).map(k=>'<label class="settingRow">'+(k.endsWith('View')?esc(binding('prefix'))+' → ':'')+tr816(...keyNames[k])+'<input readonly class="keyField" data-key="'+k+'" value="'+esc(binding(k))+'"></label>').join('')+'<button id="keyReset">'+t('Zurücksetzen')+'</button>')
 dialog.querySelectorAll('[data-key]').forEach(el=>el.onkeydown=e=>{
  if(['Tab','Escape','Control','Meta','Alt','Shift'].includes(e.key))return
  e.preventDefault();e.stopPropagation()
  const k=el.dataset.key,b=e.key==='Backspace'?'':keyText(e)
  if(b&&Object.keys(hotkeys).some(i=>i!==k&&i.endsWith('View')===k.endsWith('View')&&binding(i)===b)){el.value=tr816('Bereits belegt','Already assigned');el.onblur=()=>el.value=binding(k);return}
  state.keys={...state.keys,[k]:b};el.value=b;tips70();save();if(k==='prefix')keyPage()
 })
 $('#keyReset').onclick=()=>{state.keys={};tips70();save();keyPage()}
}
function hotAction(k){
 if(k==='undo')return undoLatest()
 if(k==='context')return keyboardContext()
 if(k==='palette')return commandPage()
 if(k==='help')return keyPage()
 if(k==='prefix'){prefixUntil=Date.now()+1200;return}
 if(k.endsWith('View')){body.classList.remove('focus');clearSearch();return select(({allView:'Alle Artikel',unreadView:'Ungelesen',starView:'Favoriten'})[k])}
 if(k.startsWith('page'))return $('#reader').scrollBy({top:$('#reader').clientHeight*.85*(k==='pageUp'?-1:1)})
 return act(k.replace('Arrow',''))
}
function customKey(e){
 if(e.target.closest?.('input,textarea,select,[contenteditable=true],[role=separator]'))return false
 const b=keyText(e),nav=prefixUntil>Date.now();prefixUntil=0
 const k=Object.keys(hotkeys).find(i=>i.endsWith('View')===nav&&binding(i)===b)
 if(!k||b==='Space'&&e.target.closest?.('button'))return false
 hotAction(k);return true
}
function commandPage(){
 const actions=Object.keys(hotkeys).filter(k=>!['prefix','palette'].includes(k)&&!k.endsWith('Arrow')&&!k.startsWith('page'))
 const l=tr816,rows=[]
 const add=(name,kind,run,id='')=>rows.push({name,kind,run,id,key:searchable37(name+' '+kind)})
 for(const k of actions)add(l(...keyNames[k]),(k.endsWith('View')?binding('prefix')+' ':'')+binding(k),()=>hotAction(k),k)
 for(const [id,title] of sections37)if(!adminTabs.includes(id)||canAdmin())add(t(title),t('Einstellungen'),()=>navigate60(id))
 const jump=id=>{body.classList.remove('focus');clearSearch();return select(id)}
 for(const x of saved.items)add(x.name,l('Suche','Search'),()=>openSaved(x))
 for(const g of book.groups)add(groupLabel(g),l('Ordner','Folder'),()=>jump(g.id))
 for(const f of active())add(f.name,'Feed',()=>jump(f.id))

 modal(l('Befehle','Commands'),'<input id="cmdFilter" autocomplete="off" type="search" aria-label="'+t('Suche')+'" placeholder="'+l('Befehl, Feed oder Einstellung','Command, feed or setting')+'"><div class="cmdList" id="results60"></div>')
 const q=$('#cmdFilter'),list=$('#results60')
 let index=0
 function paint(){
  const query=searchable37(q.value.trim()),terms=query.split(/\s+/)
  const hits=rows.filter(r=>terms.every(w=>r.key.includes(w)))
  if(query)hits.sort((a,b)=>Number(b.key.startsWith(query))-Number(a.key.startsWith(query)))
  index=0;list.replaceChildren();list.scrollTop=0
  for(const [i,r] of hits.slice(0,100).entries()){
   const button=document.createElement('button')
   button.dataset.cmd=r.id||'go'+i;button.id='result60-'+i
   button.innerHTML='<span>'+esc(r.name)+'</span><kbd>'+esc(r.kind)+'</kbd>'
   button.onclick=()=>{dialog.close();Promise.resolve(r.run()).catch(report)}
   list.append(button)
  }
  if(!hits.length)list.textContent=l('Keine Treffer','No matches')
  mark()
 }
 function mark(){
  for(const [i,b] of [...list.children].entries())b.classList.toggle('selected',i===index)
  const target=list.children[index]
  q.setAttribute('aria-activedescendant',target?.id||'')
  target?.scrollIntoView({block:'nearest'})
 }
 q.oninput=paint
 q.onkeydown=e=>{
  if(e.isComposing||!list.children.length)return
  if(e.key==='Enter'){e.preventDefault();list.children[index].click()}
  if(['ArrowDown','ArrowUp'].includes(e.key)){
   e.preventDefault();const n=list.children.length;index=(index+n+(e.key==='ArrowDown'?1:-1))%n;mark()
  }
 }
 paint();q.focus()
}
function readingPage(result=''){
 const check=(id,de,en,invert=false)=>'<label class="settingRow">'+tr816(de,en)+'<input type="checkbox" data-opt="'+id+'" '+(invert?'data-invert ':'')+(!!state[id]!==invert?'checked':'')+'></label>'
 const sidebar='<h3>'+tr816('Ansichten in der Seitenleiste','Sidebar views')+'</h3>'+
  note(tr816('Ausblenden behält gespeicherte Artikel, Verlauf und Benachrichtigungseinstellungen.','Hiding a view keeps your saved articles, history and notification settings.'))+
  check('hideStarred','Favoriten','Starred',true)+
  check('hideReadLater','Später lesen','Read later',true)+
  check('hideArchive','Archiv','Archive',true)+
  check('hideNotifications','Hinweise','Notifications',true)+
  check('updates','Aktualisiert','Updated')+
  check('recent','Zuletzt gelesen','Recently read')
 const connection='<section id="instapaper" aria-label="Instapaper" tabindex="-1"><p role="status">'+tr816('Instapaper wird geladen …','Loading Instapaper …')+'</p></section>'
 settingsFrame('reading',connection+check('noClusters','Smart Clustering','Smart Clustering',true)+note(tr816('Berichte verschiedener Feeds zum selben Ereignis innerhalb von 36 Stunden bündeln. Über die Quellen lassen sich alle Artikel öffnen.','Group reports from different feeds about one event within 36 hours. Open Sources to see all articles.'))+copyPreferences()+check('aiGroups','KI-Gruppierung','AI grouping')+note(tr816('Ergänzt Smart Clustering und ähnliche Dubletten mit dem vorhandenen semantischen Index. Bis zu 256 aktuelle Artikel. Keine zusätzlichen KI-Anfragen.','Enhances Smart Clustering and near matches using up to 256 recent indexed articles. No extra AI requests.'))+'<button id="manage42">'+tr816('Semantischen Index verwalten','Manage semantic index')+'</button>'+'<label class="settingRow">'+tr816('Artikel sortieren','Article order')+'<select id="sortUnread"><option>'+tr816('Neueste zuerst','Newest first')+'</option><option>'+tr816('Älteste zuerst','Oldest first')+'</option></select></label>'+sidebar+'<h3>'+tr816('Funktionen','Features')+'</h3>'+check('linkCards','Linkvorschau','Link previews')+note(tr816('Verweilen oder Tastaturfokus ruft die Zielseite und ggf. ein Bild über den Server ab. Auch Links mit persönlichen Kennungen können so aufgerufen werden.','Hovering or focusing a link fetches its page and optional image via the server. This may also visit personalized links.'))+check('noProgress','Lesefortschritt','Reading progress',true)+check('noTop','Nach oben springen','Back to top',true)+check('hideTools','Werkzeugleiste beim Scrollen ausblenden','Hide toolbar while scrolling')+check('noSelection','Aktionen bei Textauswahl','Selection actions',true)+check('skipConfirm','Vor „Alle als gelesen“ fragen','Ask before marking all as read',true)+check('countTitle','Ungelesene im Titel','Unread count in title')+check('noSticky','Volltext pro Feed merken','Sticky full content',true)+check('starFeed','Favoriten als Atom-Feed','Starred article feed')+'<p id="starLink"><a href="/api/v1/starred.atom" target="_blank" rel="noopener">'+tr816('Privater Atom-Feed · Anmeldung erforderlich','Private Atom feed · Sign-in required')+'</a></p>')
 loadInstapaper($('#instapaper'),result)
 $('#manage42').onclick=()=>semanticSettings40()
 bindCopies()
 const sort=$('#sortUnread');sort.selectedIndex=state.oldest?1:0
 sort.onchange=()=>{state.oldest=!!sort.selectedIndex;save();if(chronological71(filter))select(filter)}
 $('#starLink').hidden=!state.starFeed
 dialog.querySelectorAll('[data-opt]').forEach(el=>el.onchange=async()=>{
  const id=el.dataset.opt,owner=me,previous=state[id]
  const value=el.hasAttribute('data-invert')?!el.checked:el.checked
  state[id]=value
  try{await save(true)}catch{
   if(owner===me&&state[id]===value){
    state[id]=previous
    el.checked=el.hasAttribute('data-invert')?!previous:!!previous
   }
   return
  }
  if(owner!==me||state[id]!==value)return
  if($('#starLink'))$('#starLink').hidden=!state.starFeed
  if(id==='noClusters'||id==='aiGroups')return select(filter)
  const view={hideStarred:'Favoriten',hideReadLater:'snoozed',hideArchive:'archive',recent:'recent',updates:'updated'}
  if(view[id]===filter&&!el.checked)return select('Alle Artikel')
  draw(id==='noSticky')
 })
}
async function logout816(){clearTimeout(saveTimer);await chain;try{await request('me','PATCH',state)}finally{await request('logout','POST');if(dialog.open)dialog.close();signOut()}}
