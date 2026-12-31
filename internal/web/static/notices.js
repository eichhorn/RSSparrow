Object.assign(english,{'Mitteilungen':'Notifications','Hinweise und Push':'Inbox and push'})
navigator.serviceWorker?.addEventListener('message',e=>{
 if(e.data==='notifications55'&&me&&!dialog.open)notices55()
})
function notices55(){
 const l=tr816
 settingsFrame('notices55','<div id="center55"><div class="bar55">'+
 '<select id="category55" aria-label="'+l('Kategorie','Category')+'"><option value="">'+l('Alle Hinweise','All notifications')+'</option><option value="rule">'+t('Regeln')+'</option><option value="health">'+l('Feed-Status','Feed health')+'</option></select>'+
 '<button id="unread55" aria-pressed="false">'+l('Ungelesen','Unread')+'</button><button id="all55">'+l('Alle bestätigen','Dismiss all')+'</button></div>'+
 note(l('Hier erscheinen Regel- und Feed-Hinweise. Push benachrichtigt dich zusätzlich auf diesem Gerät.','Rule and feed alerts appear in this inbox. Enable push for system notifications on this device.'))+
 '<button id="testInbox310">'+l('Mitteilung testen','Test notification')+'</button><div id="preview310" role="status"></div>'+
 '<details id="delivery57"><summary>'+l('Zustellung und Ruhezeiten','Delivery and quiet hours')+'</summary><section id="plan57"></section></details>'+
 '<details id="device55"><summary>'+l('Push auf diesem Gerät','Push on this device')+'</summary><div id="options55"></div></details>'+
 '<details id="digests57"><summary>'+l('Sammelübersichten','Digests')+'</summary><section id="batches57"></section></details>'+
 '<button hidden id="clear57"></button>'+
 '<div id="events55" aria-live="polite"></div><button hidden id="more55">'+l('Weitere','More')+'</button>'+
 note(l('Die letzten 30 Tage. Aktiviere „Benachrichtigen“ in einer Regel oder Statusmeldungen beim Feed. Bestätigen lässt den Lesestatus des Artikels unverändert.','Last 30 days. Enable Notify in a rule or health alerts on a feed. Dismissing a notice leaves article read status unchanged.'))+'</div>')
 const events=$('#events55'),more=$('#more55'),category=$('#category55'),all=$('#all55'),unread=$('#unread55')
 $('#testInbox310').onclick=()=>{
  const preview=$('#preview310')
  preview.textContent=l('Test erfolgreich. Dieser Hinweis ist nur in der App sichtbar.','Test received in RSSparrow. This preview is visible only in the app.')
  preview.className='noticeSample'
  notify(l('RSSparrow · Testmitteilung','RSSparrow · Test notification'))
 }
 let seq=0,latest=0,slot=0,day=''
 const kinds={rule:t('Regeln'),up:l('Wieder erreichbar','Recovered'),down:l('Nicht erreichbar','Unavailable')}
 async function mark(data){
  const count=await request('notifications','POST',data)
  alertSeq17++;alerts17=count;drawAlerts17();if(digests.open)showBatches()
 }
 async function load(before=0){
  const n=++seq
  more.hidden=true
  if(!before){events.replaceChildren();day='';all.disabled=true}
  try{
   const [list,count]=await Promise.all([request('notifications?kind='+category.value+(slot?'&slot='+slot:'')+'&unread='+Number(unread.getAttribute('aria-pressed')==='true')+(before?'&before='+before:'')),request('notifications/count')])
   if(!events.isConnected||n!==seq)return
   if(!before)latest=count.latest
   all.disabled=!count.count
   all.hidden=!!slot||!!category.value
   alerts17=count;drawAlerts17()
   if(!before&&!list.length)events.textContent=l('Keine Mitteilungen in dieser Ansicht.','No notifications in this view.')
   for(const item of list){
    const stamp=absoluteStamp(item.stamp,false),date=new Date(item.stamp*1000).toLocaleDateString(state.lang,{dateStyle:'long',timeZone:state.zone||undefined})
    if(day!==date){
     day=date
     const h=document.createElement('h3');h.textContent=date;events.append(h)
    }
    const row=document.createElement('div')
    row.className='notice55'+(item.seen?'':' fresh55')
    const title=item.title||item.source||kinds[item.kind]
    const sub=[item.kind==='rule'?item.source:'',item.name||kinds[item.kind],stamp].filter(Boolean).join(' · ')
    row.innerHTML='<button>'+icon(({rule:'bell',up:'checks',down:'refresh22'})[item.kind])+'<span>'+esc(title)+'<small>'+esc(sub)+'</small></span></button>'
    row.firstChild.onclick=async()=>{
     if(!item.seen)await mark({id:item.id})
     if(!events.isConnected)return
     if(item.feed){
      const f=book.items.find(f=>f.key===item.feed)
      return f?healthPanel(f,()=>notices55()):load()
     }
     dialog.close();clearSearch();body.classList.remove('focus')
     input.value='article_id:'+item.article;$('#find').hidden=false
     await select('Alle Artikel')
     if(entries[0]?.id===item.article)await openEntry(0)
    }
    if(!item.seen){
     const b=document.createElement('button')
     b.title=l('Bestätigen','Dismiss');b.setAttribute('aria-label',b.title+' · '+title)
     b.innerHTML=icon('checks')
     b.onclick=async()=>{b.disabled=true;try{await mark({id:item.id});await load()}finally{b.disabled=false}}
     row.append(b)
    }
    events.append(row)
   }
   more.hidden=list.length!==50
   more.onclick=()=>load(list.at(-1).id)
  }catch(e){if(events.isConnected)events.textContent=e.message}
 }
 const clear=$('#clear57'),batches=$('#batches57'),digests=$('#digests57')
 clear.onclick=()=>{slot=0;clear.hidden=true;load()}
 let batchSeq=0
 async function showBatches(){
  const rev=++batchSeq
  batches.textContent='…'
  try{
   const list=await request('notifications/digests')
   if(!batches.isConnected||batchSeq!==rev)return
   batches.textContent=list.length?'':l('Noch keine gesammelten Hinweise. Wähle eine tägliche oder wöchentliche Zustellung.','No digests yet. Choose daily or weekly delivery.')
   for(const x of list){
    const button=document.createElement('button')
    const stamp=absoluteStamp(x.slot,false)
    const parts=[[x.rules,t('Regeln')],[x.health,l('Feed-Status','Feed health')]].filter(([n])=>n).map(([n,k])=>n+' '+k)
    button.innerHTML='<b>'+esc(stamp)+(x.pending?l(' · Geplant',' · Scheduled'):'')+'</b><small>'+esc(parts.join(' · '))+' · '+x.unread+l(' ungelesen',' unread')+'</small>'
    button.onclick=()=>{
     slot=x.slot;clear.hidden=false;clear.textContent=stamp+'  ×';clear.title=l('Filter entfernen','Clear filter')
     category.value='';unread.setAttribute('aria-pressed','false');digests.open=false;load()
    }
    batches.append(button)
   }
  }catch(e){batches.textContent=e.message}
 }
 digests.ontoggle=()=>{if(digests.open)showBatches()}
 const delivery=$('#delivery57')
 delivery.ontoggle=()=>{if(delivery.open&&!$('#plan57').children.length)plan57($('#plan57'),()=>{
  if(digests.open)showBatches()
  slot=0;clear.hidden=true;load()
 })}
 all.onclick=async()=>{if(latest){await mark({through:latest});await load()}}
 category.onchange=()=>load()
 unread.onclick=()=>{unread.setAttribute('aria-pressed',unread.getAttribute('aria-pressed')!=='true');load()}
 $('#device55').ontoggle=e=>{if(e.target.open)pushSettings55($('#options55'))}
 load()
}
async function pushSettings55(box){
 const l=tr816
 box.textContent='…'
 let config
 try{config=await request('push')}catch{
  box.textContent=l('Push nicht verfügbar. Instanzschlüssel prüfen.','Push unavailable. Check the instance key.');return
 }
 if(!box.isConnected)return
 const d=config.device,can=window.isSecureContext&&'serviceWorker' in navigator&&'PushManager' in window&&'Notification' in window
 box.innerHTML=note(l('Nur für diese Sitzung. Der Browserdienst erhält einen Hinweis ohne Artikelinhalt. Auf dem iPhone zuerst zum Home-Bildschirm hinzufügen und dort öffnen.','Only for this session. The browser service receives a signal without article content. On iPhone, first add to Home Screen and open from there.'))+
 toggleField('rules55',t('Regeln'),d?.rules??true)+toggleField('health55',l('Feed-Status','Feed health'),d?.health??true)+
 '<div class="bar55"><button class="selected" id="enable55">'+(d?t('Speichern'):l('Push aktivieren','Enable push'))+'</button>'+
 (d?'<button id="test55">'+l('Push testen','Test push notification')+'</button><button id="disable55">'+l('Deaktivieren','Disable')+'</button>':'')+'</div><p role="status" id="state55"></p>'
 switches()
 const status=$('#state55'),enable=$('#enable55')
 const unavailable=l('Dieser Browser unterstützt hier kein Web Push.','Web Push is unavailable in this browser.')
 const denied=l('Mitteilungen in den Browser-Einstellungen erlauben.','Allow notifications in browser settings.')
 const result=code=>code>=200&&code<300?l('Vom Push-Dienst angenommen','Accepted by push service'):l('Zustellung fehlgeschlagen','Delivery failed')+' · '+code
 if(!can)status.textContent=unavailable
 else if(Notification.permission==='denied')status.textContent=denied
 else if(d&&!d.rules&&!d.health)status.textContent=l('Keine Kategorie aktiv. Wähle eine Kategorie und speichere oder deaktiviere Push.','No active categories. Choose a category and save, or disable push.')
 else if(d){
  status.textContent=d.status?result(d.status):l('Push aktiv','Push enabled')
  if(d.pending)status.textContent+=' · '+l('Wartend','Pending')+' '+d.pending+' · '+l('Versuche','Attempts')+' '+d.attempts
 }
 enable.disabled=!can||Notification.permission==='denied'
 async function run(fn){
  const buttons=box.querySelectorAll('button')
  buttons.forEach(b=>b.disabled=true)
  try{await fn()}catch(e){status.textContent=e.name==='NotAllowedError'?denied:l('Aktion fehlgeschlagen. Berechtigung und Verbindung prüfen.','Action failed. Check permission and connection.')}
  finally{buttons.forEach(b=>b.disabled=false);enable.disabled=!can||Notification.permission==='denied'}
 }
 enable.onclick=()=>run(async()=>{
  const flags={rules:$('#rules55').checked,health:$('#health55').checked}
  if(!Object.values(flags).some(Boolean)){status.textContent=l('Eine Kategorie auswählen.','Select a category.');return}
  if(await Notification.requestPermission()!=='granted'){status.textContent=denied;return}
  await navigator.serviceWorker.register('/sw.js')
  const reg=await navigator.serviceWorker.ready
  const key=Uint8Array.from(atob(config.key.replace(/-/g,'+').replace(/_/g,'/')),c=>c.charCodeAt(0))
  const prior=await reg.pushManager.getSubscription()
  if(prior&&String(new Uint8Array(prior.options.applicationServerKey))!==String(key))await prior.unsubscribe()
  const sub=await reg.pushManager.subscribe({userVisibleOnly:true,applicationServerKey:key})
  await request('push','PUT',{endpoint:sub.endpoint,...flags})
  desktop17=false
  await pushSettings55(box)
 })
 if(d){
  $('#disable55').onclick=()=>run(async()=>{
   await request('push','DELETE')
   if(can){
    const reg=await navigator.serviceWorker.getRegistration('/')
    const sub=await reg?.pushManager.getSubscription()
    if(sub)await sub.unsubscribe()
   }
   await pushSettings55(box)
  })
  $('#test55').onclick=()=>run(async()=>{
   try{status.textContent=result((await request('push/test','POST',{})).status)}
   catch{status.textContent=l('Test einmal pro Minute möglich.','One test per minute.')}
  })
 }
}

