Object.assign(english,{'Sicherungen':'Backups','Zeitplan und Verlauf':'Schedule and history'})
Object.assign(english,{'Meine Daten':'My data','Import und Export':'Import and export'})
function portablePage(){
 const l=tr816
 settingsFrame('portable','<p>'+l('Enthält private Feed-URLs, Artikel, Lesedaten, Regeln und Einstellungen. Datei geschützt aufbewahren.','Contains private feed URLs, stories, activity, rules and preferences. Keep the file private.')+'</p><p><a href="/api/v1/portable" download>↓ RSSparrow-library.json</a></p><h3>'+l('In leere Bibliothek importieren','Import into empty library')+'</h3><p>'+l('Ersetzt persönliche Einstellungen. Prüfe, ob du den enthaltenen Quellen vertraust.','Replaces preferences. Only import sources you trust.')+'</p><input type="file" id="libraryFile" accept=".json"><p id="filePreview"></p><button disabled id="importLibrary">'+l('Import bestätigen','Confirm import')+'</button>')
 let data,preview=false
 const submit=$('#importLibrary')
 $('#libraryFile').onchange=async e=>{
  preview=false; submit.textContent=l("Import prüfen","Validate import"); submit.disabled=true
  try{
   const f=e.target.files[0];if(!f||f.size>128*1024*1024)throw Error()
   data=JSON.parse(await f.text())
   if(data.version!==1||!Array.isArray(data.feeds)||!Array.isArray(data.articles))throw Error()
   $('#filePreview').textContent=data.feeds.length+' Feeds · '+data.articles.length+l(' Artikel',' articles')
   submit.disabled=false
  }catch{$('#filePreview').textContent=l('Ungültige Datei oder über 128 MiB','Invalid file or larger than 128 MiB')}
 }
 submit.onclick=async()=>{submit.disabled=true;$('#libraryFile').disabled=true;try{
  if(!preview){
   await request('portable?preview=1','POST',data)
   preview=true
   $('#filePreview').textContent+=' · ✓ '+l('Probelauf erfolgreich. Noch nichts übernommen.','Dry run passed. No changes applied.')
   submit.textContent=l('Import bestätigen','Confirm import')
   submit.disabled=false
   return
  }
  await request('portable','POST',data);location.reload()}catch{$('.feedback').textContent=l('Import fehlgeschlagen. Prüfe Datei und leere Zielbibliothek.','Import failed. Check file and empty destination.');submit.disabled=false}finally{$('#libraryFile').disabled=false}}
}
function backupHistory30(data){
 const {runs,schema,mounted,recent}=data,l=tr816
 const title=l('Wiederherstellung','Restore')
 return '<h3>'+l('Speicherort und Wiederherstellung','Storage and recovery')+'</h3>'+
 note(l('Das Docker-Volume archives enthält unter /backups die mit age verschlüsselte Datenbank aller Nutzer. Downloads enthalten keinen Schlüssel. Sichere backup-key und die Instanz-Secrets getrennt.','The archives Docker volume stores the age-encrypted database for all users at /backups. Downloads contain no key. Back up backup-key and deployment secrets separately.'))+
 note(l('Sitzungen, Volltextcache und Sicherungsverlauf sind ausgenommen. Nur geprüfte Archive lassen sich herunterladen.','Sessions, cached extracts and backup history are excluded. Only verified archives can be downloaded.'))+
 '<h3>'+l('Verlauf','History')+'</h3>'+
 (runs.length?'':note(l('Noch keine Sicherungen.','No backups yet.')))+runs.map(x=>{
  const name=esc(x.filename),ok=x.status==='verified'
  const duration=x.finished?' · '+Math.ceil((Date.parse(x.finished)-Date.parse(x.started))/1000)+' s':''
  const size=x.bytes?' · '+Math.ceil(x.bytes/1024)+' KiB':''
  const download=!mounted?note(l('Das API-Volume /backups fehlt.','API volume /backups is missing.')):
   !recent?'<button type="button" class="renew30">'+l('Zum Download erneut anmelden','Sign in again to download')+'</button>':
   '<a download href="/api/v1/admin/backups/'+Number(x.id)+'">↓ '+l('Verschlüsselt herunterladen','Download encrypted backup')+'</a>'
  return '<section><strong>'+esc(time30(x.started))+'</strong> · '+esc(x.status)+size+duration+
   '<small>'+name+' · Schema '+x.schema_version+' / '+schema+'</small>'+
   (ok?download+'<details><summary>'+title+'</summary>'+
    note(l('Nur vertrauenswürdige Archive verwenden. Mit dem Originalschlüssel und der Backup-Compose-Konfiguration zuerst prüfen. Dann eine separate leere Datenbank rssparrow_restore_test für den Benutzer rssparrow anlegen.','Use trusted archives only. Inspect with the original key and the backup Compose configuration. Then create a separate empty rssparrow_restore_test database owned by rssparrow.'))+
    '<code>docker compose run --rm --no-deps backup inspect '+name+'</code><code>docker compose run --rm --no-deps -e PGDATABASE=rssparrow_restore_test backup restore '+name+'</code>'+
    note(l('Vor dem Umschalten Konten und Schema prüfen. Der Zeitplan muss neu eingerichtet werden.','Verify accounts and schema before switching databases. Reconfigure scheduling after recovery.'))+'</details>':'')+'</section>'
 }).join('')
}

