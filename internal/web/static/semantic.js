Object.assign(english,{'Intelligente Suche':'Smart search','Index und Datenschutz':'Index and privacy'})
async function semanticSettings40(){
 const l=tr816,load=await settingsLoad37('semantic','semantic')
 if(!load)return
 const d=load.result

 settingsFrame('semantic','<div class="settingsStack" id="index40">'+
 (d.Available?aiHint38(d.Endpoint+' · '+d.Model)+
 pick38('days40',l('Zeitraum','Range'),Object.fromEntries([7,30,90,365].map(n=>[n,n+l(' Tage',' days')])),d.Days)+
 toggleField('full40',l('Gespeicherten Volltext bevorzugen','Prefer cached full text'),d.Full)+
 toggleField('auto40',l('Neue Artikel automatisch indexieren','Index new articles automatically'),d.Automatic)+
 aiHint38(l('Bis zu 2.000 Artikel. Pro Artikel werden Titel und bis zu 1.600 Zeichen an den Anbieter gesendet. Ausschlüsse im Leseassistenten gelten auch hier. Jede Anfrage zählt zum Monatslimit.','Up to 2,000 articles. Titles and up to 1,600 characters per story go to the provider. Reading assistant exclusions apply. Each request counts towards the monthly limit.'))+
 toggleField('allow40',d.Local?l('Lokale Verarbeitung erlauben','Allow local processing'):l('Externe Verarbeitung erlauben','Allow external processing'),false)+
 '<button class="selected" id="build40" disabled>'+(d.Generation?l('Index neu aufbauen','Rebuild index'):l('Index erstellen','Build index'))+'</button>':
 aiHint38(l('Aktiviere den Leseassistenten und konfiguriere ein Embedding-Modell.','Enable the reading assistant and configure an embedding model.')))+
 '<button id="prefs40">'+t('Leseassistent')+'</button>'+
 (d.Generation?'<h3>Index</h3><progress style="width:100%" id="progress40"></progress><p role="status" id="status40"></p><button id="remove40">'+l('Deaktivieren und Index löschen','Disable and delete index')+'</button>':'')+'</div>')
 const el=$('#index40')
 switches()
 $('#prefs40').onclick=()=>aiSettings38(false)
 async function save(method){
  try{
   await request('semantic',method,method==='PUT'?{Endpoint:d.Endpoint,Model:d.Model,Local:d.Local,Revision:d.Revision,Generation:d.Generation,Consent:$('#allow40').checked,Days:+$('#days40').value,Full:$('#full40').checked,Automatic:$('#auto40').checked}:undefined)
   if(el.isConnected&&dialog.open)semanticSettings40()
  }catch{if(el.isConnected)feedback(l('Einstellungen neu laden.','Reload settings.'),true)}
 }
 if(d.Available){
  $('#allow40').onchange=e=>$('#build40').disabled=!e.target.checked
  $('#build40').onclick=()=>{if(!d.Generation||confirm(l('Bisherigen Index ersetzen?','Replace current index?')))save('PUT')}
 }
 if(!d.Generation)return
 $('#remove40').onclick=()=>{if(confirm(l('Index löschen? Artikel bleiben erhalten.','Delete index? Articles are kept.')))save('DELETE')}
 function update(x){
  if(!el.isConnected||!dialog.open)return
  if(d.Generation!==x.Generation)return semanticSettings40()
  const p=$('#progress40'),left=x.Total-x.Indexed
  p.max=x.Total||1;p.value=x.Indexed
  $('#status40').textContent=x.Indexed+' / '+x.Total+' · '+(x.Bytes/1048576).toFixed(2)+' MiB'+
   (x.Issue==='quota'?l(' · Monatslimit erreicht',' · Monthly limit reached'):x.Issue?l(' · Anbieter prüfen und neu starten',' · Check provider and restart'):left&&x.Running&&x.Seconds?' · ≈ '+Math.ceil(left*x.Seconds)+' s':'')
  if(x.Running&&left&&!x.Issue)setTimeout(async()=>{
   if(!el.isConnected||!dialog.open)return
   try{update(await request('semantic'))}catch{if(el.isConnected)feedback(l('Status nicht verfügbar','Status unavailable'),true)}
  },5000)
 }
 update(d)
}
async function search40(preset=null){
 const l=tr816
 clearTimeout(searchTimer)
 modal(l('Artikel durchsuchen','Search articles'),'<div id="search40"><p>…</p></div>')
 const el=$('#search40'),alive=()=>dialog.open&&el.isConnected
 let d
 try{d=await request('semantic')}catch{if(alive())el.textContent=l('Index nicht erreichbar. Die klassische Suche bleibt verfügbar.','Index unavailable. Classic search remains available.');return}
 if(!alive())return
 const ready=d.Available&&d.Indexed>0
 el.innerHTML='<form><select aria-label="'+l('Suchmodus','Search mode')+'">'+
 options38({classic:l('Klassisch','Classic'),hybrid:l('Intelligent','Smart')},preset?.mode||ready?'hybrid':'classic')+
 '</select><input type="search" maxlength="600" autocomplete="off" placeholder="'+l('Suchbegriff oder Frage','Search term or question')+'" aria-label="'+l('Suche','Search')+'"><button class="selected">'+l('Suchen','Search')+'</button></form>'+
  '<div id="options41"><label><input type="checkbox" id="natural41" checked> '+l('Sprachfilter erkennen','Detect natural filters')+'</label>'+
 '<label id="threshold41">'+l('Mindestähnlichkeit','Minimum similarity')+' <input type="range" min="0" max="1" step="0.01" value="'+d.Minimum+'"><output></output></label></div>'+
 '<div id="preview41" class="hint38"></div><p class="hint38" id="info41"></p><button id="save41">'+l('Suche speichern','Save search')+'</button><button id="similar41">'+l('Ähnlich zum offenen Artikel','Similar to open article')+'</button><button id="manage40">'+l('Suchindex verwalten','Manage search index')+'</button><p role="status"></p><section></section>'
 const f=el.querySelector('form'),[mode,q,go]=f.elements,info=$('#info41'),status=el.querySelector('[role=status]'),list=el.querySelector('section')
 $('#manage40').onclick=semanticSettings40
 q.value=preset?.query??input.value
 const natural=$('#natural41'),threshold=$('#threshold41 input'),preview=$('#preview41')
 if(preset?.mode){natural.checked=!!preset.natural;threshold.value=preset.minimum??d.Minimum}
 const save=$('#save41'),similar=$('#similar41'),article=entries[current]?.id
 similar.hidden=!ready||!article
 save.onclick=()=>editQuery(-1,{query:q.value.trim(),minimum:+threshold.value,mode:mode.value,natural:natural.checked})
 const parse=()=>natural.checked?interpret41(q.value):{topic:q.value.trim(),filter:''}
 function update41(){
  const {topic,filter}=parse()
  save.hidden=!topic||mode.value==='classic'||!ready
  preview.textContent=filter?(topic?topic+' · ':'')+filter+(!topic?l(' · Klassische Suche',' · Classic search'):''):
   natural.checked?l('Beispiel: Home Assistant letzte Woche ohne Beta','Try: Home Assistant last week without beta'):''
  $('#threshold41 output').textContent=(+threshold.value).toFixed(2)
  status.textContent='';list.replaceChildren()
 }
 q.oninput=()=>mode.onchange();natural.onchange=threshold.oninput=update41
 mode.onchange=()=>{
  const classic=mode.value==='classic'
  $('#threshold41').hidden=classic||!ready
  update41()
  info.textContent=classic?l('Alle Artikel und Suchoperatoren. Keine KI-Anfrage.','All articles and operators. No AI request.'):
  !ready?l('Richte zuerst den Suchindex ein.','Set up the search index first.'):
  l('Bedeutung und Stichwörter','Meaning and keywords')+' · '+d.Indexed+'/'+d.Total+l(' Artikel. Die Suchanfrage geht an ',' articles. Query sent to ')+d.Endpoint+' · '+d.Model
  go.disabled=!classic&&!ready
  status.textContent='';list.replaceChildren()
 }
 mode.onchange();q.focus()
 similar.onclick=()=>{q.value='';mode.value='hybrid';mode.onchange();run(true)}
 f.onsubmit=e=>{
  e.preventDefault();run(false)
 }
 async function run(near){
  const {topic:query,filter}=near?{topic:'',filter:''}:parse()
  if((!near&&!query&&!filter)||go.disabled)return
  if(mode.value==='classic'||(!near&&!query)){
   dialog.close();clearSearch();input.value=[query,filter].filter(Boolean).join(' ');$('#find').hidden=false
   return select('Alle Artikel')
  }
  similar.disabled=save.disabled=natural.disabled=threshold.disabled=go.disabled=mode.disabled=q.disabled=true;list.replaceChildren()
  if(near)info.textContent=l('Lokaler Vergleich mit dem offenen Artikel.','Local comparison with the open article.')
  status.textContent=l('Suche läuft …','Searching …')
  try{
   const res=await fetch('/api/v1/semantic',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({Similar:near?article:0,Query:query,Filter:filter,Zone:searchZone(),Minimum:+threshold.value,Mode:mode.value,Revision:d.Revision,Generation:d.Generation,Endpoint:d.Endpoint,Model:d.Model,Local:d.Local})})
   if(!alive())return
   if(!res.ok){
    status.textContent=res.status===404?l('Dieser Artikel ist nicht indexiert.','This article is not indexed.'):res.status===422?l('Filter ungültig. Sprachfilter prüfen.','Invalid filter. Check the detected expression.'):res.status===429?l('Monatslimit erreicht.','Monthly limit reached.'):res.status===409?l('Index oder Modell geändert. Suche neu öffnen.','Index or model changed. Reopen search.'):l('Anbieter nicht verfügbar. Versuche die klassische Suche.','Provider unavailable. Try classic search.')
    return
   }
   const rows=await res.json()
   if(!alive())return
   status.textContent=(near?l('Ähnliche Artikel · ','Similar articles · '):'')+(rows.length?rows.length+l(' Treffer nach Relevanz',' results by relevance'):l('Keine Treffer. Prüfe die Filter oder senke die Mindestähnlichkeit.','No results. Check filters or lower the minimum similarity.'))
   for(const row of rows){
    const b=document.createElement('button')
    b.innerHTML='<small>'+esc(row.source)+' · '+esc(absoluteStamp(row.published))+' · '+l('Ähnlichkeit ','Similarity ')+row.similarity.toFixed(2)+(row.keyword?l(' · Stichwort',' · Keyword'):'')+'</small><strong>'+esc(row.title)+'</strong><span>'+esc(row.excerpt)+'</span>'
    b.onclick=async()=>{
     dialog.close();clearSearch();body.classList.remove('focus')
     input.value='article_id:'+row.id;$('#find').hidden=false
     await select('Alle Artikel')
     if(entries[0]?.id===row.id)await openEntry(0)
     else notify(l('Artikel nicht mehr verfügbar','Article unavailable'))
    }
    list.append(b)
   }
  }catch{status.textContent=l('Suche fehlgeschlagen.','Search failed.')}
  finally{similar.disabled=save.disabled=natural.disabled=threshold.disabled=go.disabled=mode.disabled=q.disabled=false}
 }
}
