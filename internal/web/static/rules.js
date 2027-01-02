'use strict'
Object.assign(english,{'Regeln':'Smart Rules','Artikel automatisieren':'Automate articles'})
let alerts17={count:0,latest:0},desktop17=false,alertSeq17=0
function resetAlerts17(){
 alerts17={count:0,latest:0};desktop17=false;alertSeq17++
}
function drawAlerts17(){
 $('#ruleInbox')?.remove()
 if(state.hideNotifications||!$('nav'))return
 const b=document.createElement('button')
 b.id='ruleInbox'
 b.innerHTML=icon('bell')+'<span>'+tr816('Hinweise','Notifications')+'</span><small>'+Number(alerts17.count)+'</small>'
 b.onclick=()=>notices55()
 if(!alerts17.count)b.querySelector('small').remove()
 const first=$('nav h3')?.closest('nav > *')
 if(first)first.before(b);else $('nav').append(b)
}
async function checkAlerts17(through=0){
 const seq=++alertSeq17,owner=me
 if(through)await request('rules/alerts','POST',{through})
 const data=await request('notifications/count')
 if(seq!==alertSeq17||owner!==me||!me)return
 const newer=data.ready>(alerts17.ready||0)&&!data.quiet&&!data.subscribed
 alerts17=data;drawAlerts17()
 if(newer&&data.count&&!through&&desktop17&&Notification.permission==='granted'){
  try{new Notification('RSSparrow',{body:tr816('Neue Mitteilungen öffnen','Open new notifications'),tag:'rssparrow-rules'})}catch{desktop17=false}
 }
}
function ruleActions17(r){
 if(r.exclude)return tr816('Aus Feed ausblenden','Exclude from feed')
 return [r.mail&&'E-Mail',r.summary&&tr816('Kurzfassung','Summary'),r.offline&&'Offline',r.archive&&tr816('Archiv','Archive'),r.snooze>0&&tr816('Später lesen · ','Read later · ')+r.snooze+' h',r.star&&tr816('Favorit','Star'),r.read&&tr816('Gelesen','Read'),r.alert&&tr816('Hinweis','Notify')].filter(Boolean).join(' · ')
}
function ruleSource17(r){
 return r.folder|| (r.feed?book.items.find(f=>f.key===r.feed)?.name||tr816('Feed entfernt','Removed feed'):tr816('Alle Feeds','All feeds'))
}
async function rulesPage(mode='list',draft=null){
 const tr=tr816
 settingsFrame('rules','<p id="rulesLoading">'+tr('Laden …','Loading …')+'</p>')
 const loading=$('#rulesLoading'),owner=me
 let data
 try{data=await request('rules')}catch(err){if(owner===me&&loading.isConnected)loading.textContent=err.message;return}
 if(owner!==me||!dialog.open||!loading.isConnected)return
 const {items,revision,history}=data
 async function commit(next){
  const pane=$('.settingsContent')
  pane.inert=true
  try{
   await request('rules','PUT',{revision,items:next})
   if(me===owner&&dialog.open&&pane.isConnected)await rulesPage()
  }catch(err){
   if(pane.isConnected){pane.inert=false;if(!$('#ruleEditor'))await rulesPage();if(owner===me&&$('.feedback'))feedback(err.message,true)}
  }
 }
 if(mode==='new'&&items.length<24)return editor(-1,draft)
 const log=mode!=='list',alerts=mode==='alerts'
 const tabs='<div class="ruleTabs">'+['list','history','alerts','tasks'].map((k,i)=>'<button data-rule-tab="'+k+'" aria-pressed="'+(mode===k)+'">'+[t('Regeln'),tr('Verlauf','History'),tr('Hinweise','Alerts'),tr('Aufträge','Tasks')][i]+'</button>').join('')+'</div>'
 const events=history.filter(e=>!alerts||e.alert)
 const unread=events.filter(e=>e.alert&&!e.seen)
 const tools=log?(alerts&&unread.length?'<button id="ruleSeen">'+tr('Hinweise bestätigen','Dismiss alerts')+' ('+unread.length+')</button>':''):'<button class="selected" id="ruleAdd">'+icon('plus')+tr('Neue Regel','New rule')+'</button>'
 settingsFrame('rules','<div class="ruleTools">'+tabs+tools+'</div><div id="ruleRows"></div>')
 dialog.querySelectorAll('[data-rule-tab]').forEach(b=>b.onclick=()=>rulesPage(b.dataset.ruleTab))
 const rows=$('#ruleRows')
 if(mode==='tasks')return workflowTasks56(rows)
 if(log){
  if($('#ruleSeen'))$('#ruleSeen').onclick=async()=>{await checkAlerts17(unread[0].id);if(rows.isConnected)await rulesPage(mode)}
  if(alerts&&'Notification' in window){
   const b=document.createElement('button')
   b.textContent=desktop17?tr('Desktop-Hinweise ausschalten','Disable desktop alerts'):tr('Desktop-Hinweise für diesen Tab aktivieren','Enable desktop alerts for this tab')
   b.onclick=async()=>{
    const enabled=!desktop17&&await Notification.requestPermission()==='granted'
    if(owner!==me||!b.isConnected)return
    if(!desktop17&&!enabled)return feedback(tr('Browser-Benachrichtigungen blockiert','Browser notifications blocked'),true)
    desktop17=enabled;await rulesPage(mode)
   }
   rows.append(b)
  }
  rows.insertAdjacentHTML('beforeend',note(events.length?tr('Die letzten 500 Regeltreffer. Hinweise bestätigen ändert den Lesestatus nicht.','Last 500 rule matches. Dismissing an alert leaves the article unread if it was unread.'):tr('Noch keine Treffer.','No matches yet.')))
  for(const e of events){
   const b=document.createElement('button')
   b.className='ruleEvent'
   b.innerHTML='<span>'+(e.alert&&!e.seen?'● ':'')+esc(e.title)+'</span><small>'+esc(e.source)+' · '+esc(absoluteStamp(e.stamp,false))+'</small><small>'+esc(e.name)+' → '+esc(ruleActions17(e))+'</small>'
   b.onclick=async()=>{
    dialog.close();clearSearch();body.classList.remove('focus')
    input.value='article_id:'+e.article;$('#find').hidden=false
    await select('Alle Artikel')
    if(entries[0]?.id===e.article)await openEntry(0)
   }
   rows.append(b)
  }
  return
 }
 rows.innerHTML=note(tr('Reihenfolge von oben nach unten. Regeln mit Zugriff oder KI-Beispiel folgen nach der Analyse. Bestehende Artikel bleiben unverändert.','Rules run in order. Access and AI example filters run in a second pass after analysis. Saving a rule never changes existing articles.'))
 if(!items.length){
  rows.insertAdjacentHTML('beforeend','<div class="ruleEmpty">'+icon('manage')+'<b>'+tr('Was soll automatisch passieren?','What should happen automatically?')+'</b>'+note(tr('Beispiel: Sicherheitsmeldungen als Favoriten markieren und dich benachrichtigen.','For example, star security news and notify you.'))+'<button id="ruleSample">'+tr('Beispiel anpassen','Customize example')+'</button></div>')
  $('#ruleSample').onclick=()=>editor(-1,{name:tr('Sicherheit','Security'),query:'(CVE OR vulnerability OR Sicherheitslücke)',star:true,alert:true})
 }
 $('#ruleAdd').onclick=()=>editor(-1)
 items.forEach((v,i)=>{
  const row=document.createElement('div')
  row.className='ruleRow'
  row.innerHTML='<button class="ruleOpen"><b>'+esc(v.name)+'</b><small>'+esc(ruleSource17(v))+[v.query,v.titleContains].filter(Boolean).map(x=>' · '+esc(x)).join('')+'</small><small>'+esc(ruleActions17(v))+(v.stop?' · Stop':'')+'</small></button>'+
   '<button title="'+tr('Nach oben','Move up')+'" '+(!i?'disabled':'')+'>'+icon('up')+'</button><button title="'+tr('Nach unten','Move down')+'" '+(i===items.length-1?'disabled':'')+'>'+icon('down')+'</button>'+
   '<label><input type="checkbox" role="switch" aria-label="'+esc(v.name)+'" '+(v.enabled?'checked':'')+'></label>'
  row.firstChild.onclick=()=>editor(i,v)
  for(const d of [-1,1])row.children[d<0?1:2].onclick=()=>{
   const next=items.slice();next.splice(i,1);next.splice(i+d,0,v);commit(next)
  }
  row.querySelector('input').onchange=e=>{const next=items.slice();next[i]={...v,enabled:e.target.checked};commit(next)}
  rows.append(row)
 })
 function editor(i,initial){
  if(i<0&&items.length>=24)return feedback(tr('Maximal 24 Regeln','Limit of 24 rules'),true)
  const v={enabled:true,zone:searchZone(),...initial}
  const sources=[['',tr('Alle Feeds','All feeds')],...book.groups.map(g=>['g'+g.name,tr('Ordner · ','Folder · ')+g.name]),...active().map(f=>['f'+f.key,f.name])]
  const scope=v.feed?'f'+v.feed:v.folder?'g'+v.folder:''
  if(!sources.some(([key])=>scope===key))sources.push([scope,tr('Quelle entfernt','Removed source')])
  const pick=(id,label,pairs,value)=>'<label class="settingRow">'+label+'<select id="'+id+'">'+pairs.map(([k,n])=>'<option value="'+esc(k)+'" '+(value===k?'selected':'')+'>'+esc(n)+'</option>').join('')+'</select></label>'
  const checks=[
   ['star',tr('Als Favorit markieren','Star article')],['read',tr('Als gelesen markieren','Mark as read')],['alert',tr('Benachrichtigen','Notify me')],
   ['updates',tr('Auch bei Artikeländerungen','Also run on article updates')],['stop',tr('Nach Treffer weitere Regeln überspringen','Stop processing after a match')],['enabled',tr('Regel aktiv','Rule enabled')]]
  const sw=([key,label])=>toggleField('rule_'+key,label,v[key])
  const num=(key,label,max)=>'<label class="settingRow">'+label+'<input id="wf_'+key+'" type="number" min="1" max="'+max+'" value="'+(v[key]||'')+'" placeholder="—"></label>'
  const templates=saved.items.some(x=>!x.mode)?pick('ruleSaved',tr('Suche kopieren','Copy search'),[['','—'],...saved.items.flatMap((s,k)=>s.mode?[]:[[String(k),s.name]])],''):''
  settingsFrame('rules','<form id="ruleEditor">'+field('ruleName','Name',v.name||'')+
   '<h3>'+tr('Wenn','When')+'</h3>'+pick('ruleSource',tr('Quelle','Source'),sources,scope)+templates+
   '<label class="ruleTerm">'+tr('Titel enthält','Title contains')+'<input id="ruleTitle" maxlength="100" placeholder="'+tr('Anzeige:','Sponsored:')+'"  value="'+esc(v.titleContains||'')+'"></label>'+
   note(tr('Wörtlicher Treffer inklusive Satzzeichen, unabhängig von Groß- und Kleinschreibung.','Matches literal text including punctuation, ignoring case.'))+
   '<label class="ruleTerm">'+tr('Suchanfrage','Search query')+'<input id="ruleQuery" placeholder="(Docker OR Proxmox) -beta" value="'+esc(v.query||'')+'"></label>'+
   note(tr('Ohne weitere Filter gilt die Regel für die gewählte Quelle. Datumsgrenzen gelten in ','Without filters, the rule applies to the selected source. Date boundaries use ')+v.zone+'.')+
   '<details class="wf56" '+(v.author||v.minutes||v.hours||v.access||v.change?'open':'')+'><summary>'+tr('Weitere Bedingungen','More conditions')+'</summary>'+
   note(tr('Alle Bedingungen gelten gemeinsam. Gruppen in der Suche mit Klammern, AND, OR und NOT kombinieren.','All filters must match. Combine groups in the query with parentheses, AND, OR and NOT.'))+
   '<label class="settingRow">'+tr('Autor enthält','Author contains')+'<input id="wf_author" maxlength="75" value="'+esc(v.author||'')+'"></label>'+
   num('minutes',tr('Lesedauer ab (Min.)','Minimum reading time (min)'),1440)+num('hours',tr('Maximales Alter (Std.)','Maximum age (hours)'),8760)+
   pick('wf_access',tr('Zugriff','Access'),[['','—'],['open',tr('Frei','Free')],['premium','Paywall'],['registration',tr('Anmeldung','Sign-in')],['consent',tr('Einwilligung','Consent')]],v.access||'')+
   note(tr('Erfordert die Zugriffsprüfung des Feeds bzw. ein indexiertes KI-Beispiel. Spätere Änderungen an Regeln verwerfen wartende Prüfungen.','Requires feed access checks or an indexed AI example. Editing rules discards pending evaluations.'))+
   '<label class="ruleTerm">'+tr('Begriff hinzugefügt oder entfernt','Phrase added or removed')+'<input id="ruleChange" maxlength="80" placeholder="'+tr('Optional','Optional')+'" value="'+esc(v.change||'')+'"></label>'+
   note(tr('Vergleicht die Häufigkeit im Titel und Feedtext mit der vorigen Fassung. Nur bei gespeichertem Verlauf.','Compares occurrence counts in title and feed text with the previous version. Requires saved history.'))+
   '</details><button type="button" id="rulePreview">'+icon('search')+tr('Treffer prüfen','Preview matches')+'</button><div id="ruleResults" aria-live="polite"></div>'+
   '<h3>'+tr('Dann','Then')+'</h3>'+toggleField('exclude310',tr('Treffer aus dem Feed ausblenden','Exclude matches from feed'),!!v.exclude)+checks.slice(0,3).map(sw).join('')+
   pick('ruleFile',tr('Ablage','Filing'),[['','—'],['archive',tr('Archivieren','Archive')],...['1','4','24','48','168'].map(n=>[n,tr('Später lesen · ','Read later · ')+n+' h'])],v.archive?'archive':String(v.snooze||''))+
   '<p id="excludeHelp">'+tr('Als gelesen archivieren und weitere Regeln überspringen. Favoriten und „Später lesen“ bleiben erhalten. Im Archiv kannst du Treffer wiederherstellen.','Mark as read, archive and skip later rules. Starred and Read later stories are protected. Restore matches from Archive.')+'</p>'+
   toggleField('ruleWake',tr('Bei Rückkehr ungelesen','Unread on return'),v.wakeUnread)+
   sw(['offline',tr('Offline bevorzugen','Prioritize offline')])+
   note(tr('Beim nächsten Abgleich auf Geräten mit aktiver Offline-Bibliothek. Nicht mit Archiv oder „Später lesen“ kombinierbar.','On the next sync on devices with an enabled offline library. Cannot be combined with archive or Read later.'))+
   '<details class="wf56" '+(v.mail||v.summary?'open':'')+'><summary>'+tr('Weiterleiten und zusammenfassen','Send and summarize')+'</summary>'+
   '<label class="settingRow">E-Mail<input type="email" id="wf_mail" maxlength="254" value="'+esc(v.mail||'')+'" placeholder="'+tr('Empfänger','Recipient')+'"></label>'+
   sw(['summary',tr('KI-Kurzfassung erstellen','Generate AI summary')])+
   note(tr('Die E-Mail enthält Titel und Link. Für die Kurzfassung verarbeitet dein KI-Anbieter den Feedtext. Es können Kosten entstehen.','Email includes the title and link. Summaries send feed text to your AI provider and may incur charges.'))+'</details>'+
   '<h3>'+tr('Ausführung','Execution')+'</h3>'+checks.slice(3).map(sw).join('')+
   actionBar((i>=0?'<button type="button" id="ruleDelete" class="danger">'+tr('Löschen','Delete')+'</button>':'')+'<button type="button" id="ruleCancel">'+t('Abbrechen')+'</button><button type="submit" class="selected">'+tr('Speichern','Save')+'</button>')+'</form>',i<0?tr('Neue Regel','New rule'):tr('Regel bearbeiten','Edit rule'))
  const form=$('#ruleEditor'),results=$('#ruleResults')
  $('#ruleFile').onchange=()=>{
   const value=$('#ruleFile').value,exclude=$('#exclude310').checked
   $('#ruleFile').closest('label').hidden=exclude
   $('#ruleWake').closest('label').hidden=exclude||!(Number(value)>0)
   $('#excludeHelp').hidden=!exclude
   for(const k of ['star','read','alert','offline','stop'])$('#rule_'+k).closest('label').hidden=exclude
   $('#wf_mail').closest('details').hidden=exclude
   $('#rule_offline').closest('label').nextElementSibling.hidden=exclude
  }
  $('#exclude310').onchange=$('#ruleFile').onchange
  $('#ruleFile').onchange()
  $('#ruleName').maxLength=40
  $('#ruleCancel').onclick=()=>rulesPage()
  if($('#ruleDelete'))$('#ruleDelete').onclick=()=>{if(confirm(tr('Regel löschen? Bisherige Änderungen bleiben erhalten.','Delete rule? Prior changes will be kept.')))commit(items.filter((_,k)=>k!==i))}
  const changed=$('#ruleChange'),updates=$('#rule_updates')
  changed.oninput=()=>{updates.disabled=!!changed.value.trim();if(updates.disabled)updates.checked=true}
  changed.oninput()
  function values(){
   const source=$('#ruleSource').value
   const exclude=$('#exclude310').checked
   return {exclude,titleContains:$('#ruleTitle').value.trim(),author:$('#wf_author').value.trim(),minutes:+$('#wf_minutes').value,hours:+$('#wf_hours').value,access:$('#wf_access').value,mail:$('#wf_mail').value.trim(),offline:$('#rule_offline').checked,summary:$('#rule_summary').checked,archive:$('#ruleFile').value==='archive',snooze:Number($('#ruleFile').value)||0,wakeUnread:$('#ruleWake').checked,change:changed.value.trim(),name:$('#ruleName').value.trim(),query:$('#ruleQuery').value.trim(),zone:v.zone,feed:source.startsWith('f')?Number(source.slice(1)):0,folder:source.startsWith('g')?source.slice(1):'',...Object.fromEntries(checks.map(([k])=>[k,$('#rule_'+k).checked])),...(exclude?{archive:false,snooze:0,star:false,alert:false,mail:'',offline:false,summary:false,read:true,stop:true,wakeUnread:false}:{})}
  }
  const original=JSON.stringify(values())
  let seq=0
  form.oninput=()=>{seq++;results.replaceChildren();$('.feedback').textContent=''}
  if($('#ruleSaved'))$('#ruleSaved').onchange=e=>{
   if(!e.target.value)return
   const x=saved.items[Number(e.target.value)]
   $('#ruleQuery').value=x.query
   if(!$('#ruleName').value)$('#ruleName').value=x.name
  }
  $('#rulePreview').onclick=async()=>{
   const current=++seq
   results.textContent=tr('Suche …','Searching …')
   try{
    const preview=await request('rules/preview','POST',values())
    if(current!==seq||!results.isConnected)return
    results.innerHTML='<b>'+preview.total+' '+tr('Treffer im Bestand · nur Vorschau','matches in library · preview only')+'</b>'+preview.items.map(x=>'<p>'+esc(x.source)+' · '+esc(x.title)+'</p>').join('')
    if(i>=0&&v.enabled&&preview.total&&JSON.stringify(values())===original){
     const run=document.createElement('button')
     run.type='button';run.id='run56'
     run.textContent=tr('Auf Bestand anwenden','Apply to existing articles')
     run.onclick=async()=>{
      if(JSON.stringify(values())!==original||!confirm(v.name+' · '+ruleActions17(v)+'\n'+tr('Bis zu 100 noch nicht verarbeitete Treffer ausführen? Externe Aktionen werden sofort eingereiht.','Run up to 100 unprocessed matches? External actions will be queued immediately.')))return
      run.disabled=true
      try{
       const d=await request('rules/run','POST',{revision,name:v.name})
       results.textContent=d.count+tr(' Artikel verarbeitet',' articles processed')
       checkAlerts17().catch(()=>{})
      }catch(err){results.textContent=err.message}
     }
     results.append(run)
    }else if(preview.total)results.insertAdjacentHTML('beforeend',note(tr('Für den Bestand zuerst speichern, aktivieren und erneut prüfen.','Save and enable the rule, then preview again to apply it to existing articles.')))
   }catch(err){if(current===seq)results.textContent=err.message}
  }
  form.onsubmit=e=>{
   e.preventDefault()
   const rule=values(),next=items.slice()
   if(rule.offline&&(rule.archive||rule.snooze))return feedback(tr('Bitte Offline oder Ablage wählen.','Choose offline or filing.'),true)
   const sends=rule.mail||rule.summary
   if(!sends&&!rule.offline&&!rule.archive&&!rule.snooze&&!rule.read&&!rule.star&&!rule.alert)return feedback(tr('Mindestens eine Aktion auswählen.','Choose at least one action.'),true)
   if(sends&&rule.enabled&&!confirm(tr('Automatisch ausführen für','Automatically run for')+' “'+rule.name+'” · '+ruleActions17(rule)+(rule.mail?' · '+rule.mail:'')+'?'))return
   next[i<0?items.length:i]=rule
   commit(next)
  }
  $('#ruleName').focus()
 }
}

