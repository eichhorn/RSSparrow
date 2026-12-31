'use strict'

// Only a status comes back from the callback. Read account information from the
// authenticated API and never infer a successful connection from a fragment.
function instapaperReturn(){
 const result=/^#instapaper=(connected|denied|failed|expired)$/.exec(location.hash)
 if(!result)return ''
 history.replaceState(null,'','/')
 return result[1]
}

function instapaperDestination(raw,callback){
 const url=new URL(raw),params=url.searchParams
 const fields=['client_id','response_type','redirect_uri','state']
 if(url.origin!=='https://www.instapaper.com'||url.pathname!=='/oauth2/authorize'||
    url.username||url.password||url.hash||params.size!==fields.length||
    fields.some(field=>!params.get(field))||params.get('response_type')!=='code'||
    params.get('redirect_uri')!==callback)throw Error('Invalid Instapaper destination')
 return url.href
}

function instapaperAdmin(cfg){
 const tr=tr816
 const link=(url,de,en)=>'<a target="_blank" rel="noopener noreferrer" href="https://www.instapaper.com/developers/'+url+'">'+tr(de,en)+' ↗</a>'
 const register=link('applications/create','App bei Instapaper registrieren','Register an app at Instapaper')
 const guide=link('overview/authentication','OAuth-Anleitung','OAuth guide')
 const callback='<label for="ipCallback">'+tr('Callback-Adresse','Callback URI')+'</label>'+
  '<div class="ipCopy"><input readonly spellcheck="false" id="ipCallback" value="'+esc(cfg.callback)+'">'+
  '<button type="button" id="ipCopy">'+tr('Kopieren','Copy')+'</button></div><p class="ipCopied" role="status" id="ipCopied"></p>'
 const review='<details class="ipReview"><summary>'+tr('Weitere Konten zulassen','Allow other accounts')+'</summary>'+
  note(tr('Für weitere Instapaper-Konten musst du die App bei Instapaper zur Prüfung einreichen. Bis zur Freigabe funktioniert nur das Konto, das die App registriert hat.',
          'Submit the app for review at Instapaper to allow other accounts. Until approval, only the account that registered it can connect.'))+
  note(tr('Für die Prüfung müssen alle Callback-Adressen HTTPS und einen öffentlichen Domainnamen verwenden. Lokale Adressen und IPs sind nur im Modus „Owner Only“ möglich.',
          'For review, every callback needs HTTPS and a public domain name. Local addresses and IPs are only allowed in Owner Only mode.'))+guide+'</details>'
 if(cfg.configured)return '<details><summary>'+tr('Instapaper-App verwalten','Manage Instapaper app')+'</summary>'+
  callback+review+note(tr('Verbundene Konten','Connected accounts')+' · '+cfg.connections)+
  '<button type="button" class="danger" id="ipRemove">'+tr('App entfernen','Remove app')+'</button></details>'
 if(!cfg.storage)return note(tr('Für die Einrichtung benötigt der Server einen gültigen Schlüssel zur Verschlüsselung.','Setup requires a valid server encryption key.'))
 const stage=(number,de,en)=>'<div class="ipStep"><span>'+tr('Schritt '+number+' von 3','Step '+number+' of 3')+'</span><strong>'+tr(de,en)+'</strong></div>'
 return '<details class="ipSetup"><summary>'+tr('Instapaper für diese Instanz einrichten','Set up Instapaper for this instance')+'</summary>'+
  '<div class="ipGuide">'+
  '<div id="ipRegister" tabindex="-1">'+stage(1,'Eigene App registrieren','Register your own app')+
  note(tr('Registriere RSSparrow für diesen Server. Im Modus „Owner Only“ kannst du dein eigenes Instapaper-Konto sofort verbinden.',
          'Sign in to Instapaper and register RSSparrow for this server. If you are the only reader, you can connect your own account immediately in Owner Only mode.'))+
  note(tr('Sichere das Client Secret direkt beim Anlegen. Instapaper zeigt es nur einmal.',
                   'Save the client secret when you create the app. Instapaper only shows it once.'))+
  '<p>'+register+'</p>'+
  note(tr('Öffne dort die App-Einstellungen. Füge diese Adresse unverändert unter „Callback URIs“ ein und speichere sie.',
          'Edit the app at Instapaper. Paste this exact address into Callback URIs and save it.'))+
  callback+review+
  '<div class="ipActions"><button type="button" class="selected" id="ipNext">'+tr('Weiter zu den Zugangsdaten','Continue to credentials')+'</button></div></div>'+
  '<form id="ipCredentials" hidden method="dialog" autocomplete="off">'+stage(2,'App-Zugangsdaten speichern','Save app credentials')+
  note(tr('Übernimm beide Werte aus deiner Instapaper-App. Dein Server speichert sie verschlüsselt. Du brauchst hier weder dein Passwort noch einen persönlichen Zugriffstoken.',
          'Copy both values from your Instapaper app. This server encrypts them. You do not need your password or a personal access token here.'))+
  '<label>Client ID (Consumer Key)<input id="ipClient" maxlength="1024" required autocomplete="off" autocapitalize="none" spellcheck="false"></label>'+
  '<label>Client Secret (Consumer Secret)<input id="ipSecret" maxlength="1024" type="password" required autocomplete="off" spellcheck="false"></label>'+
  '<div class="ipActions"><button type="button" id="ipBack">'+tr('Zurück','Back')+'</button>'+
  '<button type="submit" class="selected">'+tr('App speichern','Save app')+'</button></div></form></div></details>'
}

