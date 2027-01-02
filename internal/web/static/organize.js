'use strict'
// Keep the original route and shortcut IDs for saved searches and key bindings.
function isLater21(a){return !!(a.later||a.wake)}
function laterLabels21(a){
 return isLater21(a)?['Aus „Später lesen“ entfernen','Remove from Read later']:['Später lesen','Read later']
}
function toggleLater21(i){
 const a=entries[i]
 if(a)return file21(i,isLater21(a)?'restore':'later')
}
function filingNav(item,names,counts){
 names.set('archive',tr816('Archiv','Archive'));names.set('snoozed',tr816('Später lesen','Read later'))
 counts.set('archive',book.archived);counts.set('snoozed',book.snoozed)
 return (state.hideReadLater?'':item('snoozed',icon('bookmark')))+
  (state.hideArchive?'':item('archive',icon('archive')))
}
function markers21(a){
 let out=a.archived?'<span class="ruleLabel">'+tr816('Archiv','Archive')+'</span>':''
 if(a.wake)out+='<span class="ruleLabel">'+icon('clock')+esc(absoluteStamp(a.wake,false))+'</span>'
 else if(a.later&&filter!=='snoozed')out+='<span class="ruleLabel">'+icon('bookmark')+tr816('Später lesen','Read later')+'</span>'
 return out
}
async function file21(i,action,options={},group=false){
 const a=entries[i],tr=tr816
 if(!a)return
 let path='articles/'+a.id+'/organize'
 if(group){
  if(!confirm(tr('Alle Artikel dieser Gruppe in der aktuellen Ansicht archivieren?','Archive all articles of this group in the current view?')))return
  const q=groupQuery(a);q.set('through',a.watermark);path='articles/organize?'+q
  options={...options,keep:retainedArticles(q)}
 }
 const result=await request(path,'POST',{action,...options})
 if(entries[i]!==a)return
 if($('#snooze21'))dialog.close()
 if(result.count){
  const message=action==='archive'?tr('Archiviert','Archived'):
   action==='restore'&&isLater21(a)?tr('Aus „Später lesen“ entfernt','Removed from Read later'):
   action==='restore'?tr('Zurückgeholt','Restored'):
   action==='snooze'?tr('Rückkehr geplant','Return scheduled'):
   a.wake?tr('Termin entfernt · Weiterhin gespeichert','Date cleared · Still saved'):
   tr('Für später gespeichert','Saved for later')
  const status={
   sent:tr('An Instapaper gesendet','Sent to Instapaper'),
   queued:tr('Instapaper-Abgleich vorgemerkt','Instapaper sync queued'),
   skipped:tr('Nur lokal · Link nicht an Instapaper gesendet','Local only · Link not sent to Instapaper'),
   failed:tr('Lokal gespeichert · Instapaper nicht bestätigt','Saved locally · Instapaper unconfirmed'),
   expired:tr('Lokal gespeichert · Instapaper unter „Lesen“ neu verbinden','Saved locally · Reconnect Instapaper under Reading')
  }[result.instapaper]
  rememberUndo(result.undo,(group?result.count+' · ':'')+message+(status?' · '+status:''),true)
 }
 body.classList.remove('focus')
 refreshSearches();await select(filter)
}

// Compute calendar dates in the account zone. The API resolves the local clock.
function localParts21(now){
 return Object.fromEntries(formatter('en-CA',{year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).formatToParts(now).map(p=>[p.type,p.value]))
}
function presets21(now){
 const parts=localParts21(now)
 const date=new Date(Date.UTC(+parts.year,+parts.month-1,+parts.day))
 const day=date.getUTCDay(),morning=state.morning||'09:00',evening=state.evening||'18:00'
 const stamp=(d,time)=>d.toISOString().slice(0,10)+'T'+time
 const after=n=>stamp(new Date(+date+n*86400000),morning)
 const month=new Date(Date.UTC(+parts.year,+parts.month+1,0))
 month.setUTCDate(Math.min(+parts.day,month.getUTCDate()))
 const tr=tr816
 return [[tr('Heute Abend','Later today'),stamp(date,evening),parts.hour+':'+parts.minute>=evening],
 [tr('Morgen','Tomorrow'),after(1)],[tr('Samstag','Saturday'),after((6-day+7)%7||7)],
 [tr('Nächsten Montag','Next Monday'),after((8-day)%7||7)],[tr('In einem Monat','In one month'),stamp(month,morning)]]
}
function snooze21(i){
 const tr=tr816,a=entries[i],zone=searchZone(),pairs=presets21(new Date())
 modal(tr('Später lesen','Read later'),'<form id="snooze21">'+
 note(tr('Der Artikel bleibt bis zu diesem Termin in „Später lesen“. Danach erscheint er wieder in der Artikelliste.','The article stays in Read later until it returns to your article list at the selected time.'))+
 note(zone)+'<div class="presets">'+pairs.map(([label,local,disabled],n)=>'<button type="button" data-preset="'+n+'" '+(disabled?'disabled':'')+'><span>'+label+'</span><small>'+local.replace('T',' · ')+'</small></button>').join('')+'</div>'+
 '<label class="settingRow">'+tr('Eigener Termin','Custom')+'<input id="local21" type="datetime-local" required value="'+pairs[1][1]+'"></label>'+
 toggleField('unread21',tr('Bei Rückkehr als ungelesen markieren','Mark unread on return'),state.wakeUnread)+'<p class="problem" aria-live="polite"></p>'+
 actionBar((a.wake?'<button type="button" id="now21">'+tr('Termin entfernen','Clear date')+'</button>':'')+'<button type="submit" class="selected">'+tr('Termin speichern','Schedule return')+'</button>')+'</form>')
 switches()
 const local=$('#local21')
 if(a.wake){
  const parts=localParts21(a.wake*1000)
  local.value=parts.year+'-'+parts.month+'-'+parts.day+'T'+parts.hour+':'+parts.minute
  $('#unread21').checked=a.wake_unread
 }
 dialog.querySelectorAll('[data-preset]').forEach(b=>b.onclick=()=>{local.value=pairs[b.dataset.preset][1];local.dispatchEvent(new Event('input'))})
 local.oninput=()=>dialog.querySelectorAll('[data-preset]').forEach(b=>b.classList.toggle('selected',pairs[b.dataset.preset][1]===local.value))
 local.oninput()
 const submit=async(action,options)=>{
  if(entries[i]!==a)return dialog.close()
  const buttons=dialog.querySelectorAll('#now21,#snooze21 [type=submit]')
  buttons.forEach(b=>b.disabled=true)
  try{await file21(i,action,options)}
  catch(err){
   buttons.forEach(b=>b.disabled=false)
   report(err)
  }
 }
 if(a.wake)$('#now21').onclick=()=>submit('later')
 $('#snooze21').onsubmit=e=>{
  e.preventDefault()
  submit('snooze',{zone,local:local.value,unread:$('#unread21').checked})
 }
}