async function workflowTasks56(rows){
 const l=tr816
 const status={queued:l('Geplant','Queued'),running:l('Läuft','Running'),accepted:l('Erfolgreich','Accepted'),failed:l('Fehlgeschlagen','Failed'),cancelled:l('Verworfen','Cancelled')}
 rows.innerHTML='<button id="refresh56">'+l('Aktualisieren','Refresh')+'</button>'+note(l('Die letzten 200 Aufträge. Bei unbestätigter Zustellung zuerst das Ziel prüfen.','Last 200 tasks. For unconfirmed deliveries, check the destination first.'))
 $('#refresh56').onclick=()=>rulesPage('tasks')
 try{
  const list=await request('rules/tasks')
  if(!rows.isConnected)return
  if(!list.length)rows.insertAdjacentHTML('beforeend',note(l('Noch keine Aufträge.','No tasks yet.')))
  for(const x of list){
   const line=document.createElement('section')
   line.className='job56'
   line.innerHTML='<header><b>'+esc(x.name)+' · '+esc(x.kind)+'</b><strong>'+esc(status[x.status]||deliveryLabel(x.status))+'</strong></header><span>'+esc(x.title)+'</span><small>'+esc(absoluteStamp(x.stamp,false))+' · '+l('Versuche','Attempts')+' '+x.attempts+'</small>'
   if(['failed','limited','unknown','rejected','expired'].includes(x.status)){
    const retry=document.createElement('button')
    retry.textContent=l('Erneut versuchen','Retry')
    retry.onclick=async()=>{
     if(!confirm(l('Noch einmal ausführen? Eine unbestätigte Zustellung könnte doppelt ankommen.','Try again? Unconfirmed deliveries may arrive twice.')))return
     retry.disabled=true
     try{await request('rules/tasks/'+x.id,'POST',{});if(rows.isConnected)await rulesPage('tasks')}
     catch(err){retry.textContent=err.message}
    }
    line.append(retry)
   }
   rows.append(line)
  }
 }catch(err){rows.append(err.message)}
}
