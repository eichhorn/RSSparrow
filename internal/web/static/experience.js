// Reader preferences and layout
const defaults={lang:'en',sidebar:true,compact:false,thumbs:true,autoRead:true,measure:720,spacing:1.7,excerpts:[],left:0,middle:0}
Object.assign(english,{
 'Seitenleiste':'Sidebar','Spalten zurücksetzen':'Reset columns','Kompakte Liste':'Compact list',
 'Vorschaubilder':'Thumbnails','Beim Öffnen als gelesen markieren':'Mark as read on open',
 'Lesebreite':'Reading width','Zeilenhöhe':'Line spacing','Volltext':'Full text','Feed-Ansicht':'Feed view',
 'Tastenkürzel':'Keyboard shortcuts','Quellenbreite':'Sources width','Listenbreite':'List width',
 'Artikel öffnen':'Open article','Feed öffnen':'Open feed','Als gelesen markieren':'Mark as read',
 'Als ungelesen markieren':'Mark as unread','Aus Favoriten entfernen':'Unstar','Zu Favoriten hinzufügen':'Star',
 'Nächster Artikel':'Next article','Vorheriger Artikel':'Previous article','Blättern im Artikel':'Page through article',
 'Für diesen Feed gespeichert':'Saved for this feed','Lesefortschritt':'Reading progress',
 'Wischen im Artikel':'Swipe in the article','Zurück zur Liste':'Back to list','Artikel':'Article',
 'Die Ansicht gilt für diesen Feed.':'The view applies to this feed.',
 'Rechtsklick oder langes Drücken öffnet das Kontextmenü.':'Right-click or long-press for the context menu.'
})
const clamp=(v,min,max)=>Math.max(min,Math.min(v,max))
function widths(viewport,left,middle,shown){
 const nav=shown?clamp(left||viewport*.18,212,Math.min(380,viewport-740)):0
 return [nav,clamp(middle||viewport*.27,300,Math.min(590,viewport-nav-440))]
}
function layout(){
 const [nav,list]=widths(window.innerWidth,state.left,state.middle,state.sidebar)
 root.style.setProperty('--navWidth',nav+'px')
 root.style.setProperty('--listWidth',list+'px')
 root.style.setProperty('--measure',state.measure+'px')
 root.style.setProperty('--spacing',state.spacing)
 body.classList.toggle('noSidebar',!state.sidebar)
 body.classList.toggle('compact',state.compact)
 for(const [id,value,label] of [['left',nav,'Quellenbreite'],['middle',list,'Listenbreite']]){
  const el=$('#'+id)
  el.setAttribute('aria-valuemin',id==='left'?212:300)
  el.setAttribute('aria-valuemax',id==='left'?Math.min(380,window.innerWidth-740):Math.min(590,window.innerWidth-nav-440))
  el.setAttribute('aria-valuenow',Math.round(value))
  el.setAttribute('aria-label',t(label))
 }
 scheduleProgress()
}
function splitter(id){
 const handle=$('#'+id)
 const pane=id==='left'?'aside':'section'
 let start
 function change(value){
  const [a,b]=widths(window.innerWidth,id==='left'?value:state.left,id==='middle'?value:state.middle,state.sidebar)
  state[id]=id==='left'?a:b
  layout()
 }
 handle.onpointerdown=e=>{
  if(e.button!==0)return
  handle.setPointerCapture(e.pointerId)
  start={x:e.clientX,width:$(pane).offsetWidth}
  body.classList.add('resizing')
 }
 handle.onpointermove=e=>{if(start)change(start.width+e.clientX-start.x)}
 handle.onlostpointercapture=()=>{start=null;body.classList.remove('resizing');save()}
 handle.ondblclick=()=>{state[id]=0;layout();save()}
 handle.onkeydown=e=>{
  if(!['ArrowLeft','ArrowRight'].includes(e.key))return
  e.preventDefault();e.stopPropagation()
  change($(pane).offsetWidth+(e.key==='ArrowRight'?12:-12));save()
 }
}
function scheduleProgress(){
 requestAnimationFrame(()=>{
  const reader=$('#reader'),bar=$('#progress')
  const distance=reader.scrollHeight-reader.clientHeight
  bar.hidden=!!state.noProgress||!(distance>1)||current<0
  bar.value=distance>0?clamp(reader.scrollTop/distance,0,1):0
 })
}
Object.assign(english,{'Volltext wird geladen …':'Loading full text …','Volltext nicht verfügbar. Der Feed-Text bleibt sichtbar.':'Full text unavailable. Showing the feed instead.','Erneut versuchen':'Retry'})
let temporaryFull=null
const excerpt=i=>i<0||(state.noSticky?temporaryFull!==entries[i].id:!state.fullText?.includes(entries[i].feed))
function toggleContent(){
 const a=entries[current]
 if(!a?.url)return
 if(state.noSticky){temporaryFull=excerpt(current)?a.id:null;draw(true);return}
 state.fullText=excerpt(current)?[...(state.fullText||[]),a.feed]:state.fullText.filter(id=>id!==a.feed)
 save();draw(true)
 notify(t(excerpt(current)?'Feed-Ansicht':'Volltext')+' · '+t('Für diesen Feed gespeichert'))
}
let articleRequest
function cancelArticle(){articleRequest?.abort();articleRequest=null}
function displayArticle(box,data){
 showArticleImages(box,'<div class="fullArticle">'+data.html+'</div>')
}
function hasTextDetails(a){
 const data=a.extracted
 return !!(data?.cached||(data?.cleanup&&data.cleanup!=='off'))
}
function showTextDetails(a){
 if(entries[current]!==a||excerpt(current)||!hasTextDetails(a))return
 const data=a.extracted
 const l=tr816
 let controls=''
 if(data.cleanup && data.cleanup!=='off'){
  const status=data.fallback?l('Standardansicht · zu wenig Text nach Bereinigung','Standard view · insufficient text after cleanup'):a.unfiltered?l('Ohne Bereinigung','Cleanup off'):l('Gefilterte Seitenelemente','Page elements filtered')+' · '+Number(data.removed)
  const label=a.unfiltered?l('Bereinigen','Apply cleanup'):l('Ohne Bereinigung anzeigen','Show without cleanup')
  controls='<div><span>'+status+'</span>'+(data.fallback?'':'<button type="button" data-cleanup>'+label+'</button>')+'</div>'
 }
 if(data.cached)controls+='<div><span>'+l('Vorab geladen','Preloaded')+' · '+esc(absoluteStamp(data.cached,false))+'</span><button type="button" data-fresh>'+l('Neu laden','Reload')+'</button></div>'
 const title=l('Volltextdetails','Full-text details')
 dialog.setAttribute('aria-label',title)
 dialog.addEventListener('close',()=>dialog.removeAttribute('aria-label'),{once:true})
 modal(title,'<div id="textDetails">'+controls+'</div>')
 for(const button of dialog.querySelectorAll('#textDetails button'))button.onclick=()=>{
  dialog.close()
  if(entries[current]!==a||a.extracted!==data||excerpt(current))return
  if(button.hasAttribute('data-fresh'))a.fresh=true
  else a.unfiltered=!a.unfiltered
  delete a.extracted
  draw(true)
  $('#articleMenu')?.focus({preventScroll:true})
 }
}
async function renderArticle(a){
 const box=$('#reader .copy')
 const feed='<p>'+esc(a.content||a.summary||'')+'</p>'
 if(!a.url||excerpt(current)){
  box.innerHTML=feed+(a.url?'<button class="more" data-do="content">'+t('Volltext')+' →</button>':'');return
 }
 if(a.extracted?.cached&&Date.now()/1000-a.extracted.cached>=86400)delete a.extracted
 if(a.extracted){displayArticle(box,a.extracted);return}
 const controller=articleRequest=new AbortController()
 box.innerHTML=feed+'<div role="status" class="fetchState">'+t('Volltext wird geladen …')+'</div>'
 box.setAttribute('aria-busy','true')
 try{
  const params=a.unfiltered?'?cleanup=off':a.fresh?'?fresh=1':''
  delete a.fresh
  const res=await fetch('/api/v1/articles/'+a.id+'/fulltext'+params,{method:'POST',signal:controller.signal,cache:'no-store'})
  if(controller.signal.aborted)return
  if(res.status===401){signOut();return}
  if(!res.ok){const info=await res.json().catch(()=>({}));throw Error(info.error||'unavailable')}
  const data=await res.json()
  if(controller.signal.aborted||entries[current]!==a||!box.isConnected)return
  if(!data.private)a.extracted=data
  displayArticle(box,data)
 }catch(error){
  if(controller.signal.aborted||!box.isConnected)return
  if(error.message==='paywall_required'){
   box.innerHTML=feed+'<div role="note" class="fetchState">'+tr816('Abo erforderlich. Melde dich beim Verlag an.','Subscription required. Sign in with the publisher.')+' <a target="_blank" rel="noopener noreferrer" href="'+esc(a.url)+'">'+t('Original öffnen')+' ↗</a></div>'
   return
  }
  if(error.message==='consent_required'||error.message==='consent_key'){
   const msg=error.message==='consent_key'?tr816('Cookie-Einstellungen prüfen.','Check cookie preferences.'):tr816('Der Anbieter zeigt eine Cookie-Auswahl. Der Feed-Text bleibt sichtbar.','The publisher requires a cookie choice. Showing feed content.')
   box.innerHTML=feed+'<div class="fetchState" role="note">'+msg+'<br><button class="more" id="articleConsent">'+t('Volltext-Cookies')+' …</button><button class="more" data-do="retryText">'+t('Erneut versuchen')+'</button></div>'
   $('#articleConsent').onclick=()=>consentPanel(a[0],()=>{dialog.close();if(entries[current]===a)draw(true)},a)
   return
  }
  box.innerHTML=feed+'<div role="status" class="fetchState">'+t('Volltext nicht verfügbar. Der Feed-Text bleibt sichtbar.')+' <button class="more" data-do="retryText">'+t('Erneut versuchen')+'</button></div>'
 }finally{box.removeAttribute('aria-busy');if(articleRequest===controller)articleRequest=null;scheduleProgress()}
}
function controls(){
 const check=(id,label)=>'<label>'+t(label)+'<input type="checkbox" data-option="'+id+'" '+(state[id]?'checked':'')+'></label>'
 const range=(id,label,min,max,step)=>'<label>'+t(label)+'<input type="range" min="'+min+'" max="'+max+'" step="'+step+'" value="'+state[id]+'" data-option="'+id+'"><output>'+state[id]+'</output></label>'
 return '<div class="options">'+range('measure','Lesebreite',480,960,40)+range('spacing','Zeilenhöhe',1.3,2.1,0.1)+check('compact','Kompakte Liste')+check('thumbs','Vorschaubilder')+note('Vorschaubilder werden über RSSparrow geladen.')+check('autoRead','Beim Öffnen als gelesen markieren')+'<button data-do="reset">'+t('Spalten zurücksetzen')+'</button></div>'
}
function setupExperience(){
 splitter('left');splitter('middle')
 window.addEventListener('resize',layout)
 $('#reader').onscroll=scheduleProgress
 $('#reader').addEventListener('load',scheduleProgress,true)
 dialog.oninput=e=>{
  const field=e.target,id=field.dataset.option
  if(!id)return
  state[id]=field.type==='checkbox'?(field.hasAttribute('data-invert')?!field.checked:field.checked):Number(field.value)
  if(field.type==='range')field.nextElementSibling.textContent=field.value
  save();draw()
 }
 setupTouch()
}
let prefixUntil=0
function swipe(dx,dy,article){
 if(Math.abs(dx)<72||Math.abs(dx)<Math.abs(dy)*1.8)return ''
 return article?(dx>0?'back':'next'):(dx>0?'menu':'')
}
function setupTouch(){
 let touch,suppressUntil=0
 document.addEventListener('click',e=>{
  if(Date.now()<suppressUntil&&!e.target.closest('dialog')){e.preventDefault();e.stopPropagation()}
 },true)
 document.addEventListener('touchstart',e=>{
  touch=null
  if(e.touches.length!==1||dialog.open)return
  const p=e.touches[0]
  const row=e.target.closest('#rows .row[data-id]')
  touch={row,top:$('#rows').scrollTop===0,x:p.clientX,y:p.clientY,article:!!e.target.closest('#reader'),list:!!e.target.closest('#rows')}
 },{passive:true})
 document.addEventListener('touchcancel',()=>{touch=null})
 document.addEventListener('touchend',e=>{
  if(!readerPopup.hidden)return
  if(!touch||dialog.open||!matchMedia('(max-width:720px)').matches)return
  const p=e.changedTouches[0]
  const {row,top,list,x,y}=touch,dx=p.clientX-x,dy=p.clientY-y
  if(list&&top&&dy>88&&dy>Math.abs(dx)*2&&$('#rows').scrollTop===0){
   touch=null;suppressUntil=Date.now()+350
   if(!navigator.onLine)return notify('Offline')
   refreshList54();return
  }
  if(row?.isConnected&&x>24&&x<innerWidth-24){
   const gesture=library54.gesture(dx,dy)
   if(gesture){
    touch=null;suppressUntil=Date.now()+350
    if(gesture==='none')return
    if(!navigator.onLine)return notify(tr816('Bitte Offline-Bibliothek öffnen','Open offline library'))
    const i=+row.dataset.id
    if(gesture==='archive')file21(i,entries[i].archived?'restore':'archive')
    else changeFlag(i,gesture)
    return
   }
  }
  const action=(touch.article||touch.list)&&swipe(p.clientX-touch.x,p.clientY-touch.y,touch.article)
  touch=null
  if(action){suppressUntil=Date.now()+350;act(action)}
 })
}

Object.assign(english,{'Bild vergrößern':'Enlarge image','Artikelbild':'Article image'})
function showArticleImages(box,markup){
 box.innerHTML=markup
 for(const img of box.querySelectorAll('img')){
  const caption=img.closest('figure')?.querySelector('figcaption')?.textContent.trim()||img.alt
  const remove=()=>{img.hidden=true;img.removeAttribute('tabindex');scheduleProgress()}
  img.addEventListener('error',remove,{once:true})
  img.addEventListener('load',scheduleProgress,{once:true})
  if(img.complete&&!img.naturalWidth){remove();continue}
  img.tabIndex=0;img.setAttribute('role','button');img.setAttribute('aria-label',t('Bild vergrößern')+(caption?' · '+caption:''))
  const expand=e=>{
   e.preventDefault();e.stopPropagation()
   if(!img.naturalWidth||dialog.open)return
   gallery70(box,img)
  }
  img.onclick=expand
  img.onkeydown=e=>{if(e.key==='Enter'||e.key===' ')expand(e)}
 }
 scheduleProgress()
}