function instapaperProgress(sync){
 const tr=tr816
 const time=Date.parse(sync.lastSuccess)
 const stamp=Number.isFinite(time)?tr('Letzter Abgleich','Last synced')+' · '+esc(absoluteStamp(time/1000,false)):
  sync.running?tr('Erster Import läuft …','Importing your reading list …'):tr('Noch kein erfolgreicher Abgleich','No successful sync yet')
 const totals=[Number(sync.linked||0)+tr(' verknüpft',' linked')]
 if(sync.pending)totals.push(Number(sync.pending)+tr(' ausstehend',' pending'))
 if(sync.skipped)totals.push(Number(sync.skipped)+tr(' nur lokal',' local only'))
 const issues={
  limited:tr('Instapaper begrenzt Anfragen. RSSparrow versucht es später erneut.','Instapaper is limiting requests. RSSparrow will retry later.'),
  retry:tr('Einige Änderungen stehen noch aus. RSSparrow versucht es erneut.','Some changes are pending. RSSparrow will retry.'),
  failed:tr('Abgleich fehlgeschlagen. RSSparrow versucht es erneut.','Sync failed. RSSparrow will retry.'),
  paused:tr('Abgleich pausiert. Prüfe die Verbindung und verbinde dein Konto bei Bedarf erneut.','Sync paused. Check the connection and reconnect your account if needed.')
 }
 const issue=!sync.running&&issues[sync.lastIssue]
 return '<strong>'+stamp+'</strong><small>'+totals.join(' · ')+'</small>'+
  (issue?'<small class="failed">'+esc(issue)+'</small>':'')
}

function instapaperSyncPanel(sync){
 const tr=tr816
 const disabled=sync.running||sync.lastIssue==='limited'?' disabled':''
 return '<div class="ipSyncPanel"><div class="ipSyncRow">'+
  '<span role="status" aria-atomic="true" id="ipSyncProgress">'+instapaperProgress(sync)+'</span>'+
  '<button type="button" class="selected" id="ipSync"'+disabled+'>'+
  (sync.running?tr('Abgleich läuft …','Syncing …'):tr('Jetzt abgleichen','Sync now'))+'</button></div>'+
  '<label class="ipInclude"><input type="checkbox" autocomplete="off" id="ipIncludeLocal"'+disabled+'>'+
  '<span>'+tr('Diesmal auch alle geeigneten Links aus „Später lesen“ an Instapaper senden.',
             'Also send all eligible links already in Read later to Instapaper this time.')+'</span></label></div>'
}

