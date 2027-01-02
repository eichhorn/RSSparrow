const paths={bookmark:'M6 3h12v18l-6-4-6 4z',sun39:'M2 19h20M4 15h16M7 15a5 5 0 0 1 10 0M12 3v3M4 6l2 2M20 6l-2 2M1 11l2 1M23 11l-2 1',spark:'M10 3L12.5 10 19 12.5 12.5 15 10 22 7.5 15 1 12.5 7.5 10ZM19 2V8M16 5H22',refresh22:'M20 5v6h-6M4 19v-6h6M20 11a8 8 0 0 0-15-3M4 13a8 8 0 0 0 15 3',balance:'M3 6h4m4 0h10M3 18h10m4 0h4M7 3v6h4V3zM13 15v6h4v-6z',right:'M9 5l7 7-7 7',tag:'M3 3h9l10 10-9 9L3 12zM8 8h.1',archive:'M3 4h18v5H3zM5 9v11h14V9M10 13h4',bell:'M4 17h16l-2-3V9a6 6 0 0 0-12 0v5zM10 20q2 3 4 0',mail:'M3 5h18v14H3zM3 6l9 7 9-7',clock:'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M12 7v5l3 2',
 info:'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M12 11v5M12 7.5v.1',
person:'M16 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21q0-6 8-6t8 6',people:'M13 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0M2 21q0-6 7-6t7 6M16 5q6 3 0 6M18 15q4 1 4 6',transfer:'M7 3v18m-4-4 4 4 4-4M17 21V3m-4 4 4-4 4 4',lock:'M5 10h14v11H5zM8 10V7a4 4 0 1 1 8 0v3M12 14v3',art:'M4 3h16v18H4zM4 16l5-6 5 6 3-3 3 4M15 7h1',
manage:'M4 5h16M4 12h16M4 19h16M8 3v4m8 3v4m-6 3v4',
panel:'M3 4h18v16H3zM9 4v16',page:'M5 2h10l4 4v16H5zM9 10h6M9 14h6M9 18h4',
x:'M6 6l12 12M6 18L18 6',plus:'M12 4v16M4 12h16',left:'M15 5l-7 7 7 7',up:'M5 15l7-7 7 7',down:'M5 9l7 7 7-7',menu:'M3 5h18M3 12h18M3 19h18',
gear:'M10 2h4l.7 2.7 2 .9 2.6-.9 2 3.5-2 2v3.6l2 2-2 3.5-2.6-.9-2 .9L14 22h-4l-.7-2.7-2-.9-2.6.9-2-3.5 2-2v-3.6l-2-2 2-3.5 2.6.9 2-.9z M15.5 12a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0',
search:'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0M15 15l6 6',checks:'M2 12l5 5L18 6M11 16l2 2 9-10',expand:'M9 4H4v5M15 4h5v5M4 15v5h5M15 20h5v-5',circle:'M20 12a8 8 0 1 1-16 0 8 8 0 0 1 16 0',star:'M12 2l3 6.5 7 1-5 5 1.2 7L12 18l-6.2 3.5 1.2-7-5-5 7-1z',share:'M12 15V2m-4 4 4-4 4 4M7 10H4v11h16V10h-3',
folder:'M2 6q0-2 2-2h6l2 3h8q2 0 2 2v9q0 2-2 2H4q-2 0-2-2z',inbox:'M2 13l4-9h12l4 9v7H2zM2 13h6l1 3h6l1-3h6'}
const $=s=>document.querySelector(s)
const icon=k=>'<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="'+paths[k]+'"/></svg>'
document.querySelectorAll('[data-icon]').forEach(b=>b.insertAdjacentHTML('afterbegin',icon(b.dataset.icon)))
const dialog=$('dialog'),input=$('#find input'),body=document.body,root=document.documentElement
let current=-1,filter='Alle Artikel',visible=[],timer
const unread=i=>!entries[i]?.is_read,star=i=>!!entries[i]?.starred
function draw(reset=false){
 localize();layout()
 const content=$('[data-do=content]')
 content.title=t(excerpt(current)?'Volltext':'Feed-Ansicht')+' (C)'
 content.classList.toggle('blue',current>=0&&!excerpt(current))
 content.setAttribute('aria-pressed',current>=0&&!excerpt(current))
 $('#progress').setAttribute('aria-label',t('Lesefortschritt'))
 root.dataset.theme=activeTheme();root.dataset.accent=state.accent||'blue'
 root.style.setProperty('--size',state.size+'px')
 root.style.setProperty('--font',state.font);styleReader()
 const counts=new Map(),names=new Map(),children=new Map()
 const bump=id=>counts.set(id,(counts.get(id)||0)+1)
 for(const g of book.groups){names.set(g.id,groupLabel(g));children.set(g.id,[])}
 children.set(loose,[])
 book.items.forEach((r,n)=>{
  if(r.removed||r.is_virtual)return
  names.set(r.id,r.name)
  for(const id of r.groups.length?r.groups:[loose])children.get(id).push(n)
 })
 book.items.forEach(r=>{
  counts.set(r.id,r.unread)
  const add=(id,n)=>counts.set(id,(counts.get(id)||0)+n)
  add('Favoriten',r.stars)
  if(!r.muted)for(const id of ['Alle Artikel','Ungelesen',...(r.groups.length?r.groups:[loose])])add(id,r.unread)
 })
 const unreadTotal=counts.get('Ungelesen')||0
 document.title=(state.countTitle&&unreadTotal?'('+unreadTotal+') ':'')+me.instance.title
 const label=id=>id==='updated'?tr816('Aktualisiert','Updated'):id==='recent'?tr816('Zuletzt gelesen','Recently read'):names.get(id)??t(id)
 const item=(name,symbol,draggable=false)=>'<button '+(draggable?'draggable="true" ':'')+'data-filter="'+esc(name)+'" class="'+(filter===name?'selected':'')+'">'+symbol+'<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">'+esc(label(name))+'</span><small>'+(counts.get(name)||'')+'</small></button>'
 const filing=filingNav(item,names,counts)
 const folders=orderedFolderIDs(children.get(loose).length>0)
 $('nav').innerHTML=item('Alle Artikel',icon('inbox'))+item('Ungelesen',icon('circle'))+(state.hideStarred?'':item('Favoriten',icon('star')))+(state.updates?item('updated',icon('transfer')):'')+(state.recent?item('recent',icon('checks')):'')+filing+'<h3><span>'+t('Ordner')+'</span><button data-do="manage">'+t('Verwalten')+'</button></h3>'+folders.map(id=>folder(id,item,children.get(id),label(id))).join('')
 $('#heading').textContent=label(filter);drawSearches();drawAlerts17()
 $('#rows').innerHTML=visible.map(i=>{
 const [n,title,intro]=entries[i]
 return '<div class="line70"><button data-id="'+i+'" class="row '+(entries[i].parentIndex!=null?'copyChild ':'')+(current===i?'selected ':'')+(unread(i)?'':'read')+'"><span class="source">'+badge(n)+'<span class="sourceName">'+esc(book.items[n].name)+'</span>'+(star(i)?icon('star'):'')+(entries[i].has_versions?'<span class="editionBadge" title="'+t('Artikelverlauf')+'">'+icon('clock')+'</span>':'')+stampHTML(entries[i].published,false)+'</span>'+(state.thumbs?'<img class="thumb" alt="" decoding="async" hidden data-preview="'+Number(entries[i].id)+'">':'')+positionIndicator(entries[i])+'<b>'+accessBadge(entries[i])+title+'</b>'+priorityBadge22(entries[i])+markers21(entries[i])+'<span class="summary">'+intro+'</span></button>'+quick70(i)+'</div>'+copyBar(i)+copyMore(i)
 }).join('')||(/^f\d+$/.test(filter)&&!appliedQuery&&feedVisit&&!feedVisit.all?
  '<p class="empty">'+tr816('Keine ungelesenen Artikel','No unread articles')+'</p><button data-do="showFeedHistory">'+tr816('Alle Artikel anzeigen','Show all articles')+'</button>':
  '<p class="empty">'+t('Keine Artikel in dieser Ansicht')+'</p>')
 highlightResults();watchPreviews()
 if(cursor)$('#rows').insertAdjacentHTML('beforeend','<button data-do="more">'+t('Weitere laden')+'</button>')
 const pos=visible.indexOf(current)
 for(const action of ['prev','next','read','share','star','saveLater','all','content']){
 const b=$('[data-do='+action+']')
 b.disabled=(pos<0&&!(action==='all'&&visible.length)&&!(action==='next'&&visible.length))||action==='prev'&&pos===0||action==='next'&&pos===visible.length-1&&!cursor
 if(action==='saveLater'){
  const item=entries[current],active=!!item&&isLater21(item)
  b.setAttribute('aria-pressed',active);b.classList.toggle('blue',active)
  b.title=tr816(...laterLabels21(item||{}));b.setAttribute('aria-label',b.title)
 }
 if(action==='star')b.classList.toggle('starred',star(current))
 if(action==='read'){b.classList.toggle('blue',unread(current));b.style.fill=unread(current)?'currentColor':'none';b.querySelector('svg').style.fill=b.style.fill;b.title=unread(current)?t('Als gelesen markieren (M)'):t('Als ungelesen markieren (M)')}
 }
 if(current>=0&&!entries[current].url)content.disabled=true
 refresh70(reset);if(!reset)return
 stopReading();cancelArticle()
 const reader=$('#reader')
 reader.scrollTop=0
 body.classList.toggle('noArticles71',!visible.length)
 if(!visible.length){body.classList.remove('focus');body.dataset.pane='list'}
 if(current<0){
  const first=entries[visible[0]]
  reader.innerHTML=first?'<article aria-busy="true"><h1>'+first[1]+'</h1><div class="copy">'+first[2]+'</div></article>':''
  return
 }
 const a=entries[current],n=a[0]
 const original=a.url?'<a target="_blank" rel="noopener noreferrer" href="'+esc(a.url)+'">'+(book.items[n].access_mode==='subscriber'?tr816('Mit Abo öffnen','Open with subscription'):t('Original öffnen'))+' ↗</a>':''
 reader.innerHTML='<article><div class="source">'+badge(n)+esc(book.items[n].name)+'</div><h1>'+accessBadge(a)+a[1]+'</h1><div class="meta"><span class="time73">'+stampHTML(a.published,true)+'<span id="duration"></span></span>'+original+'<span class="actions73"><button id="articleMenu" aria-haspopup="menu" aria-label="'+tr816('Artikelaktionen','Article actions')+'">•••</button></span>'+'</div>'+markers21(a)+'<div class="copy"></div></article>'
 if(a.has_versions){
  const btn=document.createElement('button')
  btn.id='editionOpen'
  btn.innerHTML=icon('clock')+tr816('Änderungen anzeigen','View changes')+' · v'+Number(a.edition)
  btn.onclick=()=>showVersions(a)
  $('.meta .actions73').before(btn)
 }
 const tools=document.createElement('span')
 tools.className='filingTools'
 const archiveTitle=a.archived?tr816('Wiederherstellen','Restore'):tr816('Archivieren','Archive')
 const laterTitle=tr816(...laterLabels21(a))
 tools.innerHTML='<button data-do="archive" title="'+archiveTitle+'" aria-label="'+archiveTitle+'" class="'+(a.archived?'blue':'')+'">'+icon('archive')+'</button>'+
  '<button data-do="snooze" title="'+laterTitle+'" aria-label="'+tr816('Später lesen','Read later')+'" aria-pressed="'+isLater21(a)+'">'+icon('bookmark')+'</button>'
 $('#articleMenu').before(tools)
 if(isRelease33(book.items[n].url))$('#articleMenu').before(document.createTextNode(' · '+tags33(a).join(' · ')))
 aiButton38(a)

 offlineButton34(a)
 coverageLink(current)
 beginReading(a)
 scheduleProgress()
}
function modal(title,content){
 dialog.classList.remove('wide','settings')
 dialog.innerHTML='<h2>'+esc(title)+'<button class="end" title="'+t('Schließen')+'" data-do="dismiss">'+icon('x')+'</button></h2>'+content
 if(!dialog.open)dialog.showModal()
}
function prefs(){
 settingsFrame('prefs','<div class="themeSet">'+['Auto','Hell','Dunkel','Schwarz'].map((name,i)=>{
 const theme=['auto','light','dark','black'][i]
 return '<button data-theme="'+theme+'" class="'+(theme===state.theme?'selected':'')+'">'+t(name)+'</button>'
 }).join('')+'</div>'+accentField()+typeControls()+controls()+appearance70()+'<label>'+t('Original-Favicons laden')+'<input type="checkbox" id="onlineIcons"></label><small>'+t('RSSparrow lädt die Symbole über den Server.')+'</small>')

 bindType()
 $('#accent').onchange=e=>{state.accent=e.target.value;refreshPreferences('accent')}
 $('#onlineIcons').checked=!state.hideIcons
 $('#onlineIcons').onchange=e=>{state.hideIcons=!e.target.checked;refreshPreferences('onlineIcons')}
}
function refreshPreferences(id){
 const top=$('#reader').scrollTop
 save();applyBrand();draw(true);$('#reader').scrollTop=top
 prefs();$('#'+id).focus()
}
function notify(text){
 const status=$('body>[role=status]')
 status.textContent=text;status.hidden=false
 clearTimeout(timer);timer=setTimeout(()=>status.hidden=true,2400)
}
function act(a){
 const pos=visible.indexOf(current)
 switch(a){
 case 'noise':return noisePage()
 case 'archive':if(current>=0)return file21(current,entries[current].archived?'restore':'archive');return
 case 'saveLater':case 'snooze':if(current>=0)return toggleLater21(current);return
 case 'retryText':if(current>=0)draw(true);return
 case 'content':toggleContent();return
 case 'sidebar':if(window.innerWidth<=1050){body.dataset.pane='menu';return}
 state.sidebar=!state.sidebar;break
 case 'reset':state.left=state.middle=0;state.sidebar=true;break
 case 'logoutNow':return logout816()
 case 'help':return keyPage()
 case 'menu':body.dataset.pane='menu';break
 case 'close':case 'back':body.dataset.pane='list';break
 case 'focus':if(visible.length&&!matchMedia('(max-width:720px)').matches)body.classList.toggle('focus');break
 case 'profile':profilePage();return
 case 'more':return more()
 case 'showFeedHistory':clearSearch();return select(filter,false,true)
 case 'next':case 'prev':return pos===visible.length-1&&cursor&&a==='next'?more(true):openEntry(visible[pos+(a==='next'?1:-1)])
 case 'read':case 'star':return changeFlag(current,a)
 case 'search':
 body.classList.remove('focus');body.dataset.pane='list'
 $('#find').hidden=!$('#find').hidden
 if($('#find').hidden){rememberQuery();clearSearch();return select(filter)}else input.focus()
 break
 case 'prefs':prefs();break
 case 'font':case 'larger':case 'smaller':
 if(a==='font')state.font=state.font.startsWith('G')?'system-ui,sans-serif':'Georgia,serif'
 else state.size=Math.max(14,Math.min(26,state.size+(a==='larger'?1:-1)))
 prefs();break
 case 'dismiss':dialog.close();break
 case 'all':if(state.skipConfirm)return markRead();modal(t('Als gelesen markieren?'),'<p>'+t('Alle ungelesenen Artikel der aktuellen Liste werden als gelesen markiert.')+'</p><div><button data-do="dismiss">'+t('Abbrechen')+'</button><button class="selected" data-do="confirm">'+t('Bestätigen')+'</button></div>');break
 case 'confirm':return markRead()
 case 'share':return sharePage()
 case 'copy':{const p=dialog.querySelector('p');const range=document.createRange();range.selectNodeContents(p);getSelection().removeAllRanges();getSelection().addRange(range);if(document.execCommand('copy')){dialog.close();notify(t('Kopiert'))}else $('dialog button[data-do=copy]').textContent=t('Mit ⌘C oder Strg+C kopieren');break}
 case 'manage':manage();return
 case 'add':feedEditor();return
 }
 if(['sidebar','reset','font','larger','smaller'].includes(a))save();draw()
}
document.addEventListener('click',e=>{
 if(!me)return
 if(body.dataset.pane==='menu'&&!dialog.open&&!e.target.closest('aside,dialog')){body.dataset.pane='list';return}
 const b=e.target.closest('button')
 if(!b)return
 const d=b.dataset
 if(d.folder){
  state.closed=state.closed.includes(d.folder)?state.closed.filter(f=>f!==d.folder):[...state.closed,d.folder]
  save();draw();$('[data-folder="'+d.folder+'"]').focus()
 }
 if(d.copies!==undefined)return toggleCopies(+d.copies)
 if(d.nextcopies!==undefined)return toggleCopies(+d.nextcopies,true)
 if(d.readcopies!==undefined)return readCopies(+d.readcopies)
 if(d.restore!==undefined)return separateCopy(+d.restore,false)
 if(d.filter){clearSearch();select(d.filter)}
 if(d.id!==undefined)openEntry(+d.id)
 if(d.theme){state.theme=d.theme;applyBrand();save();draw();prefs()}
 if(d.do)act(d.do)
})
setupSearch()
document.onkeydown=e=>{
 if(dialog.open&&dialog.querySelector('#keyReset')&&!e.isComposing&&keyText(e)===binding('help')&&!e.target.closest?.('input,textarea,select,[contenteditable=true]')){
  e.preventDefault()
  if(!e.repeat)dialog.close()
  return
 }
 if(!me||dialog.open||!$("#guide25").hidden)return
 if(e.key==='Escape'){
 if(body.classList.contains('focus'))act('focus')
 else if(body.dataset.pane!=='list')act('back')
 else if(!$('#find').hidden)act('search')
 return
 }
 if(e.target===input){if(e.key==='Enter'&&!e.isComposing){e.preventDefault();if(e.metaKey||e.ctrlKey)$('#querySave').click();else runQuery(true)}return}
 if(customKey(e))e.preventDefault()
}
matchMedia('(max-width:720px)').onchange=()=>body.classList.remove('focus')
setupExperience()
setupDelight70()
matchMedia('(max-width:720px)').addEventListener('change',firstArticle71)
for(const event of ['pointerdown','wheel','touchmove'])$('#reader').addEventListener(event,e=>{
 if(!e.target.closest('button,a,input,select'))engage71()
},{passive:true})
$('#reader').addEventListener('keydown',e=>{if(['PageDown','ArrowDown','End',' '].includes(e.key))engage71()})
boot()

let previewObserver
function watchPreviews(){
 previewObserver?.disconnect()
 if(!state.thumbs || !('IntersectionObserver' in window))return
 const rows=$('#rows')
 previewObserver=new IntersectionObserver((records,observer)=>{
  for(const record of records){
   if(!record.isIntersecting || !record.target.isConnected)continue
   observer.unobserve(record.target)
   const img=record.target.querySelector('img[data-preview]')
   if(!img)continue
   img.onload=()=>{img.hidden=false}
   img.src='/api/v1/articles/'+img.dataset.preview+'/preview'
  }
 },{root:rows,rootMargin:'100px 0px'})
 rows.querySelectorAll('.row').forEach(row=>previewObserver.observe(row))
}
