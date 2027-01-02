'use strict'
let me,book,baseline,state={...defaults},entries=[],cursor,epoch=0,selection=0,searchTimer,poll,saveTimer,chain=Promise.resolve()
Object.assign(english,{'Weitere laden':'Load more','Original öffnen':'Open original','Abmelden':'Sign out','Aktualisieren':'Refresh','Abruf vorgemerkt':'Refresh queued','Vorschaubilder werden über RSSparrow geladen.':'Previews are loaded through RSSparrow.','Anmeldung fehlgeschlagen':'Sign-in failed','Fehler beim Speichern':'Could not save','Abruf fehlgeschlagen':'Fetch failed','Warte auf ersten Abruf':'Waiting for first fetch','Neu laden':'Reload','Abrufintervall (Sekunden)':'Poll interval (seconds)','Zurücksetzen':'Reset','Passwort':'Password','Instanzname':'Instance name','Mit Docker Compose konfigurieren':'Configure using Docker Compose','Bitte erneut laden':'Please reload','Anmeldung erforderlich':'Sign in required'})
Object.assign(english,{'Bitte zehn Sekunden zwischen Diagnosen warten.':'Wait ten seconds between diagnostics.','Bitte 30 Sekunden nach dem letzten Abruf warten.':'Wait 30 seconds after the last check.'})
const feedErrors={health_cooldown:'Bitte zehn Sekunden zwischen Diagnosen warten.',refresh_cooldown:'Bitte 30 Sekunden nach dem letzten Abruf warten.',no_feed:'Kein Feed gefunden. Versuche es mit dem direkten RSS- oder Atom-Link der Website.',empty_feed:'Dieser Feed enthält noch keine Artikel.',unreachable_feed:'Feed nicht erreichbar. Bitte prüfe die Adresse.',duplicate_feed:'Diese Feed-URL ist schon abonniert.',feed_busy:'Bitte versuche es gleich noch einmal.'}
Object.assign(english,{'Feed wird geprüft …':'Checking feed …','Kein Feed gefunden. Versuche es mit dem direkten RSS- oder Atom-Link der Website.':'No feed found. Try the direct RSS or Atom link from the website.','Dieser Feed enthält noch keine Artikel.':'This feed has no articles yet.','Feed nicht erreichbar. Bitte prüfe die Adresse.':'Cannot reach feed. Check the address.','Bitte versuche es gleich noch einmal.':'Please try again shortly.','Website oder Feed-URL':'Website or feed URL'})
Object.assign(feedErrors,{
 feed_encoding:'Die Zeichenkodierung des Feeds ist ungültig oder wird nicht unterstützt.',
 feed_too_large:'Der Feed überschreitet das Limit von 2 MB. Versuche einen kleineren Themenfeed.',
 invalid_feed:'Der Feed enthält ungültige Daten. Versuche einen anderen Feed des Anbieters.'
})
Object.assign(english,{
 [feedErrors.feed_encoding]:'The feed has an invalid or unsupported character encoding.',
 [feedErrors.feed_too_large]:'The feed exceeds the 2 MB limit. Try a smaller topic feed.',
 [feedErrors.invalid_feed]:'The feed contains invalid data. Try another feed from this publisher.'
})
function report(err){
 const out=$('dialog[open] .problem,dialog[open] .feedback')
 if(out)out.textContent=err.message
 else notify(err.message)
}
window.onunhandledrejection=e=>{e.preventDefault();report(e.reason)}
function signOut(){
 closeGuide25()
 hidePreview35()
 clearOffline34()
 const refreshLogin=!!me
 resetAlerts17();resetSearches();forgetUndo();stopReading();cancelArticle();
 epoch++;selection++;clearInterval(poll);clearTimeout(saveTimer);clearTimeout(searchTimer)
 feedVisit=null;pendingReads.clear()
 preview71=null;me=null;entries=[];book=baseline=null;current=-1;visible=[];input.value=''
 dialog.close();dialog.replaceChildren()
 for(const id of ['#reader','#rows','nav','#heading'])$(id).replaceChildren()
 body.className='';body.dataset.pane='list';$('#find').hidden=true
 publicTheme308();$('#app').hidden=true;$('#signin').hidden=false
 if(refreshLogin)location.reload()
}
async function request(path,method='GET',data){
 const res=await fetch('/api/v1/'+path,{method,keepalive:path.endsWith('/position')||path.endsWith('/activity'),headers:{'Content-Type':'application/json'},body:JSON.stringify(data),cache:'no-store'})
 if(!res.ok){
  if(res.status===401)signOut()
  if(path.startsWith('admin/inboxes/')||path.endsWith('/mail')||path==='admin/mail/test'||path==='admin/mail'){
   const response=await res.json().catch(()=>({}))
   throw Object.assign(Error('SMTP'),{code:response.error})
  }
  if(res.status===422||res.status===429){const data=await res.json();if(data.error==='choose_feed')throw Object.assign(Error(tr816('Feed auswählen','Choose a feed')),{choices:data.choices})
   if(data.error==='invalid_rule')throw Error(tr816('Bitte eine Quelle oder Suchanfrage und einen eindeutigen Namen angeben.','Choose a source or a query and a unique name.'))
   if(data.error==='invalid_search')throw Object.assign(Error(tr816('Suchanfrage prüfen. Beispiel: title:Linux is:unread','Check query syntax. Example: title:Linux is:unread')),{syntax:true})
   if(feedErrors[data.error])throw Error(t(feedErrors[data.error]))}
  throw Error(t(res.status===401?'Anmeldung fehlgeschlagen':res.status===409?'Bitte erneut laden':res.status===403?'Keine Berechtigung':'Fehler beim Speichern'))
 }
 return res.json()
}
function save(immediate=false){
 clearTimeout(saveTimer)
 const owner=me,payload=structuredClone(state)
 const enqueue=()=>{
  const pending=chain.then(()=>owner&&me===owner&&request('me','PATCH',payload))
  chain=pending.catch(err=>{if(me===owner)report(err)})
  return pending
 }
 if(immediate===true)return enqueue()
 saveTimer=setTimeout(enqueue,180)
}
const groupID=name=>'g'+encodeURIComponent(name).replaceAll("'","%27")
function prepare(data){
 healthNotifications(data.items)
 const names=new Set(data.groups)
 for(const f of data.items)for(const g of f.groups)names.add(g)
 book={adPolicy:data.ad_policy||"off",archived:data.archived||0,snoozed:data.snoozed||0,revision:data.revision,serial:0,groups:[...names].map(name=>({id:groupID(name),name})),items:data.items.map(f=>({...f,key:f.id,id:'f'+f.id,groups:f.groups.map(groupID)}))}
 if(state.feedOrder)pruneFeedOrder()
 baseline=structuredClone(book)
}
function payload(b){
 const names=new Map(b.groups.map(g=>[g.id,g.name]))
 return b.items.map(f=>f.removed?{id:f.key,removed:true}:{id:f.key||0,name:f.name,url:f.url,groups:f.groups.map(id=>names.get(id)),muted:f.muted,priority:f.priority,precache:!!f.precache,ad_override:f.ad_override||'inherit',cleanup:f.cleanup||'off',icon:f.iconUpload})
}
async function done(next,tab,onSaved){
 const old=payload(baseline),items=payload(book).filter((f,i)=>JSON.stringify(f)!==JSON.stringify(old[i]))
 const name=book.groups.find(g=>g.id===next)?.name
 const owner=me
 dialog.inert=true
 try{
  const result=await request('catalog','PATCH',{revision:book.revision,groups:book.groups.map(g=>g.name),items})
  if(owner!==me)return
  onSaved?.()
  if(next?.startsWith('@'))next='f'+result.created[0]
  if(name)next=groupID(name)
  clearSearch()
  await select(next)
  if(tab)manage(tab)
  else dialog.close()
  notify(t('Änderungen gespeichert'))
 }catch(err){
  if(me===owner){book=structuredClone(baseline);if(dialog.open&&$('#editFeed')){if(err.choices)showFeedChoices(err.choices);else problem(err.message);return}dialog.close();await select('Alle Artikel')}
  throw err
 }finally{dialog.inert=false}
}
const chronological71=f=>['Alle Artikel','Ungelesen',loose].includes(f)||/^f\d+$/.test(f)||f.startsWith('g')
let preview71=null
// A visit belongs to one open feed in this tab. Searches use the full library
// scope and never add results to the visit. A new visit starts unread-only.
let feedVisit=null
const pendingReads=new Set()
async function writeRead(pending){
 pendingReads.add(pending)
 try{return await pending}finally{pendingReads.delete(pending)}
}
function query(f,visit=feedVisit){
 const q=new URLSearchParams()
 if(state.aiGroups)q.set('aiGroups','1')
 if(!state.noClusters)q.set('cluster','1')
 if(state.copies!=='off')q.set('group',state.copies||'smart')
 if(f==='archive'||f==='snoozed')q.set('view',f)
 if(chronological71(f))q.set('sort',state.oldest?'oldest':'newest')
 if(f==='Ungelesen'){
  q.set('view','unread')
  q.set('noise',state.noise?(state.dailyLimit||20):0)
 }
 if(f==='updated'||f==='recent')q.set('view',f)
 if(f==='Favoriten')q.set('view','starred')
 if(f===loose)q.set('loose','1')
 if(/^f\d+$/.test(f)){
  q.set('feed',f.slice(1))
  if(!input.value.trim()&&!(visit?.id===f&&visit.all))q.set('view','unread')
 }
 if(f.startsWith('g'))q.set('folder',decodeURIComponent(f.slice(1)))
 if(input.value.trim()){q.set('q',input.value.trim());q.set('zone',searchZone())}
 return q
}
function retainedArticles(q,visit=feedVisit){
 if(visit?.ids.size&&q.get('view')==='unread'&&'f'+q.get('feed')===visit.id)
  return [...visit.ids]
}
function articlePage(q,visit=feedVisit){
 const keep=retainedArticles(q,visit)
 return keep?request('articles/visit?'+q,'POST',{keep}):request('articles?'+q)
}
function rememberFeedRows(page){
 if(feedVisit&&!feedVisit.all&&!appliedQuery)for(const row of page.items)feedVisit.ids.add(row.id)
}
function appendPage(page){
 rememberFeedRows(page)
 const index=new Map(book.items.map((f,i)=>[f.key,i]))
 const existing=new Set(entries.map(a=>a.id))
 for(const row of page.items)if(index.has(row.feed)&&!existing.has(row.id))entries.push(Object.assign([index.get(row.feed),esc(row.title),esc(row.summary)],row))
 cursor=page.before
 copyOrder()
}
async function select(f,background=false,showAll){
 const version=++epoch
 selection++
 const visit=!/^f\d+$/.test(f)?null:
  feedVisit?.id===f&&showAll===undefined?feedVisit:{id:f,all:!!showAll,ids:new Set()}
 const params=query(f,visit)
 if(pendingReads.size){
  await Promise.allSettled([...pendingReads])
  if(version!==epoch||!me)return
 }
 let data,page
 try{[data,page]=await Promise.all([request('catalog'),articlePage(params,visit)])}
 catch(err){
  if(version!==epoch||!me)return
  if(!err.syntax)throw err
  $('#queryError').textContent=err.message;$('#queryError').hidden=false
  preview71=null;appliedQuery='';entries=[];visible=[];current=-1;cursor=null;draw(true);return
 }
 if(version!==epoch||!me||background&&(dialog.open||current>=0&&!preview71))return
 $('#queryError').hidden=true
 appliedQuery=params.get('q')||''
 prepare(data)
 if(!['Alle Artikel','Ungelesen','Favoriten','recent','updated','archive','snoozed',loose].includes(f)&&!book.items.some(x=>x.id===f)&&!book.groups.some(x=>x.id===f))return select('Alle Artikel')
 feedVisit=visit
 preview71=null;temporaryFull=null;filter=f;current=-1;entries=[];appendPage(page)
 if(!background){body.dataset.pane='list';$('#rows').scrollTop=0}
 draw(true)
 firstArticle71()
}
// A passive selection must not consume unread items, acknowledge revisions
// or start the reading clock while the user is browsing sources.
function firstArticle71(){
 if(!me||current>=0||!visible.length||matchMedia('(max-width:720px)').matches)return
 openEntry(visible[0],true).catch(report)
}
function engage71(){
 const a=preview71
 if(!a||entries[current]!==a)return
 preview71=null
 if(!readingClock)startClock(a)
 acknowledge71(current,a)
}
function acknowledge71(i,a){
 if(a.edition&&a.opened_edition!==a.edition)request('articles/'+a.id+'/opened','POST',{edition:a.edition}).catch(report)
 if(state.autoRead&&!a.is_read)return changeFlag(i,'read',true).catch(report)
}
async function more(open=false){
 if(input.value.trim()!==appliedQuery)return
 if(!cursor)return
 const version=epoch,first=entries.length,before=cursor,q=query(filter)
 q.set('before',before)
 const page=await articlePage(q)
 if(version!==epoch||before!==cursor)return
 appendPage(page);draw()
 if(open&&entries.length>first)await openEntry(first)
}
async function openEntry(i,passive=false){
 if(!visible.includes(i))return
 if(!passive){rememberQuery();preview71=null}
 const version=++selection,a=entries[i]
 let detail
 try{detail=await request('articles/'+a.id)}
 catch(err){
  if(version!==selection||entries[i]!==a)return
  if(!passive)throw err
  detail={content:a.summary}
  notify(tr816('Artikel konnte nicht geladen werden. Vorschau wird angezeigt.','Could not load article. Showing preview.'))
 }
 if(version!==selection||entries[i]!==a)return
 if(current!==i)temporaryFull=null
 if(a.edition!==detail.edition)delete a.extracted
 Object.assign(a,detail);a[1]=esc(a.title);current=i
 preview71=passive?a:null
 if(!passive)body.dataset.pane='article'
 draw(true)
 if(!passive){
  $('.row.selected')?.scrollIntoView({block:'nearest'})
  await acknowledge71(i,a)
 }
}
async function changeFlag(i,action,automatic=false){
 const a=entries[i]
 if(!a)return
 const prop=action==='read'?'is_read':'starred'
 const pending=request('articles/'+a.id,'PATCH',{[prop]:!a[prop]})
 const flags=await (action==='read'?writeRead(pending):pending)
 if(entries[i]!==a)return
 const feed=book.items[a[0]]
 if(!a.archived&&!isLater21(a))feed.unread+=a.is_read-flags.is_read;feed.stars+=flags.starred-a.starred
 Object.assign(a,flags);if(saved.items.length)refreshSearches()
 if(!automatic)rememberUndo(flags.undo,action==='read'?(a.is_read?tr816('Gelesen','Read'):tr816('Ungelesen','Unread')):(a.starred?tr816('Favorit hinzugefügt','Starred'):tr816('Favorit entfernt','Unstarred')))
 if(filter==='Favoriten'&&!a.starred)return select(filter)
 draw()
 if(!automatic)pulse70(i,action)
}
async function markRead(){
 dialog.close()
 if(!entries.length||appliedQuery!==input.value.trim())return
 const version=epoch,owner=me
 const q=query(filter);q.set('through',entries[0].watermark||entries[0].id)
 const result=await writeRead(request('articles/read?'+q,'POST'))
 if(me!==owner)return
 if(saved.items.length)refreshSearches()
 if(result.count)rememberUndo(result.undo,result.count+' · '+t('Als gelesen markiert'),true)
 else notify(tr816('Keine ungelesenen Artikel','No unread articles'))
 if(version===epoch)await select(filter)
}
function applyBrand(){
 const title=me.instance.title
 document.title=$('#appName').textContent=$('#signin h1').textContent=title
 const suffix='?theme='+activeTheme()+'&v='+Date.now()
 $('#appIcon').src=$('#signin img').src=$('#touchIcon').href='/api/v1/icon/app'+suffix
 $('#tabIcon').href='/api/v1/icon/tab'+suffix
}
async function start(instapaperResult=''){
 me=await request('me')
 state={...defaults,closed:[],onlineIcons:false,theme:'auto',size:18,font:'Georgia,serif',...me.preferences}
 checkOffline34();await sync49()
 applyBrand()
 await select('Alle Artikel');refreshSearches();checkAlerts17()
 $('#signin').hidden=true;$('#app').hidden=false
 resumeAdmin25();initDevice310()
 if(instapaperResult)readingPage(instapaperResult)
 if(location.hash==='#notifications'){history.replaceState(null,'','/');notices55()}
 clearInterval(poll)
 poll=setInterval(async()=>{
  if(!me||!navigator.onLine)return
  refresh54()
  if(!document.hidden||desktop17)checkAlerts17()
  if(document.hidden||dialog.open||!$("#guide25").hidden||current>=0&&!preview71)return
  refreshSearches()
  const version=epoch,data=await request('catalog')
  if(version===epoch&&!dialog.open&&(current<0||preview71)&&me&&(entries.some(a=>a.index_pending)||(data.snoozed||0)!==book.snoozed||(data.archived||0)!==book.archived||data.revision!==book.revision||data.items.some((x,i)=>x.access_stamp!==book.items[i]?.access_stamp||x.access_mode!==book.items[i]?.access_mode||x.checked!==book.items[i]?.checked||x.unread!==book.items[i]?.unread)))await select(filter,true)
 },20000)
}
async function boot(){
 if(!me)publicTheme308()
 const result=instapaperReturn()
 const config=await request('public')
 document.title=$('#signin h1').textContent=config.title
 $('#signin > a').hidden=!config.oidc
 const accountLink=config.local&&/^#account=(reset|invite|signup|verify)\.[A-Za-z0-9_-]+$/.test(location.hash)
 loginForm25(config)
 if(accountLink||config.setup||config.setupOIDC){
  $('#signin').hidden=false
  if(config.setup)$('#name25').focus()
  if(config.setupOIDC&&location.search==='?login=failed'){
   $('#loginError25').textContent=tr816('Anmeldung fehlgeschlagen. Prüfe, ob dein Konto zur Administratorgruppe gehört.','Sign-in failed. Check that you belong to the administrator group.')
   history.replaceState(null,'','/')
  }
  return
 }
 try{await start(result)}catch(e){
  if($('#signin').hidden)throw e
  if(result)$('#loginError25').textContent=tr816('Bitte erneut anmelden und Instapaper unter Lesen prüfen.','Sign in again and check Instapaper under Reading.')
 }
 if(location.search==='?login=failed'){history.replaceState(null,'','/');notify(t('Anmeldung fehlgeschlagen'))}
}
