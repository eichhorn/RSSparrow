function deliveryLabel(status){
 return tr816(...({accepted:['Angenommen','Accepted'],pending:['In Arbeit','Pending'],failed:['Fehlgeschlagen','Failed'],limited:['Limit erreicht','Rate limited'],rejected:['Abgelehnt','Rejected']}[status]||['Unbestätigt','Unconfirmed']))
}
async function shareSettings(view='log',message=''){
 const l=tr816
 modal(l('E-Mail','Email'),'<div class="shareTabs"><button data-mail-view="log">'+l('Versandverlauf','Delivery history')+'</button><button data-mail-view="options">'+l('Absender und Signatur','Identity and signature')+'</button></div><p role="status">'+esc(message)+'</p><div id="sharePanel"></div>')
 const pane=$('#sharePanel')
 for(const button of dialog.querySelectorAll('[data-mail-view]')){
  button.setAttribute('aria-pressed',String(button.dataset.mailView===view))
  button.onclick=()=>shareSettings(button.dataset.mailView)
 }
 if(view==='log')return shareHistory(pane)
 let data
 try{data=await request('mail')}catch(err){
  if(pane.isConnected)pane.textContent=l('Die E-Mail-Einstellungen konnten nicht geladen werden.','Unable to load email settings.')
  return
 }
 if(!pane.isConnected)return
 pane.innerHTML='<div class="service9"><span id="state-mail"></span></div>'
 mailOptions69(pane,data)
 pane.querySelector('details').open=true
}
async function shareHistory(pane){
 const tr=tr816
 try{const events=await request('sharing/history');if(!pane.isConnected)return
 pane.innerHTML=note(tr('Letzte 100 E-Mails. Die Annahme durch den Mailserver bestätigt keine Zustellung.','Last 100 emails. Acceptance by the mail server does not confirm delivery.'))+(events.length?events.map(e=>'<div class="delivery9"><div><strong>'+esc(e.title||'—')+'</strong><small>'+esc(tr('E-Mail','Email'))+' · '+esc(absoluteStamp(e.stamp,false))+'</small>'+(e.failure?'<small>'+esc(mailError69(e.failure))+'</small>':'')+(e.retryable?'<button data-retry69="'+e.id+'">'+tr('Erneut senden …','Resend …')+'</button>':'')+'</div><span class="'+esc(e.status)+'">'+deliveryLabel(e.status)+'</span></div>').join('')+'<button id="clear9" class="danger">'+tr('Verlauf löschen','Clear history')+'</button>':note(tr('Noch keine Einträge','No activity yet')))
 pane.querySelectorAll('[data-retry69]').forEach(b=>b.onclick=()=>retry69(b.dataset.retry69))
 const clear=pane.querySelector('#clear9');if(clear)clear.onclick=async()=>{if(confirm(tr('Gesamten Versandverlauf löschen?','Clear email history?'))){try{await request('sharing/history','DELETE');if(pane.isConnected)shareSettings('log')}catch{clear.disabled=false;notify(tr('Fehler','Error'))}}}
 }catch{pane.textContent=tr('Verlauf nicht verfügbar','History unavailable')}
}