function progress30(el,data){
 const l=tr816,run=data.runs.find(x=>x.status==='running')
 if(!run&&!data.plan.requested){el.hidden=true;return}
 el.hidden=false
 const times=data.runs.filter(x=>x.status==='verified'&&x.finished).slice(0,5).map(x=>(Date.parse(x.finished)-Date.parse(x.started))/1000).sort((a,b)=>a-b)
 const estimate=times[Math.floor(times.length/2)]
 const elapsed=run?Math.max(0,(Date.parse(data.now)-Date.parse(run.started))/1000):0
 const predicting=run&&estimate>elapsed
 const text=!run?l('In Warteschlange · Dienst prüft alle 10 Sekunden','Queued · worker checks every 10 seconds'):
  l('Datenbank sichern und prüfen','Backing up and verifying')+' · '+Math.floor(elapsed)+' s · '+
  (predicting?l('noch ca. ','about ')+Math.ceil(estimate-elapsed)+l(' s (Schätzung)',' s left (estimate)'):
   l('Restzeit unbekannt','Remaining time unknown'))
 el.innerHTML='<span>'+text+'</span><progress aria-label="'+text+'" '+(predicting?'value="'+elapsed+'" max="'+estimate+'"':'')+'></progress>'
}

async function backupPage(){
 const l=tr816
 settingsFrame('backup','<div class="settingsStack" id="backup30">…</div>')
 const box=$('#backup30')
 let data
 try{data=await request('admin/backups')}catch(err){if(box.isConnected)box.textContent=err.message;return}
 const {plan,online,runs}=data
 if(!box.isConnected)return
 box.innerHTML='<p>'+l('Verschlüsselte PostgreSQL-Sicherungen','Encrypted PostgreSQL backups')+' · '+(online?'Online':'Offline')+'</p>'+
 '<label class="settingRow">'+l('Intervall','Interval')+'<select id="every30">'+[0,6,12,24,168].map(h=>'<option value="'+h+'">'+(h?h+' h':l('Aus','Off'))+'</option>').join('')+'</select></label>'+
 '<label class="settingRow">'+l('Kopien behalten','Copies to keep')+'<input id="keep30" type="number" min="1" max="90" value="'+plan.retain+'"></label><div class="actionBar">'+button('Speichern','save','selected')+button(l('Jetzt sichern','Back up now'),'start')+button('Aktualisieren','reload')+'</div>'+
 '<section id="progress30" role="status"></section><section id="history30"></section>'
 const progress=$('#progress30'),historyBox=$('#history30')
 function historyView(result){
  historyBox.innerHTML=backupHistory30(result)
  historyBox.querySelectorAll('.renew30').forEach(b=>b.onclick=()=>renewAdmin25('backup'))
 }
 historyView(data)
 progress30(progress,data)
 $('#every30').value=plan.hours
 const saved=box.querySelector('[data-action=save]'),start=box.querySelector('[data-action=start]')
 const reload=box.querySelector('[data-action=reload]'),keep=$('#keep30'),every=$('#every30')
 keep.required=true
 let running=plan.requested||runs[0]?.status==='running'
 start.disabled=!online||running
 let dirty=false,busy=false
 every.onchange=keep.oninput=()=>{dirty=true}
 async function update(method,payload){
  if(busy)return
  busy=true
  saved.disabled=start.disabled=reload.disabled=every.disabled=keep.disabled=true
  try{
   await request('admin/backups',method,payload)
   if(box.isConnected&&dialog.open)await backupPage()
  }catch(err){
   if(!box.isConnected||!dialog.open)return
   busy=saved.disabled=reload.disabled=every.disabled=keep.disabled=false
   start.disabled=!online||running
   feedback(err.message,true)
  }
 }
 saved.onclick=()=>{if(keep.reportValidity())update('PUT',{hours:+every.value,retain:+keep.value})}
 start.onclick=async()=>{
  if(dirty&&!confirm(l('Ungespeicherte Änderungen verwerfen und jetzt sichern?','Discard unsaved changes and back up now?')))return
  await update('POST')
 }
 reload.onclick=backupPage
 async function pollRun(){
  if(!box.isConnected||!dialog.open||busy)return
  try{
   const next=await request('admin/backups')
   if(!box.isConnected||busy||!dialog.open)return
   progress30(progress,next)
   running=next.plan.requested||next.runs[0]?.status==='running'
   if(!running){
    historyView(next)
    start.disabled=!next.online
    feedback(next.runs[0]?.status==='verified'?l('Sicherung geprüft.','Backup verified.'):l('Sicherung fehlgeschlagen.','Backup failed.'),next.runs[0]?.status!=='verified')
    return
   }
   if(Date.parse(next.now)-Date.parse(next.plan.heartbeat)>31*60000)throw Error(l('Dienst antwortet nicht. Bitte aktualisieren.','Worker unresponsive. Refresh to retry.'))
   setTimeout(pollRun,1000)
  }catch(err){if(box.isConnected){progress.hidden=true;feedback(err.message,true)}}
 }
 if(running)setTimeout(pollRun,1000)
}
const time30=s=>absoluteStamp(Date.parse(s)/1000,false)
Object.assign(english,{'Newsletter':'Newsletters','E-Mail importieren':'Import email'})
function newsletterPage(){
 const l=tr816
 settingsFrame('newsletter','<p>'+l('Newsletter als Artikel im gemeinsamen Posteingang lesen. Anhänge und externe Bilder werden verworfen.','Read newsletters alongside your feeds. Attachments and remote images are discarded.')+'</p><p><input type="file" id="eml32" accept=".eml,message/rfc822"></p><button id="submit32">'+l('Importieren','Import')+'</button>')
 const upload=$('#eml32').parentElement
 upload.insertAdjacentHTML('beforebegin','<form id="inbox67"><label class="settingRow">'+l('Newsletter-Adresse','Newsletter address')+'<input type="email" name="address" maxlength="254" disabled></label>'+note(l('Vorhandenes Postfach oder Alias nutzen. IMAP unter Administration → Mailversand einrichten. Leer lassen, um alle Nachrichten des Importordners zu übernehmen.','Use an existing mailbox or alias. Configure IMAP under Administration → Mail delivery. Leave blank to import every message from the configured folder.'))+'<button disabled>'+t('Speichern')+'</button><p role="status"></p></form><h3>'+l('Datei importieren','Import file')+'</h3>')
 const history=document.createElement('details')
 $('#inbox67').after(history)
 history.insertAdjacentHTML('beforebegin','<label class="settingRow">'+l('Favicons der Absenderdomains abrufen','Fetch sender domain icons')+'<input type="checkbox" id="senderIcons69"></label>'+note(l('Optional. RSSparrow kontaktiert dafür die Domain aus dem From-Feld.','Optional. RSSparrow contacts the domain in the From header.')))
 switches()
 $('#senderIcons69').checked=!!state.senderIcons
 $('#senderIcons69').onchange=e=>{state.senderIcons=e.target.checked;save()}
 request('newsletter-inbox').then(d=>{history.innerHTML='<summary>IMAP · '+(d.active?l('Aktiv','Active'):l('Aus','Off'))+'</summary>'+inboxHistory69(d.history)
 if(canAdmin()){const b=document.createElement('button');b.textContent=l('IMAP einrichten','Configure IMAP');b.onclick=imapPage69;history.append(b)}
 }).catch(()=>history.textContent=l('Abrufstatus nicht verfügbar','Fetch status unavailable'))
 const inbox=$('#inbox67'),field=inbox.elements.address,save=inbox.querySelector('button'),status=inbox.querySelector('[role=status]')
 request('library-options').then(d=>{field.value=d.address;field.disabled=save.disabled=false}).catch(()=>status.textContent=l('Nicht verfügbar','Unavailable'))
 inbox.onsubmit=async e=>{
  e.preventDefault();field.disabled=save.disabled=true
  try{await request('library-options','PATCH',{address:field.value.trim()});status.textContent=l('Gespeichert','Saved')}
  catch{status.textContent=l('Adresse prüfen','Check address')}
  finally{field.disabled=save.disabled=false}
 }
 $('#submit32').onclick=async()=>{
  const file=$('#eml32').files[0]
  if(!file||file.size>2000000)return notify(l('EML bis 2 MB auswählen','Select an EML up to 2 MB'))
  const res=await fetch('/api/v1/newsletters',{method:'POST',headers:{'Content-Type':'message/rfc822'},body:file})
  if(res.ok)location.reload()
  else notify(l('Import fehlgeschlagen','Import failed'))
 }
}
function isRelease33(url){
 return /^https:\/\/github\.com\/[^/]+\/[^/]+\/releases\.atom$/i.test(url) ||
  /^https:\/\/gitlab\.com\/(?:[A-Za-z0-9._-]+\/){2,}-\/tags\?format=atom$/i.test(url)
}
function tags33(a){
 const text=a.title+' '+a.content,tags=[]
 if(/\b(CVE-\d+|security|vulnerabilit\w*|GHSA-|Sicherheit\w*)/i.test(text))tags.push('Security')
 if(/breaking changes?|incompatible|requires migration/i.test(text))tags.push('Breaking')
 if(/\b(alpha|beta|rc|pre-release|preview)\d*\b/i.test(a.title))tags.push('Preview')
 if(/new features?|enhancements?|what.s new/i.test(text))tags.push('Features')
 return tags.length?tags:['Release']
}
Object.assign(english,{'Offline lesen':'Offline reading','Auf diesem Gerät':'On this device'})
let hint35,timer35
function hidePreview35(){clearTimeout(timer35);hint35?.remove()}
function preview35(e){
 const link=e.target.closest?.('#reader a[href]')
 if(!link||!/^https?:$/.test(link.protocol))return
 hidePreview35()
 timer35=setTimeout(()=>{
  if(!link.isConnected)return
  hint35=document.createElement('div')
  hint35.className='hint35'
  hint35.textContent=link.hostname+'\n'+link.pathname
  document.body.append(hint35)
  const rect=link.getBoundingClientRect()
  hint35.style.left=Math.max(8,Math.min(rect.left,innerWidth-hint35.offsetWidth-8))+'px'
  hint35.style.top=(rect.bottom+hint35.offsetHeight+12<innerHeight?rect.bottom+6:Math.max(4,rect.top-hint35.offsetHeight-6))+'px'
 },400)
}
for(const type of ['mouseover','focusin'])document.querySelector('#reader').addEventListener(type,preview35)
for(const type of ['mouseout','focusout','scroll','click'])document.querySelector('#reader').addEventListener(type,hidePreview35)

let syncing49=false
async function sync49(){
 const s=shelf34()
 if(syncing49||!me||!s||s.owner!==me.id||s.login!==me.login)return
 syncing49=true
 try{
  for(const item of s.items.filter(x=>x.after)){
   if(me?.id!==s.owner||shelf34()?.owner!==s.owner)break
   if(item.conflict)continue
   const {synced,missing}=await request('offline/'+item.id,'POST',{owner:s.owner,before:item.before,after:item.after})
   const now=shelf34(),row=now?.items.find(x=>x.id===item.id)
   if(now?.owner!==s.owner||!row||JSON.stringify(row.after)!==JSON.stringify(item.after))continue
   if(synced){row.before=row.after;delete row.after;delete row.conflict}
   else row.conflict=missing?"missing":"changed"
   localStorage.setItem('rssparrow.shelf',JSON.stringify(now))
  }
 }catch{notify(tr816('Offline-Änderungen ausstehend','Offline changes pending'))}
 finally{syncing49=false}
}