function instapaperPanel(cfg,result){
 const tr=tr816
 const connected=cfg.connected
 const admin=cfg.admin&&canAdmin()
 const finish=admin&&result==='saved'&&cfg.configured&&cfg.storage&&!connected
 const guide=finish?'<div class="ipStep"><span>'+tr('Schritt 3 von 3','Step 3 of 3')+'</span><strong>'+
   tr('Persönliches Konto verbinden','Connect your personal account')+'</strong></div>':''
 const messages={
  connected:connected?tr('Konto verbunden.','Account connected.'):tr('Keine aktive Verbindung.','No active connection.'),
  denied:tr('Verbindung abgebrochen.','Connection cancelled.'),
  failed:admin?tr('Verbindung fehlgeschlagen. Prüfe das Instapaper-Konto, die Callback-Adresse und die App-Zugangsdaten.','Could not connect. Check the Instapaper account, callback URI and app credentials.'):
    tr('Verbindung fehlgeschlagen. Versuche es erneut oder frage deine Administration nach der Freigabe.','Could not connect. Try again or ask your administrator about app approval.'),
  expired:tr('Verbindung abgelaufen. Bitte erneut verbinden.','Connection expired. Please reconnect.'),
  saved:tr('App gespeichert. Bis zur Freigabe durch Instapaper kann sich nur das Konto verbinden, das die App registriert hat.','App saved. Only the account that registered it can connect until Instapaper approves the app.'),
  disconnected:tr('Konto getrennt. Deine Artikel bleiben erhalten.','Disconnected. Your articles are unchanged.'),
  removed:tr('App entfernt. Alle Konten wurden getrennt.','App removed. All accounts were disconnected.')
 }
 const action=connected?'<button type="button" id="ipDisconnect">'+tr('Trennen','Disconnect')+'</button>':
  cfg.configured&&cfg.storage?'<button type="button" id="ipConnect" class="selected">'+
   (['expired','disconnected'].includes(result)?tr('Erneut verbinden','Reconnect'):tr('Verbinden','Connect'))+'</button>':''
 const label=cfg.storage?tr('Verbunden','Connected'):tr('Verbindung pausiert','Connection paused')
 const account=connected?'<small>'+label+(cfg.username?' · '+esc(cfg.username):'')+'</small>':''
 const ready=cfg.storage&&cfg.configured
 const sync=connected&&ready&&cfg.sync?instapaperSyncPanel(cfg.sync):''
 const info=!ready?tr('„Später lesen“ speichert deine Artikel lokal in RSSparrow.','Read later keeps your articles in RSSparrow.'):
  connected?tr('„Später lesen“ und Instapaper gleichen sich alle 15 Minuten in beide Richtungen ab.',
               'Read later and Instapaper sync both ways every 15 minutes.'):
  tr('Verbinde dein Konto, um deine Instapaper-Leseliste zu importieren. Neue Einträge in „Später lesen“ und Instapaper werden alle 15 Minuten in beide Richtungen abgeglichen.',
     'Connect to import your Instapaper reading list. New saves in Read later and Instapaper sync both ways every 15 minutes.')
 const how=cfg.storage&&cfg.configured&&!connected?
  note(tr('Melde dich bei Instapaper an und erlaube den Zugriff. Du kehrst automatisch hierher zurück.',
          'Select Connect to open Instapaper. Sign in there and allow access. You will return here automatically.')):''
 const details=ready?'<details><summary>'+tr('Was wird abgeglichen?','What gets synced?')+'</summary>'+
  note(tr('Deine Instapaper-Artikel aus der Leseliste und aus Ordnern findest du unter „Später lesen“. Archivierte Artikel findest du im Archiv.',
          'Find your Instapaper reading list and folder articles in Read later. Archived articles appear in Archive.'))+
  note(tr('Wenn du einen verknüpften Artikel aus „Später lesen“ entfernst, landet er im Instapaper-Archiv. Lesefortschritt, Favoriten und Erinnerungen bleiben lokal.',
          'Removing a linked article from Read later archives it in Instapaper. Reading progress, stars and reminders stay local.'))+
  note(tr('Dein Server sendet öffentliche Artikel-Links direkt an Instapaper. Bekannte Trackingparameter werden entfernt. Private, sensible oder abgelehnte Links bleiben nur in RSSparrow.',
          'Your server sends public article links directly to Instapaper. Known tracking parameters are removed. Private, sensitive or rejected links stay in RSSparrow.'))+'</details>':''
 const unavailable=!cfg.storage&&cfg.configured?tr('Der Server kann die Verbindung gerade nicht verwenden.','The connection is unavailable on this server.'):
  !cfg.configured&&!admin?tr('Die Administration muss Instapaper zuerst einrichten.','An administrator needs to set up Instapaper first.'):''
 return guide+'<div class="ipTitle">'+icon('bookmark')+'<span><strong>Instapaper</strong>'+account+'</span>'+action+'</div>'+
  note(info)+sync+how+details+(unavailable?note(unavailable):'')+(admin?instapaperAdmin(cfg):'')+
  '<p role="status" class="ipFeedback'+(result==='failed'?' failed':'')+'">'+esc(messages[result]||'')+'</p>'
}

