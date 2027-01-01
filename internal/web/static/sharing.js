function mailError69(code){
  const messages={
   mail_disabled:['SMTP-Versand deaktiviert','SMTP delivery is off'],
   invalid_input:['Gespeicherte SMTP-Einstellungen und Adressen prüfen.','Check saved SMTP settings and addresses.'],
   mail_limit:['Stündliches Versandlimit erreicht.','Hourly mail limit reached.'],
   mail_config:['Gespeicherte Konfiguration nicht lesbar.','Cannot read saved configuration.'],
   smtp_dns:['SMTP-Hostname nicht auflösbar.','SMTP hostname could not be resolved.'],
   smtp_connect:['Server nicht erreichbar. Port und Firewall prüfen.','Server unreachable. Check port and firewall.'],
   smtp_timeout:['Zeitüberschreitung. Port und TLS-Modus prüfen.','Timed out. Check port and TLS mode.'],
   smtp_certificate:['TLS-Zertifikat ungültig. Hostname und Zertifikatskette prüfen.','Invalid TLS certificate. Check hostname and certificate chain.'],
   smtp_greeting:['SMTP-Begrüßung fehlgeschlagen. Port und TLS-Modus prüfen.','SMTP greeting failed. Check port and TLS mode.'],
   smtp_starttls:['Server bietet kein STARTTLS an.','Server does not offer STARTTLS.'],
   smtp_tls:['TLS-Verbindung fehlgeschlagen. TLS meist auf 465, STARTTLS auf 587.','TLS negotiation failed. Typically TLS on 465 or STARTTLS on 587.'],
   smtp_mechanism:['Server bietet weder PLAIN noch LOGIN über TLS an.','Server offers neither PLAIN nor LOGIN over TLS.'],
   smtp_auth:['SMTP-Anmeldung abgelehnt. SMTP-Freigabe und ggf. App-Passwort prüfen.','SMTP sign-in rejected. Check SMTP access and any required app password.'],
   smtp_sender:['Absender abgelehnt.','Sender rejected.'],smtp_recipient:['Empfänger abgelehnt.','Recipient rejected.'],
   smtp_data:['Annahme der Nachricht unbestätigt.','Message acceptance unconfirmed.']
  }
return tr816(...(messages[code]||['Versand unbestätigt. Bitte Verlauf prüfen.','Delivery unconfirmed. Check history.']))
}
async function mailPage(){
 requireAdmin()
 const tr=tr816
 settingsFrame('mail',note(tr('Lade …','Loading …')))
 const pane=$('.settingsContent')
 let data
 try{data=await request('admin/mail')}catch{if(pane.isConnected)pane.querySelector('.feedback').textContent=tr('Mail-Konfiguration nicht verfügbar. Schlüssel prüfen.','Mail configuration unavailable. Check the key.');return}
 if(!pane.isConnected)return
 const m=data.config,lock=!data.writable
 const row=(k,label,type='text',required=false)=>'<label class="settingRow">'+label+'<input autocomplete="'+(type==='password'?'new-password':'off')+'" name="'+k+'" type="'+type+'" '+(required?'required ':'')+(k==='Enabled'?(m.Enabled?'checked':''):'value="'+esc(String(m[k]||''))+'"')+(k==='Password'&&data.stored?' placeholder="••••••••"':'')+'></label>'
 const info=data.managed?tr('Über Compose verwaltet','Managed by Compose'):lock?tr('App-Verschlüsselungsschlüssel fehlt','Application encryption key unavailable'):tr('Passwörter werden verschlüsselt gespeichert. Bei einem Serverwechsel erneut eingeben.','Passwords are encrypted. Re-enter after changing the server.')
 settingsFrame('mail',mailTabs69(0)+note(info)+'<form id="smtp"><fieldset '+(lock?'disabled':'')+'>'+row('Enabled',tr('Versand aktiv','Enable sending'),'checkbox')+row('Host','SMTP Host','text',true)+row('Port','Port','number',true)+'<label class="settingRow">'+tr('Verschlüsselung','Encryption')+'<select name="Mode"><option value="starttls">STARTTLS (587)</option><option value="tls">TLS (465)</option></select></label>'+row('User',tr('Benutzername (optional)','Username (optional)'))+row('Password',tr('Passwort','Password'),'password')+row('Name',tr('Anzeigename','Display name'))+row('From',tr('Absender','From'),'email',true)+row('Reply','Reply-To','email')+(lock?'':'<button class="selected">'+t('Speichern')+'</button>')+'</fieldset></form><hr><h3>'+tr('Gespeicherte Konfiguration testen','Test saved configuration')+'</h3><div class="mailActions"><button id="probe">'+tr('Verbindung prüfen','Test connection')+'</button></div><form id="testMail" class="mailActions"><input type="email" required aria-label="'+tr('Empfänger','Recipient')+'" placeholder="'+tr('Empfänger','Recipient')+'"><button>'+tr('Testmail senden','Send test email')+'</button></form>')
 bindMail69()
 const f=$('#smtp'),feedback=$('.feedback'),test=$('#testMail'),probe=$('#probe');f.elements.Mode.value=m.Mode
 const warning=document.createElement('p')
 warning.className='caption';warning.textContent=tr('Versand ist aus. Testmails funktionieren trotzdem. Zum Teilen Versand aktivieren und speichern.','Sending is off. Test emails still work. Enable sending and save to share articles.')
 f.before(warning);warning.hidden=m.Enabled
 const hint=document.createElement('p')
 hint.className='note'
 hint.setAttribute('role','status')
 f.elements.Mode.closest('label').after(hint)
 function transportHint(){
  const port=Number(f.elements.Port.value),mode=f.elements.Mode.value
  hint.textContent=port===465&&mode==='starttls'?tr('Port 465 erwartet meist direktes TLS.','Port 465 typically requires direct TLS.'):port===587&&mode==='tls'?tr('Port 587 erwartet meist STARTTLS.','Port 587 typically requires STARTTLS.'):''
  hint.hidden=!hint.textContent
 }
 f.addEventListener('input',transportHint)
 transportHint()
 async function execute(button,path,body,success){
 feedback.classList.remove('failed');button.disabled=true;feedback.textContent='…'
 try{await request(path,path==='admin/mail'?'PATCH':'POST',body);feedback.textContent=success;return true}
 catch(err){
  feedback.textContent=mailError69(err.code)
  feedback.classList.add('failed')
 }
 finally{button.disabled=false}
 }
 f.oninput=()=>{probe.disabled=true;test.querySelector('button').disabled=true;feedback.textContent=tr('Vor dem Test speichern.','Save before testing.')}
 f.onsubmit=async e=>{e.preventDefault();if(lock)return;const d=Object.fromEntries(new FormData(f));d.Enabled=f.elements.Enabled.checked;d.Port=Number(d.Port);if(await execute(f.querySelector('button'),'admin/mail',d,tr('Gespeichert','Saved'))){warning.hidden=d.Enabled;f.elements.Password.value='';f.elements.Password.placeholder=d.User?'••••••••':'';probe.disabled=false;test.querySelector('button').disabled=false}}
 probe.onclick=()=>execute(probe,'admin/mail/test',{},tr('Verbindung erfolgreich','Connection successful'))
 test.onsubmit=e=>{e.preventDefault();execute(test.querySelector('button'),'admin/mail/test',{To:test.querySelector('input').value},tr('Vom Mailserver angenommen','Accepted by mail server'))}
}
const formats818={url:['Nur Link','Link only'],title:['Titel und Link','Title and link'],excerpt:['Titel, Link und Auszug','Title, link and excerpt'],full:['Vollständiger Text und Link','Full text and link'],selection:['Markierter Text und Link','Selected text and link']}
const textFormats818={title:['Titel','Title'],excerpt:['Titel und Auszug','Title and excerpt'],full:['Vollständiger Text','Full text'],selection:['Markierter Text','Selected text']}
const choices818=(v,allowed,labels)=>allowed.map(k=>'<option value="'+k+'" '+(k===v?'selected':'')+'>'+tr816(...labels[k])+'</option>').join('')
async function sharePage(chosen=''){
 const article=entries[current]
 if(!article)return
 const l=tr816
 const selected=typeof chosen==='string'&&chosen?chosen:passage70(window.getSelection())
 const text=$('#reader .fullArticle')?.innerText||article.content||''
 const formats=[...(article.url?['url']:[]),'title',...(article.summary?['excerpt']:[]),...(text?['full']:[]),...(selected?['selection']:[])]
 const initial=selected?'selection':'title'
 const subject=(article.title||'RSSparrow').replace(/[\r\n]/g,' ').slice(0,200)
 modal(l('Per E-Mail teilen','Share by email'),'<form id="compose818">'+
  '<label>'+l('An','To')+'<input required type="email" name="to" autocomplete="email" list="recent69"><datalist id="recent69"></datalist></label>'+
  '<label>'+l('Betreff','Subject')+'<input required name="subject" maxlength="240" value="'+esc(subject)+'"></label>'+
  '<label>'+l('Inhalt','Content')+'<select name="format">'+choices818(initial,formats,article.url?formats818:textFormats818)+'</select></label>'+
  '<textarea rows="3" maxlength="4000" aria-label="'+l('Kommentar','Comment')+'" placeholder="'+l('Kommentar hinzufügen …','Add a comment …')+'"></textarea>'+
  '<h3>'+l('Vorschau','Preview')+'</h3><div class="preview818"></div><p role="status"></p>'+
  '<div class="mailActions"><button type="button" id="mailHistory">'+l('Verlauf','History')+'</button><button type="button" id="mailIdentity">'+l('Signatur','Signature')+'</button>'+
  '<button class="selected" type="submit" disabled>'+l('Senden','Send')+'</button></div></form>')
 const form=$('#compose818'),status=form.querySelector('[role=status]'),send=form.querySelector('[type=submit]')
 const draft=()=>{
  const kind=form.elements.format.value
  return [form.querySelector('textarea').value.trim(),kind==='url'?'':article.title||subject,article.url,
   {selection:selected,excerpt:article.summary,full:text}[kind]].filter(Boolean).join('\n\n')
 }
 let signature=''
 const update=()=>{form.querySelector('.preview818').textContent=draft()+(signature?'\n\n—\n'+signature:'')}
 form.oninput=update
 update()
 const open=view=>{
  if((form.elements.to.value||form.querySelector('textarea').value||form.elements.subject.value!==subject)&&!confirm(l('Entwurf verwerfen?','Discard this draft?')))return
  shareSettings(view)
 }
 $('#mailHistory').onclick=()=>open('log')
 $('#mailIdentity').onclick=()=>open('options')
 form.onsubmit=async event=>{
  event.preventDefault()
  if(send.disabled)return
  send.disabled=true
  status.textContent='…'
  try{
   await request('articles/'+article.id+'/mail','POST',{To:form.elements.to.value,Subject:form.elements.subject.value,Body:draft()})
   if(form.isConnected){dialog.close();notify(l('Vom Mailserver angenommen','Accepted by mail server'))}
  }catch(err){status.textContent=mailError69(err.code)}
  finally{send.disabled=false}
 }
 try{
  const data=await request('mail')
  if(!form.isConnected)return
  send.disabled=!data.enabled
  if(!data.enabled)status.textContent=mailReason69(data)
  signature=data.signature
  update()
  for(const address of data.recipients||[])form.querySelector('datalist').append(new Option(address,address))
 }catch{status.textContent=l('Dienst nicht verfügbar','Service unavailable')}
}
