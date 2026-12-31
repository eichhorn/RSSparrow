Object.assign(english,{'KI-Anbieter':'AI providers','Modelle und Limits':'Models and limits','Leseassistent':'Reading assistant','Sprache und Zusammenfassungen':'Language and summaries'})
const actions38=()=>({
 short:tr816('Kurzfassung','Brief summary'),points:tr816('Kernaussagen','Key points'),
 long:tr816('Ausführlich','Detailed summary'),simple:tr816('Einfach erklärt','Explain simply'),
 translate:tr816('Übersetzen','Translate'),ask:tr816('Frage stellen','Ask a question')
})
const languages38={de:'Deutsch',en:'English',fr:'Français',es:'Español',it:'Italiano',nl:'Nederlands'}
const options38=(dict,value)=>Object.entries(dict).map(([k,label])=>'<option value="'+esc(k)+'" '+(k===value?'selected':'')+'>'+esc(label)+'</option>').join('')
const pick38=(id,label,options,value)=>'<label class="settingRow">'+label+'<select id="'+id+'">'+options38(options,value)+'</select></label>'
const openAI38='https://api.openai.com/v1'
const aiHint38=text=>'<p class="hint38">'+esc(text)+'</p>'
async function aiSettings38(admin,saved=false){
 const l=tr816,path=admin?'admin/ai':'ai',tab=admin?'aiAdmin':'ai'
 const load=await settingsLoad37(tab,path)
 if(!load)return
 const d=load.result,c=d.settings,p=c.provider
 const box=(id,label,value,type='text',extra='')=>'<label class="settingRow">'+label+'<input autocomplete="off" type="'+type+'" id="'+id+'" value="'+esc(String(value||''))+'" '+extra+'></label>'
 const rate='min="0" max="10000" step="any" placeholder="0"'
 const shared=d.shared?d.shared.base+' · '+d.shared.model:l('KI ist für diese Instanz ausgeschaltet.','AI is disabled on this instance.')
 const usage='<h3>'+l('Dieser Monat','This month')+' · UTC</h3><dl class="aiUsage38">'+[
 [admin?l('Anfragen insgesamt','Total requests'):l('Anfragen','Requests'),d.calls+(admin?'':' / '+d.limit)],
 ['Tokens',d.tokens.toLocaleString(state.lang)],
 [l('Schätzung','Estimate'),d.unpriced===d.calls?'—':'$'+d.cost.toFixed(4)]
 ].map(([label,n])=>'<div><dt>'+label+'</dt><dd>'+n+'</dd></div>').join('')+'</dl>'+aiHint38(l('Ohne Kostenschätzung: ','Requests without an estimate: ')+d.unpriced)
 const styles={...actions38()};delete styles.ask;delete styles.translate
 const personal=()=>aiHint38(shared)+
   toggleField('aiEnable38',l('Leseassistent aktivieren','Enable reading assistant'),c.enabled,!d.available)+
   pick38('aiLanguage38',l('Antwortsprache','Response language'),languages38,c.language)+
   pick38('audience63',l('Vorwissen','Expertise'),{'':l('Standard','Default'),simple:l('Einfach erklärt','Plain language'),expert:l('Fachpublikum','Expert')},c.audience||'')+
   pick38('focus63',l('Schwerpunkt','Emphasis'),{'':l('Ausgewogen','Balanced'),practical:l('Praxis','Practical implications'),security:l('Sicherheit','Security'),evidence:l('Daten und Belege','Evidence')},c.focus||'')+
   aiHint38(l('Für Antworten. Übersetzungen bleiben unverändert.','Applies to answers. Translations are unchanged.'))+
   pick38('aiStyle38',l('Standardaktion','Default action'),styles,c.style)+
   toggleField('aiOwn38',l('Eigenen Anbieter nutzen','Use personal provider'),c.own&&d.allowOwn,!d.allowOwn)+
   (!d.allowOwn?aiHint38(l('Eigene Anbieter sind nicht freigegeben.','Personal providers are disabled.')):'')
 const policy=()=>toggleField('aiEnable38',l('KI für die Instanz freigeben','Enable AI for this instance'),c.enabled)+
   toggleField('aiLocal38',l('Nur lokale Verarbeitung','Local only'),c.localOnly)+
   toggleField('aiOwn38',l('Eigene Anbieter erlauben','Allow personal providers'),c.byok)+
   box('aiLimit38',l('Anfragen pro Konto und Monat','Requests per account per month'),c.limit,'number','min="1" max="100000" required')+
   aiHint38(l('Jeder Versuch zählt. Cache-Treffer und Modellabfragen sind frei.','Each attempt counts. Cache hits and model discovery are free.'))
 const excluded=new Set(c.exclude||[])
 const feeds=admin?'':'<details class="aiExclude38"><summary>'+l('Feeds ausschließen','Exclude feeds')+' · '+excluded.size+'</summary><input type="search" id="aiFilter38" placeholder="'+l('Feeds suchen','Find feeds')+'"><div>'+book.items.filter(f=>!f.removed).map(f=>'<label class="settingRow">'+esc(f.name)+'<input type="checkbox" data-exclude38="'+Number(f.key)+'" '+(excluded.has(f.key)?'checked':'')+'></label>').join('')+'</div></details>'
 settingsFrame(tab,'<form id="aiForm38">'+(admin?policy():personal())+
  '<fieldset id="aiProvider38"><h3>'+l('Anbieter','Provider')+'</h3>'+
  pick38('aiKind38',l('Dienst','Service'),{openai:'OpenAI',ollama:'Ollama',...(admin?{lmstudio:'LM Studio'}:{}),compatible:l('OpenAI-kompatibel','OpenAI compatible')},p.kind)+
  box('aiUrl38','API URL',p.base,'url','placeholder="https://…/v1"')+
  '<p id="aiHelp38" class="hint38"></p>'+
  box('aiKey38','API Key','','password','maxlength="4096"')+
  (d.saved?toggleField('aiClear38',l('Gespeicherten Schlüssel löschen','Remove saved key'),false):'')+
  '<div class="actionBar"><button type="button" id="aiTest38">'+l('Verbindung testen & Modelle laden','Test connection & load models')+'</button></div><p id="aiTestResult38" role="status"></p>'+
  '<datalist id="aiModels38"></datalist>'+box('aiModel38',l('Textmodell','Text model'),p.model,'text','list="aiModels38" maxlength="160"')+
  box('aiEmbedding38',l('Embedding-Modell','Embedding model'),p.embedding,'text','list="aiModels38" maxlength="160"')+
  aiHint38(l('Für die intelligente Suche genügt ein Embedding-Modell.','Smart search only needs an embedding model.'))+
  '<details><summary>'+l('Preise in USD je Million Tokens','Prices in USD per million tokens')+'</summary>'+
  box('aiIn38',l('Eingabe','Input'),p.input,'number',rate)+box('aiOut38',l('Ausgabe','Output'),p.output,'number',rate)+'</details></fieldset>'+
  feeds+aiHint38(admin?l('Speichern entfernt alle Suchindizes. Die Nutzer müssen die Indexierung erneut erlauben.','Saving clears all search indexes. Users must opt in again.'):l('Speichern entfernt deinen Suchindex. Aktiviere ihn danach erneut.','Saving clears your search index. Enable it again afterwards.'))+'<div class="actionBar"><button type="submit" class="selected">'+t('Speichern')+'</button></div></form>'+
  usage+(!admin?'<button id="purge38">'+l('Meine KI-Ergebnisse löschen','Delete my AI results')+'</button>':''))
 const f=$('#aiForm38'),url=$('#aiUrl38'),kind=$('#aiKind38'),key=$('#aiKey38'),own=$('#aiOwn38'),local=$('#aiLocal38'),field=$('#aiProvider38'),status=$('#aiTestResult38')
 if(saved)feedback(l('Gespeichert','Saved'))
 const sync=()=>{
  if(admin){
   local.disabled=kind.value==='lmstudio'
   if(local.disabled)local.checked=true
   if(local.checked)own.checked=false
   own.disabled=local.checked
  }
  field.hidden=field.disabled=!admin&&!own.checked
  url.readOnly=kind.value==='openai'||!!local?.checked
  const file=admin&&d.fileURL&&url.value===d.fileURL
  key.disabled=!!file
  key.placeholder=file?'Docker Secret':d.saved&&p.base===url.value&&p.kind===kind.value?l('Gespeichert','Stored'):''
  $('#aiHelp38').textContent=local?.checked?(d.localURL||l('Zuerst RSSPARROW_AI_LOCAL_URL auf dem Server setzen.','Set RSSPARROW_AI_LOCAL_URL on the server first.')):l('API-Basis inklusive /v1. Bei Zielwechsel Schlüssel neu eingeben.','Include /v1. Enter a new key when changing destinations.')
 }
 function changeTarget(){
  key.value='';status.textContent='';$('#aiModels38').replaceChildren()
  if(kind.value==='lmstudio')local.checked=true
  if(local?.checked&&kind.value==='openai')kind.value='ollama'
  url.value=kind.value==='openai'?openAI38:local?.checked||kind.value==='ollama'?(d.localURL||''):kind.value===p.kind?p.base:''
  $('#aiModel38').value='';$('#aiEmbedding38').value=''
  $('#aiIn38').value='';$('#aiOut38').value=''
  sync()
 }
 kind.onchange=changeTarget
 url.oninput=()=>{key.value='';status.textContent='';$('#aiModels38').replaceChildren();sync()}
 if(local)local.onchange=changeTarget
 own.onchange=sync;sync()
 if(!admin){
  $('#aiFilter38').oninput=e=>f.querySelectorAll('[data-exclude38]').forEach(x=>x.parentNode.hidden=!searchable37(x.parentNode.textContent).includes(searchable37(e.target.value)))
  $('#purge38').onclick=async()=>{if(confirm(l('Alle meine KI-Ergebnisse löschen?','Delete all my AI results?'))){await request('ai','DELETE');if(f.isConnected)feedback(l('Gelöscht','Deleted'))}}
 }
 function payload(){
  const cfg={enabled:$('#aiEnable38').checked,provider:{kind:kind.value,base:url.value.trim().replace(/\/+$/,''),model:$('#aiModel38').value.trim(),embedding:$('#aiEmbedding38').value.trim(),input:+$('#aiIn38').value,output:+$('#aiOut38').value}}
  if(admin)Object.assign(cfg,{localOnly:local.checked,byok:own.checked,limit:+$('#aiLimit38').value})
  else Object.assign(cfg,{audience:$('#audience63').value,focus:$('#focus63').value,own:own.checked,style:$('#aiStyle38').value,language:$('#aiLanguage38').value,exclude:[...f.querySelectorAll('[data-exclude38]:checked')].map(x=>+x.dataset.exclude38)})
  return {settings:cfg,key:key.disabled?'':key.value.trim(),clear:!!$('#aiClear38')?.checked,revision:d.revision}
 }
 $('#aiTest38').onclick=async e=>{
  const b=e.currentTarget,params=payload()
  b.disabled=true;status.textContent=l('Verbindung wird geprüft …','Testing connection …')
  try{
   const {models}=await request(path+'/models','POST',params)
   if(!f.isConnected||params.settings.provider.base!==payload().settings.provider.base)return
   $('#aiModels38').replaceChildren(...models.map(name=>new Option(name,name)))
   status.textContent=l('Verbunden · ','Connected · ')+models.length+l(' Modelle. Auswahl im Modellfeld.',' models. Choose in the model field.')
  }catch{status.textContent=l('Verbindung fehlgeschlagen. URL, Schlüssel und Modellzugriff prüfen.','Connection failed. Check URL, key and model access.')}
  finally{b.disabled=false}
 }
 f.onsubmit=async e=>{
  e.preventDefault();const submit=f.querySelector('[type=submit]');submit.disabled=true
  try{
   const params=payload()
   await request(path,'PUT',params)
   if(!f.isConnected||!dialog.open)return
   key.value=''
   const info=await request('ai')
   if(!f.isConnected||!dialog.open)return
   me.ai=info.active
   if(current>=0){$('#aiRead38')?.remove();aiButton38(entries[current])}
   await aiSettings38(admin,true)
  }catch{if(f.isConnected)feedback(l('Speichern fehlgeschlagen. Anbieter, Schlüssel und Modell prüfen oder Seite neu öffnen.','Could not save. Check provider, key and model or reopen settings.'),true)}
  finally{submit.disabled=false}
 }
}
function aiButton38(a){
 if(!me?.ai||a.access_state==='premium'||book.items[a[0]].access_mode==='subscriber')return
 const b=document.createElement('button')
 b.id='aiRead38';b.title=t('Leseassistent');b.setAttribute('aria-label',b.title);b.innerHTML=icon('spark')
 b.onclick=()=>aiReader38(a)
 $('#articleMenu').before(b)
}
async function aiReader38(a,choice='',passage=''){
 const l=tr816,title=t('Leseassistent'),full=passage||(a.extracted&&!excerpt(current)?$('#reader .fullArticle')?.innerText.trim():'')
 modal(title,'<div id="aiPane38" aria-live="polite">…</div>')
 const pane=$('#aiPane38'),owner=me
 const active=()=>pane.isConnected&&dialog.open&&owner===me
 const d=await request('ai')
 if(!active())return
 if(!d.active||d.settings.exclude?.includes(a.feed)){
  pane.textContent=l('KI ist für dieses Konto oder diesen Feed deaktiviert.','AI is disabled for this account or feed.');return
 }
 const source=full||a.content||''
 if(!source.trim()){pane.textContent=l('Kein Artikeltext verfügbar.','No article text available.');return}
 dialog.classList.add('wide')
 const chars=Array.from(source).length
 pane.innerHTML='<strong>'+esc(a.title)+'</strong>'+pick38('aiAction38',l('Aktion','Action'),actions38(),choice||d.settings.style)+
 '<textarea hidden maxlength="1000" id="aiQuestion38" placeholder="'+l('Frage zum Artikel','Question about the story')+'"></textarea>'+
 aiHint38((passage?l('Markierung','Selection'):full?l('Volltext','Full text'):l('Feed-Text','Feed text'))+' · '+(chars>24000?l('erste 24.000 Zeichen','first 24,000 characters'):chars+l(' Zeichen',' characters'))+' · '+languages38[d.settings.language])+
 aiHint38(l('Bei Ausführung gehen Titel, Text und ggf. Frage an ','Running sends title, text and any question to ')+d.target.base+' · '+d.target.model+(d.local?l(' (lokal)',' (local)'):''))+
 '<div class="actionBar"><button id="aiRun38" class="selected">'+l('Ausführen','Run')+'</button></div><small role="status" id="aiState38"></small><article id="aiAnswer38" dir="auto"></article>'
 const action=$('#aiAction38'),question=$('#aiQuestion38'),run=$('#aiRun38'),result=$('#aiAnswer38'),status=$('#aiState38')
 action.onchange=()=>{question.hidden=action.value!=='ask';result.textContent=status.textContent='';if(!question.hidden)question.focus()}
 run.onclick=async()=>{
  if(action.value==='ask'&&!question.value.trim()){question.focus();return}
  run.disabled=action.disabled=question.disabled=true;status.textContent=l('Wird verarbeitet …','Working …');result.textContent=''
  try{
   const res=await fetch('/api/v1/articles/'+a.id+'/ai',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({revision:d.revision,action:action.value,question:action.value==='ask'?question.value:'',full:full||''})})
   if(!active())return
   if(res.status===401)return signOut()
   if(!res.ok){
    status.textContent=({403:l('KI deaktiviert.','AI disabled.'),404:l('Artikel nicht verfügbar.','Story unavailable.'),409:l('Einstellungen geändert oder Anfrage aktiv. Bitte neu öffnen.','Settings changed or request in progress. Reopen this panel.'),429:l('Monatslimit erreicht.','Monthly limit reached.')})[res.status]||l('Anfrage fehlgeschlagen. Modell und Verbindung prüfen.','Request failed. Check model and connection.')
    return
   }
   const data=await res.json()
   status.textContent=(data.cached?l('Gespeichertes Ergebnis','Cached result'):l('KI-Antwort','AI response'))+(data.answer.partial?l(' · Antwort gekürzt',' · Output truncated'):'')+l(' · Angaben prüfen',' · Verify details')
   result.textContent=data.answer.text
  }catch{status.textContent=l('Verbindung fehlgeschlagen','Connection failed')}
  finally{run.disabled=action.disabled=question.disabled=false}
 }
}