async function plan57(box,onSave){
 const l=tr816,path='notifications/schedule'
 box.textContent='…'
 let current
 try{current=await request(path)}catch(e){box.textContent=e.message;return}
 if(!box.isConnected)return
 const p=current.config||{rules:'instant',health:'instant',zone:state.zone||Intl.DateTimeFormat().resolvedOptions().timeZone||'UTC',quiet:false,start:'22:00',end:'07:00',clock:'08:00',weekday:1}
 const modes=[['instant',l('Sofort','Immediately')],['daily',l('Täglich','Daily')],['weekly',l('Wöchentlich','Weekly')],['inbox',l('Nur im Posteingang','Inbox only')]]
 const days=Array.from({length:7},(_,i)=>[i+1,formatter(state.lang,{weekday:'long',timeZone:'UTC'}).format(Date.UTC(2026,0,5+i))])
 const zones=new Set([p.zone,'UTC','Europe/Berlin',...(Intl.supportedValuesOf?.('timeZone')||[])])
 const pick=(key,label,values)=>'<label class="regionalField">'+label+'<select name="'+key+'">'+values.map(([k,v])=>'<option value="'+esc(k)+'" '+(p[key]===k?'selected':'')+'>'+esc(v)+'</option>').join('')+'</select></label>'
 const time=(key,label)=>'<label class="regionalField">'+label+'<input type="time" required name="'+key+'" value="'+esc(p[key])+'"></label>'
 box.innerHTML='<form id="schedule57">'+
 note(l('Gilt für Push und Desktop auf allen Geräten. Im Posteingang siehst du Hinweise sofort. Push aktivierst du pro Gerät.','Applies to push and desktop on all devices. Notices always appear immediately in your inbox. Enable push on each device.'))+
 pick('rules',t('Regeln'),modes)+pick('health',l('Feed-Status','Feed health'),modes)+
 '<section id="digestTime57">'+pick('weekday',l('Wochentag','Day of week'),days)+time('clock',l('Uhrzeit der Übersicht','Digest time'))+'</section>'+
 toggleField('quiet57',l('Ruhezeit','Quiet hours'),p.quiet)+
 '<section id="quietTime57">'+time('start',l('Von','From'))+time('end',l('Bis','Until'))+
 note(l('Während der Ruhezeit sammeln wir Hinweise. Danach erhältst du eine gemeinsame Mitteilung. Manuelle Tests sind ausgenommen.','Notifications are held until quiet hours end and delivered together. Manual tests are exempt.'))+'</section>'+
 pick('zone',l('Zeitzone','Time zone'),[...zones].sort().map(z=>[z,z.replaceAll('_',' ')]))+
 '<p id="next57"></p><div class="bar55"><button type="submit" class="selected">'+t('Speichern')+'</button><span role="status" id="saved57"></span></div></form>'
 switches()
 const form=box.querySelector('form'),f=form.elements,status=box.querySelector('#saved57'),next=box.querySelector('#next57'),submit=box.querySelector('button')
 const modesNow=()=>[f.rules.value,f.health.value]
 function refresh(){
  const modes=modesNow()
  box.querySelector('#digestTime57').hidden=!modes.includes('daily')&&!modes.includes('weekly')
  f.weekday.closest('label').hidden=!modes.includes('weekly')
  box.querySelector('#quietTime57').hidden=!f.quiet57.checked
  const conflict=f.quiet57.checked&&f.start.value===f.end.value
  status.textContent=conflict?l('Anfang und Ende müssen verschieden sein.','Start and end must differ.'):''
  submit.disabled=conflict
  next.textContent=''
 }
 function preview(){
  const show=stamp=>formatter(state.lang,{weekday:'short',hour:'numeric',minute:'2-digit',timeZone:current.config.zone}).format(stamp*1000)
  next.textContent=['resume','daily','weekly'].filter(key=>current[key]&&(key==='resume'||modesNow().includes(key))).map(key=>
    ({resume:l('Ruhe bis ','Quiet until '),daily:l('Täglich ab ','Daily from '),weekly:l('Wöchentlich ab ','Weekly from ')})[key]+show(current[key])).join(' · ')
 }
 refresh();preview()
 form.oninput=refresh
 form.onsubmit=async e=>{
  e.preventDefault()
  const config=Object.fromEntries(new FormData(form))
  config.quiet=f.quiet57.checked;config.weekday=Number(config.weekday)
  form.inert=true
  try{
   current=await request(path,'PUT',{revision:current.revision,config})
   if(!form.isConnected)return
   preview();status.textContent=l('Gespeichert','Saved');onSave()
  }catch(err){status.textContent=err.message}
  finally{form.inert=false}
 }
}