// Only update the sync controls. Polling must not reset an open setup section,
// disclose a previous user's account or replace an article someone is reading.
function watchInstapaper(root,cfg,active,result){
 const tr=tr816,button=root.querySelector('#ipSync'),include=root.querySelector('#ipIncludeLocal')
 const progress=root.querySelector('#ipSyncProgress')
 const owner=me,version=epoch,selected=selection
 let sync=cfg.sync,refresh=sync.running||result==='connected',timer,revision=0
 const currentPanel=()=>active()&&root.querySelector('#ipSync')===button
 function stop(){clearTimeout(timer);revision++}
 dialog.addEventListener('close',()=>{
  stop()
  if(refresh&&!dialog.open&&owner===me&&version===epoch&&selected===selection&&
     (current<0||preview71)&&input.value.trim()===appliedQuery)select(filter,true).catch(report)
 },{once:true})
 function wait(ms){
  stop()
  const id=revision
  timer=setTimeout(()=>check(id),ms)
 }
 function busy(running){
  button.disabled=include.disabled=running||sync.lastIssue==='limited'
  button.textContent=running?tr('Abgleich läuft …','Syncing …'):tr('Jetzt abgleichen','Sync now')
 }
 async function check(id){
  if(id!==revision||!currentPanel())return
  if(document.hidden)return wait(5000)
  let next
  try{next=await request('instapaper')}
  catch{
   if(id!==revision||!currentPanel())return
   progress.textContent=tr('Status derzeit nicht verfügbar. Erneute Prüfung in Kürze.','Status unavailable. Checking again shortly.')
   busy(false)
   return wait(10000)
  }
  if(id!==revision||!currentPanel())return
  if(!next.connected||!next.storage||!next.sync||next.username!==cfg.username||next.revision!==cfg.revision){
   stop()
   return loadInstapaper(root,next.connected?'':'disconnected')
  }
  refresh ||= next.sync.running||next.sync.lastSuccess!==sync.lastSuccess||next.sync.linked!==sync.linked
  sync=next.sync
  const html=instapaperProgress(sync)
  if(progress.innerHTML!==html)progress.innerHTML=html
  busy(sync.running)
  wait(sync.running?2000:30000)
 }
 button.onclick=async()=>{
  if(button.disabled||!currentPanel())return
  stop()
  const id=revision,body=include.checked?{includeLocal:true}:{}
  include.checked=false
  busy(true)
  try{await request('instapaper/sync','POST',body)}
  catch{
   if(id!==revision||!currentPanel())return
   progress.textContent=tr('Abgleich nicht bestätigt. Bitte erneut prüfen.','Sync request unconfirmed. Please check again.')
   busy(false)
   return wait(10000)
  }
  if(id!==revision||!currentPanel())return
  refresh=true
  return check(id)
 }
 wait(sync.running?2000:30000)
 return {stop,resume:()=>wait(2000)}
}

