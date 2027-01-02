function shelf34(){
 try{return library54.read()}catch{return null}
}
function clearOffline34(){
 try{library54.clear()}catch{localStorage.removeItem('rssparrow.shelf')}
}
function checkOffline34(){
 const s=shelf34()
 if(s&&(s.owner!==me.id||s.login!==me.login))clearOffline34()
 else if(s&&!s.space){
  // Keep old text snapshots and pending changes without enabling background downloads.
  s.space=crypto.randomUUID();s.options={auto:false};s.items.forEach(i=>i.manual=true)
  localStorage.setItem('rssparrow.shelf',JSON.stringify(s))
 }
}
function own54(s){
 return !!s&&s.owner===me?.id&&s.login===me?.login&&s.space===shelf34()?.space
}
function status54(message=''){
 const s=shelf34(),link=$('#shelf54'),info=$('#info54')
 if(link){
  link.hidden=!own54(s)
  link.textContent=(!navigator.onLine?'Offline':busy54?'↻':'↓')+' '+(s?.items.length||0)+(s?.items.some(r=>r.after)?' •':'')
  link.title=tr816('Offline-Bibliothek','Offline library')
 }
 if(!info||!s)return
 const mb=n=>(n/1048576).toFixed(2)+' MB',images=s.items.reduce((n,r)=>n+(r.picture||0),0)
 info.textContent=[message,tr816("Gerätecache ","Device cache ")+mb(library54.usage(s.items)),s.items.length+tr816(' Artikel',' stories'),tr816('Text ','Text ')+mb(library54.usage(s.items)-images),tr816('Bilder ','Images ')+mb(images),s.items.filter(r=>r.after).length+tr816(' ausstehend',' pending'),s.last&&new Date(s.last).toLocaleString(state.lang)].filter(Boolean).join(' · ')
}
let busy54=false
async function refresh54(force=false){
 if(!shelf34())return status54()
 const run=()=>download54(force)
 return navigator.locks?navigator.locks.request('rssparrow-library',{ifAvailable:true},lock=>lock?run():status54()):run()
}
async function download54(force){
 const lib=library54,s=shelf34(),l=tr816,p=lib.prefs(s)
 if(!own54(s)||busy54||!navigator.onLine||!force&&!p.auto||!force&&(document.hidden||Date.now()-s.last<900000))return status54()
 busy54=true
 const unchanged=()=>own54(s)&&JSON.stringify(shelf34())===JSON.stringify(s)
 let message=''
 try{
  status54(l('Synchronisiere …','Syncing …'))
  const path='offline?owner='+s.owner+'&full='+Number(p.full)+'&gallery='+Number(p.gallery)
  const list=await request(path+'&days='+p.days+'&limit='+p.limit+'&stars='+Number(p.stars)+'&unread='+Number(p.unread))
  if(!unchanged())return
  const old=new Map(s.items.map(r=>[r.id,r]))
  const pinned=s.items.filter(r=>r.manual||r.after)
  const eligible=list.filter(r=>!old.get(r.id)?.manual&&!old.get(r.id)?.after).slice(0,Math.max(0,p.limit-pinned.length))
  const next=[...pinned]
  let used=lib.usage(next),limited=false,deniedMedia=0
  for(let i=0;i<eligible.length;i+=12){
   if(!own54(s))return
   const batch=eligible.slice(i,i+12)
   const dirty=batch.filter(r=>{
    const prev=old.get(r.id)
    return !!prev?.gallery!==!!(p.gallery&&p.full&&r.saved)||!prev?.key||prev.edition!==r.edition||prev.filter_version!==r.filter_version||prev.saved!==r.saved||(!p.images&&prev.lead)
   })
   const bodies=dirty.length?await request(path+'&ids='+dirty.map(r=>r.id).join(',')):{}
   for(const row of batch){
    const prev=old.get(row.id),fresh=dirty.includes(row)
    if(fresh&&!bodies[row.id])continue
    let image
    if(p.images&&row.image&&(fresh||!prev.picture)){
     if(!own54(s))return
     try{
      const response=await fetch('/api/v1/articles/'+row.id+'/preview',{cache:'no-store',signal:AbortSignal.timeout(6000)})
      if(response.status===200&&response.headers.get('Content-Type')==='image/jpeg')image=await response.blob()
     }catch{} // An unavailable thumbnail never blocks text.
    }
    row.gallery=!!(p.gallery&&p.full&&row.saved)
    if(fresh||image){
     const cached=fresh?null:await lib.load(s,prev)
     const media=cached?.media||[]
     const text=fresh?(bodies[row.id]?.text??bodies[row.id]):cached?.text
     if(!text)continue
     if(used+lib.size(text)+(image?.size||0)>p.mb*1048576)image=null
     if(used+lib.size(text)>p.mb*1048576){limited=true;continue}
     let room=p.mb*1048576-used-lib.size(text)-(image?.size||0)
     for(const link of bodies[row.id]?.media||[]){
      if(!own54(s)||room<=0||deniedMedia>=3)break
      if(!link.startsWith('/api/v1/articles/'+row.id+'/images/'))continue
      try{
       const res=await fetch(link,{cache:'no-store',signal:AbortSignal.timeout(6000)})
       // Stale routes or an access failure must not block text sync.
       if([400,401,403,404].includes(res.status)){deniedMedia++;continue}
       if(res.status!==200||!/^image\/(png|jpeg|webp|gif)$/.test(res.headers.get('Content-Type')))continue
       const blob=await res.blob()
       if(blob.size<=room){media.push(blob);room-=blob.size}
      }catch{}
     }
     row.lead=!!image
     await lib.put(s,row,text,image,media)
    }else Object.assign(row,{key:prev.key,bytes:prev.bytes,picture:prev.picture,lead:prev.lead??!!prev.picture})
    if(used+lib.bytes(row)>p.mb*1048576){limited=true;continue}
    used+=lib.bytes(row);next.push(row)
   }
   status54(l('Lade ','Loading ')+Math.min(i+12,eligible.length)+' / '+eligible.length)
  }
  if(!unchanged())return
  s.items=next.sort((a,b)=>(b.published||0)-(a.published||0))
  s.lang=state.lang;s.last=Date.now()
  lib.write(s)
  if(limited)message=l('Speicherlimit erreicht','Storage limit reached')
 }catch(e){
  message=e.name==='QuotaExceededError'?l('Speicher voll','Storage full'):l('Synchronisierung fehlgeschlagen','Sync failed')
  if(force)notify(message)
 }finally{
  if(own54(s))await lib.prune(s).catch(()=>{})
  busy54=false;status54(message)
 }
}
function offlinePage(){
 const s=shelf34(),l=tr816,p=library54.prefs(s)
 const pick=(key,label,values,current)=>'<label class="settingRow">'+label+'<select id="'+key+'54">'+values.map(([id,text])=>'<option value="'+id+'" '+(current==id?'selected':'')+'>'+text+'</option>').join('')+'</select></label>'
 const choices=(key,label,values)=>pick(key,label,values.map(v=>[v,v]),p[key])
 const gesture=(key,label,def)=>pick(key,label,[['read',l('Lesestatus','Read status')],['star',l('Favorit','Star')],['archive',l('Archiv · online','Archive · online')],['none',l('Aus','Off')]],localStorage.getItem('rssparrow.'+key)||def)
 settingsFrame('offline','<h3>'+l('Auf dem Server','On the server')+'</h3>'+toggleField('cache67',l('Volltexte für alle Feeds vorab laden','Pre-cache full text for all feeds'),false,true)+
 '<label class="settingRow">'+l('Ungelesene Artikel je Feed','Unread articles per feed')+'<input type="number" disabled id="cacheLimit" min="0" max="2147483647" step="1" required value="0" aria-describedby="cacheHint"></label>'+
 '<p id="cacheHint">'+l('0 = alle. Ein Limit lädt die neuesten ungelesenen Artikel je Feed und spart Speicher und Datenvolumen. Nur öffentliche HTTPS-Seiten ohne Cookies. Ausschalten löscht vorgeladene Texte.','0 means all. Set a limit to cache only the newest unread stories in each feed and save storage and bandwidth. Public HTTPS pages only, without cookies. Turning this off clears cached text.')+'</p>'+'<div class="cache310"><span id="size310" aria-live="polite"></span><button disabled id="clear310">'+l('Cache leeren','Clear cache')+'</button></div><p id="cacheState67" role="status"></p><h3>'+l('Auf diesem Gerät','On this device')+'</h3>'+note(l('Nur auf privaten Geräten. Lokale Artikel sind ohne Anmeldung lesbar. Abmelden oder Ausschalten löscht auch ausstehende Änderungen.','Private devices only. Local articles are readable without signing in. Logging out or disabling clears pending edits too.'))+
 '<button id="offline34" role="switch" aria-checked="'+!!s+'">'+(s?l('Deaktivieren und löschen','Disable and clear'):l('Aktivieren','Enable'))+'</button>'+
 (s?'<p><a href="/offline.html">'+l('Offline-Bibliothek öffnen','Open offline library')+'</a></p><p id="info54" role="status"></p><div class="tools54"><button id="sync54">'+l('Jetzt synchronisieren','Sync now')+'</button><button id="clean54">'+l('Gerätecache leeren','Clear device cache')+'</button></div>'+
 toggleField('auto54',l('Automatisch synchronisieren','Auto sync'),p.auto)+choices('days',l('Zeitraum in Tagen','Days'),[1,3,7,14,30,90])+choices('limit',l('Max. Artikel','Story limit'),[50,100,250,500,1000])+choices('mb',l('Speicherlimit in MB','Storage limit in MB'),[25,50,100,250,500])+
 toggleField('gallery54',l('Bis zu drei Bilder aus gespeicherten Volltexten laden','Download up to three images from cached extracts'),p.gallery)+
 toggleField('unread54',l('Nur ungelesene Artikel','Unread only'),p.unread)+toggleField('stars54',l('Favoriten unabhängig vom Alter bevorzugen','Prioritize stars of any age'),p.stars)+toggleField('full54',l('Vorhandene Volltexte verwenden','Use cached full text'),p.full)+toggleField('images54',l('Vorschaubilder laden','Download previews'),p.images)+
 note(l('Alle 15 Minuten bei geöffneter App. Ohne Volltext wird der Feedtext gespeichert. Manuelle Kopien und ausstehende Änderungen bleiben bei der Bereinigung erhalten.','Every 15 minutes while open. Feed text is used if no extract is cached. Automatic cleanup preserves manual copies and pending edits.')):'')+
 '<h3>'+l('Wischgesten','Swipe gestures')+'</h3>'+gesture('right',l('Nach rechts','Swipe right'),'read')+gesture('left',l('Nach links','Swipe left'),'star')+
 note(l('Im Browser zum Home-Bildschirm hinzufügen. In der Liste zum Aktualisieren nach unten ziehen.','Add to Home Screen in your browser. Pull the list down to refresh.')))
 const toggle=$('#cache67'),limit=$('#cacheLimit'),msg=$('#cacheState67')
 const size=$('#size310'),clear=$('#clear310')
 function stats(d){
  if(!Number.isFinite(d.bytes)){size.textContent=l("Cache-Größe unbekannt","Cache size unavailable");clear.disabled=true;return}
  size.textContent=l('Volltext-Cache · ','Full-text cache · ')+(d.bytes<1024?d.bytes+' B':d.bytes<1048576?(d.bytes/1024).toFixed(1)+' KiB':(d.bytes/1048576).toFixed(2)+' MiB')
  clear.disabled=!d.bytes
 }
 clear.onclick=async()=>{
  if(!confirm(l('Nur zwischengespeicherte Volltexte löschen? Bei aktiver Vorabladung werden sie erneut geladen.','Clear cached full text? Pre-caching will refill it while enabled. Your articles stay in the library.')))return
  clear.disabled=true
  try{await request('library-options/cache','DELETE');stats(await request('library-options'));msg.textContent=l('Cache geleert','Cache cleared')}
  catch(e){clear.disabled=false;msg.textContent=e.message}
 }
 request('library-options').then(d=>{
  if(!toggle.isConnected)return
  stats(d)
  toggle.checked=d.cache===true;toggle.disabled=false;limit.value=d.perFeed??0;limit.disabled=!toggle.checked
  if(d.cache===null&&d.legacy){
   toggle.indeterminate=true
   msg.textContent=l('Einzelne Feeds aktiv. Umschalten ersetzt die bisherige Auswahl.','Some feeds enabled. Switching replaces your previous selection.')
  }
  limit.onchange=toggle.onchange=async()=>{
   if(!limit.checkValidity()){limit.value=d.perFeed??0;msg.textContent=l('Bitte eine ganze Zahl ab 0 wählen.','Enter a whole number from 0.');if(toggle.checked===d.cache)return}
   toggle.disabled=limit.disabled=true
   try{
    await request('library-options','PATCH',{cache:toggle.checked,perFeed:Number(limit.value)})
    stats(await request('library-options'));d.cache=toggle.checked;d.perFeed=Number(limit.value);limit.disabled=!toggle.checked
    msg.textContent=l('Gespeichert','Saved')
    const catalog=await request('catalog')
    if(toggle.isConnected)prepare(catalog)
   }catch{msg.textContent=l('Status prüfen. Einstellungen erneut öffnen.','Check status by reopening settings.');return}
   toggle.disabled=false
  }
 }).catch(()=>msg.textContent=l('Nicht verfügbar','Unavailable'))
 status54()
 for(const k of ['right','left'])$('#'+k+'54').onchange=e=>localStorage.setItem('rssparrow.'+k,e.target.value)
 if(s){
  for(const k of Object.keys(p))$('#'+k+'54').onchange=e=>{
   const now=shelf34()
   if(!own54(now))return
   const options=library54.prefs(now)
   options[k]=typeof p[k]==='boolean'?e.target.checked:Number(e.target.value)
   now.options=options;now.last=0;library54.write(now)
  }
  $('#sync54').onclick=async()=>{await sync49();await refresh54(true)}
  $('#clean54').onclick=async()=>{
   if(!confirm(l('Alle lokalen Kopien außer ausstehenden Änderungen löschen und Automatik pausieren?','Clear copies except pending changes and pause auto sync?')))return
   const now=shelf34()
   if(!own54(now))return
   now.items=now.items.filter(r=>r.after);now.options={...library54.prefs(now),auto:false};now.last=0
   library54.write(now);await library54.prune(now);offlinePage()
  }
 }
 $('#offline34').onclick=async()=>{
  try{
   if(s){
    if(!confirm(l('Lokale Artikel und ausstehende Änderungen löschen?','Clear local stories and pending changes?')))return
    localStorage.setItem(deviceKey310(me),'off')
    clearOffline34()
    const reg=await navigator.serviceWorker.getRegistration('/')
    if(reg?.active?.scriptURL===location.origin+'/sw.js'&&!(await reg.pushManager?.getSubscription()))await reg.unregister()
    if(!await navigator.serviceWorker.getRegistration('/'))await caches.delete('rssparrow-shell-63')
   }else{
    localStorage.setItem(deviceKey310(me),'on')
    await enableDevice310(me)
   }
   if(current>=0)draw(true)
   offlinePage();refresh54()
  }catch{notify(l('Offline-Speicher nicht verfügbar','Offline storage unavailable'))}
 }
}
function offlineButton34(a){
 if(!shelf34()||['premium','registration','consent'].includes(a.access_state)||book.items[a[0]].access_mode==='subscriber')return
 const b=document.createElement('button'),l=tr816
 b.textContent='↓';b.title=l('Offline speichern','Save offline');b.setAttribute('aria-label',b.title)
 b.onclick=async()=>{
  const s=shelf34(),lib=library54,p=lib.prefs(s)
  if(!own54(s))return
  if(busy54)return notify(l('Synchronisierung läuft','Sync in progress'))
  const text=(a.extracted&&!excerpt(current)&&$('#reader .fullArticle')?.innerText)||a.content
  if(!text)return notify(l('Kein Text verfügbar','No text available'))
  if(s.items.some(x=>x.id===a.id&&x.after)&&!confirm(l('Lokale Änderungen ersetzen?','Replace pending edits?')))return
  const row={manual:true,id:a.id,title:a.title,published:a.published,feed:a.feed,source:book.items[a[0]].name,before:[!!a.is_read,!!a.starred]}
  const rest=s.items.filter(x=>x.id!==a.id),previous=JSON.stringify(s)
  try{
   if(rest.length>=p.limit||lib.usage(rest)+lib.size(text)>p.mb*1048576)throw Error()
   await lib.put(s,row,text)
   if(previous!==JSON.stringify(shelf34()))return notify(l('Bitte erneut versuchen','Retry'))
   s.items=[row,...rest];lib.write(s);status54();notify(l('Offline gespeichert','Saved offline'))
  }catch{notify(l('Speicher- oder Artikellimit erreicht','Storage or story limit reached'))}
  finally{if(!busy54&&own54(s))await lib.prune(s).catch(()=>{})}
 }
 $('#articleMenu').before(b)
}
window.addEventListener('offline',()=>status54())
window.addEventListener('online',async()=>{await sync49();refresh54(true)})
document.addEventListener('visibilitychange',()=>{if(!document.hidden&&me)refresh54()})
let pulling54=false
async function refreshList54(){
 if(pulling54)return
 pulling54=true
 const rows=$('#rows')
 rows.setAttribute('aria-busy','true')
 try{
  await sync49()
  await select(filter,true)
  await refresh54()
  notify(tr816('Liste aktualisiert','List refreshed'))
 }finally{pulling54=false;rows.removeAttribute('aria-busy')}
}

function deviceKey310(owner){return 'rssparrow.offline.'+owner.id}
async function enableDevice310(owner){
    if(!window.indexedDB)throw Error()
    await navigator.serviceWorker.register('/sw.js')
    await Promise.race([navigator.serviceWorker.ready,new Promise((_,reject)=>setTimeout(reject,12000))])
    if(me!==owner||shelf34()||localStorage.getItem(deviceKey310(owner))==="off")return
    localStorage.setItem('rssparrow.shelf',JSON.stringify({owner:me.id,login:me.login,space:crypto.randomUUID(),lang:state.lang,items:[]}))
}
async function initDevice310(){
 const owner=me
 try{
  const mode=localStorage.getItem(deviceKey310(owner))
  if(!shelf34()&&(mode==='on'||mode!=='off'&&owner.deviceOffline===true)&&navigator.serviceWorker){
   await enableDevice310(owner)
   if(me===owner&&shelf34())notify(tr816('Offline-Kopien aktiv · Einstellungen → Offline lesen','Offline copies enabled · Settings → Offline reading'))
  }
  if(me===owner)await refresh54()
 }catch{status54()}
}
