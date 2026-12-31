'use strict'
Object.assign(english,{'Feed-Prioritäten':'Feed priorities'})
function prioritySelect22(id,value='auto'){
 const names=state.lang==='de'?['Automatisch','Hoch','Normal','Niedrig']:['Automatic','High','Normal','Low']
 return '<select id="'+id+'">'+['auto','high','normal','low'].map((key,i)=>'<option value="'+key+'" '+(value===key?'selected':'')+'>'+names[i]+'</option>').join('')+'</select>'
}

async function noisePage(){
 const tr=tr816,owner=me
 settingsFrame('noise','<div class="settingsStack" id="noise22" aria-busy="true">…</div>')
 const panel=$('#noise22'),data=await request('priorities')
 if(!panel.isConnected||!dialog.open||me!==owner)return
 const numeric=(id,title,max,value)=>'<label class="settingRow">'+title+'<input id="'+id+'" type="number" min="1" max="'+max+'" required value="'+value+'"></label>'
 panel.innerHTML='<form id="noiseForm22">'+toggleField('auto22',tr('Sehr aktive Feeds zurückstufen','Lower priority for busy feeds'),state.noise)+
 numeric('threshold22',tr('Artikel pro 24 Stunden','Articles per 24 hours'),1000,state.dailyLimit||20)+
 note(tr('Bei mehr als der eingestellten Zahl an Veröffentlichungen in den letzten 24 Stunden wechseln automatische Feeds vorübergehend auf Niedrig. Auch gelesene Beiträge zählen. In „Ungelesen“ erscheint zuerst Hoch, dann Normal und zuletzt Niedrig. Innerhalb jeder Stufe gilt deine Datumsreihenfolge. Manuelle Prioritäten bleiben bestehen.','Automatic feeds exceeding the last 24 hours’ publication limit temporarily move to Low. Read articles count too. Unread lists High, Normal, then Low, using your date order within each group. Manual priorities always apply.'))+
 '<h3>'+tr('Quellen · letzte 24 Stunden','Sources · last 24 hours')+'</h3>'+
 '<input type="search" id="lookup22" aria-label="'+tr('Feeds durchsuchen','Search feeds')+'" placeholder="'+tr('Feeds durchsuchen','Search feeds')+'">'+
 '<div class="settingsStack" id="sources22">'+data.items.map((f,i)=>'<label class="settingRow"><span>'+esc(f.name)+'<small>'+f.volume+' / 24 h'+(f.muted?' · '+tr('Stumm','Muted'):'')+'</small></span>'+prioritySelect22('priority22-'+i,f.priority)+'</label>').join('')+'</div>'+
 '<p id="noSources22" role="status" hidden>'+tr('Keine passenden Feeds.','No matching feeds.')+'</p>'+
 actionBar('<button type="submit" class="selected">'+tr('Speichern','Save')+'</button>')+'</form>'
 panel.removeAttribute('aria-busy')
 switches()
 const form=$('#noiseForm22'),auto=$('#auto22'),threshold=$('#threshold22'),lookup=$('#lookup22')
 const rows=[...form.querySelectorAll('#sources22 label')]
 function preview(){
  threshold.disabled=!auto.checked
  rows.forEach((row,i)=>{
   const f=data.items[i],key=row.querySelector('select').value
   const lowered=auto.checked&&key==='auto'&&f.volume>+threshold.value&&!f.muted
   row.classList.toggle('lowered22',lowered)
   row.querySelector('small').textContent=f.volume+' / 24 h'+(f.muted?' · '+tr('Stumm','Muted'):lowered?' · ↓ '+tr('Niedrig','Low'):'')
  })
 }
 form.onchange=preview;threshold.oninput=preview;preview()
 lookup.oninput=()=>{
  const text=lookup.value.trim().toLowerCase()
  rows.forEach((row,i)=>row.hidden=!data.items[i].name.toLowerCase().includes(text))
  $('#noSources22').hidden=rows.some(row=>!row.hidden)
 }
 lookup.oninput()
 form.onsubmit=async e=>{
  e.preventDefault()
  const items=data.items.map((f,i)=>({id:f.id,priority:rows[i].querySelector('select').value})).filter((v,i)=>v.priority!==data.items[i].priority)
  const prefs={noise:auto.checked,dailyLimit:threshold.disabled?state.dailyLimit||20:+threshold.value}
  form.inert=true
  try{
   clearTimeout(saveTimer);await chain
   if(me!==owner)return
   if(items.length){
    await request('priorities','PUT',{revision:data.revision,items})
    data.revision++
    rows.forEach((row,i)=>data.items[i].priority=row.querySelector('select').value)
   }
   if(me!==owner)return
   await request('me','PATCH',{...state,...prefs})
   if(me!==owner)return
   Object.assign(state,prefs)
   await select(filter)
   if(form.isConnected)feedback(t('Änderungen gespeichert'))
  }catch(err){report(err)}finally{form.inert=false}
 }
}

function priorityBadge22(a){
 const tr=tr816
 let out=''
 if(a.tier){
  const high=a.tier>0,label=high?tr('Hohe Priorität','High priority'):tr('Niedrige Priorität','Low priority')
  out+='<span class="tier22" title="'+label+'" aria-label="'+label+'">'+(high?'↑':'↓')+'</span>'
 }
 return out
}