async function loadInstapaper(root,result=''){
 const owner=me,tr=tr816,active=()=>root.isConnected&&dialog.open&&me===owner
 const find=selector=>root.querySelector(selector)
 let cfg
 try{cfg=await request('instapaper')}
 catch{
  if(!active())return
  root.innerHTML='<strong>Instapaper</strong>'+note(tr('Status nicht verfügbar. „Später lesen“ funktioniert weiterhin lokal.','Status unavailable. Read later still works locally.'))+
   '<button type="button">'+tr('Erneut versuchen','Retry')+'</button>'
  find('button').onclick=()=>loadInstapaper(root,result)
  return
 }
 if(!active())return
 root.innerHTML=instapaperPanel(cfg,result)
 const feedback=find('.ipFeedback')
 const watcher=find('#ipSync')&&watchInstapaper(root,cfg,active,result)
 if(result){root.focus({preventScroll:true});root.scrollIntoView({block:'nearest'})}
 async function run(task){
  watcher?.stop()
  const controls=[...root.querySelectorAll('button,input')].filter(el=>!el.disabled)
  controls.forEach(el=>el.disabled=true)
  feedback.classList.remove('failed')
  feedback.textContent=tr('Bitte warten …','Please wait …')
  try{
   const next=await task()
   if(active()&&next)await loadInstapaper(root,next)
  }catch(err){
   if(active()){
    watcher?.resume()
    feedback.classList.add('failed')
    feedback.textContent=tr('Aktion fehlgeschlagen. Bitte die Einstellungen erneut öffnen und prüfen.','Could not finish. Reopen settings to check the connection.')
   }
  }finally{controls.forEach(el=>el.disabled=false)}
 }
 const connect=find('#ipConnect'),disconnect=find('#ipDisconnect')
 if(connect)connect.onclick=()=>run(async()=>{
  const {url}=await request('instapaper/connect','POST',{})
  if(active()){
   const destination=instapaperDestination(url,cfg.callback)
   feedback.textContent=''
   location.assign(destination)
  }
 })
 if(disconnect)disconnect.onclick=()=>run(async()=>{
  await request('instapaper','DELETE',{})
  return 'disconnected'
 })
 const remove=find('#ipRemove')
 if(remove)remove.onclick=()=>{
  const count=cfg.connections
  if(!confirm(tr('Instapaper für die ganze Instanz entfernen? Alle verknüpften Konten werden getrennt ('+count+'). Gespeicherte Artikel bleiben erhalten.',
                 'Remove Instapaper for this entire instance? All linked accounts will be disconnected ('+count+'). Saved articles will be kept.')))return
  return run(async()=>{await request('admin/instapaper','DELETE',{revision:cfg.revision});return 'removed'})
 }
 const copy=find('#ipCopy'),copied=find('#ipCopied')
 if(copy)copy.onclick=async()=>{
  feedback.classList.remove('failed')
  try{
   await navigator.clipboard.writeText(cfg.callback)
   copied.textContent=tr('Adresse kopiert.','Address copied.')
  }catch{
   find('#ipCallback').select()
   copied.textContent=tr('Bitte die markierte Adresse kopieren.','Copy the selected address.')
  }
 }
 const form=find('form')
 if(form){
  const register=find('#ipRegister')
  const reset=()=>{
   form.reset()
   form.hidden=true
   register.hidden=false
   copied.textContent=''
  }
  find('#ipNext').onclick=()=>{
   register.hidden=true
   form.hidden=false
   feedback.textContent=''
   find('#ipClient').focus()
  }
  find('#ipBack').onclick=()=>{
   reset()
   feedback.textContent=''
   register.focus()
  }
  dialog.addEventListener('close',reset,{once:true})
  form.closest('details').ontoggle=e=>{if(!e.target.open)reset()}
  form.onsubmit=e=>{
   e.preventDefault()
   if(form.hidden)return
   const clientId=find('#ipClient').value.trim(),clientSecret=find('#ipSecret').value.trim()
   find('#ipSecret').value=''
   if(!clientId||!clientSecret){feedback.textContent=tr('Beide Felder ausfüllen.','Fill in both fields.');return}
   return run(async()=>{await request('admin/instapaper','PUT',{clientId,clientSecret});return 'saved'})
  }
 }
}
