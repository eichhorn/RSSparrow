function mailTabs69(active){
 const tr=tr816
 return '<div class="shareTabs">'+[tr('Versand','Outgoing')+' · SMTP',tr('Empfang','Incoming')+' · IMAP'].map((title,i)=>'<button type="button" data-mail69="'+i+'" aria-pressed="'+(active===i)+'">'+title+'</button>').join('')+'</div>'
}
function bindMail69(){
 dialog.querySelectorAll('[data-mail69]').forEach(b=>b.onclick=()=>b.dataset.mail69==='0'?mailPage():imapPage69())
}
function inboxStatus69(r){
 const l=tr816
 const msgs={tested:['Verbindung und Ordner geprüft','Connection and folder verified'],connect:['Server oder TLS prüfen','Check server or TLS'],login:['IMAP-Anmeldung fehlgeschlagen','IMAP login failed'],folder:['Ordner nicht verfügbar','Folder unavailable'],search:['Suche fehlgeschlagen','Search failed'],fetch:['Abruf unterbrochen','Fetch interrupted'],store:['Speichern fehlgeschlagen','Storage failed'],config:['Konfiguration prüfen','Check configuration']}
 return (r.Status==='ok'?'':l(...(msgs[r.Status]||msgs.config)))+(r.Status==='tested'?'':(r.Status==='ok'?'':' · ')+r.Imported+l(' neu · ',' new · ')+r.Skipped+l(' übersprungen · ',' skipped · ')+r.Invalid+l(' ungültig',' invalid'))
}
function inboxHistory69(rows){
 return rows.map(r=>'<div class="delivery9"><small>'+esc(absoluteStamp(r.Stamp,false))+'</small><span>'+esc(inboxStatus69(r))+'</span></div>').join('')||note(tr816('Noch kein Abruf','No checks yet'))
}
async function imapPage69(){
 requireAdmin()
 const l=tr816,load=await settingsLoad37('mail','admin/users')
 if(!load)return
 const users=load.result.filter(u=>u.enabled)
 settingsFrame('mail',mailTabs69(1)+note(l('Pro Konto ein eigenes Postfach oder einen getrennten Ordner verwenden. Der Nutzer kann den Adressfilter selbst ändern.','Use a separate mailbox or isolated folder per account. The user can change the address filter.'))+
 '<label class="settingRow">'+l('Zielkonto','Destination')+'<select id="target69">'+users.map(u=>'<option value="'+u.id+'">'+esc(u.login)+'</option>').join('')+'</select></label><div class="settingsStack" id="imap69"></div>')
 bindMail69()
 const target=$('#target69'),panel=$('#imap69')
 async function render(message=''){
 const path='admin/inboxes/'+target.value
 target.disabled=true;panel.textContent='…'
 try{
 const d=await request(path)
 if(!panel.isConnected)return
 const c=d.config
 const field=(k,title,type='text')=>'<label class="settingRow">'+title+'<input autocomplete="'+(type==='password'?'new-password':'off')+'" type="'+type+'" name="'+k+'" value="'+esc(String(c[k]))+'" '+(type==='password'&&d.stored?'placeholder="••••••••"':'required')+'></label>'
 panel.innerHTML=note(l('Empfängerfilter','Recipient filter')+' · '+(d.address||l('Gesamter Ordner','Entire folder')))+
 '<form id="imapForm69"><fieldset '+(d.managed?'disabled':'')+'>'+field('Host','IMAP · TLS')+field('Port','Port','number')+field('User',l('Benutzername','Username'))+field('Password',l('App-Passwort','App password'),'password')+field('Folder',l('Ordner','Folder'))+
 '<label class="settingRow">'+l('Alle fünf Minuten abrufen','Check every five minutes')+'<input name="Active" type="checkbox" '+(c.Active?'checked':'')+'></label></fieldset>'+
 note(l('Nur lesend. Beim ersten Abruf die neuesten 25 Nachrichten, danach bis zu 25 neue je Durchlauf. Maximal 2 MB pro Nachricht.','Read-only. Starts with the latest 25 messages, then up to 25 new messages per run. Maximum 2 MB per message.'))+
 '<div class="mailActions">'+(d.managed?note(l('Über Compose verwaltet','Managed by Compose')):'<button class="selected">'+t('Speichern')+'</button>')+
 '<button type="button" data-op="test" '+(d.stored?'':'disabled')+'>'+l('Verbindung prüfen','Test connection')+'</button><button type="button" data-op="sync" '+(c.Active?'':'disabled')+'>'+l('Jetzt abrufen','Fetch now')+'</button></div><p role="status">'+esc(message)+'</p></form><h3>'+l('Letzte Prüfungen','Recent checks')+'</h3>'+inboxHistory69(d.history)
 switches()
 const form=$('#imapForm69'),status=form.querySelector('[role=status]')
 form.oninput=()=>{form.querySelectorAll('[data-op]').forEach(b=>b.disabled=true);status.textContent=l('Vor dem Test speichern.','Save before testing.')}
 async function run(op,body){
 form.inert=true;target.disabled=true;status.textContent='…'
 try{
 const res=await request(path+(op?'/'+op:''),op?'POST':'PATCH',body)
 if(panel.isConnected)await render(op?inboxStatus69(res):l('Gespeichert','Saved'))
 }catch(err){status.textContent=err.code==='imap_busy'?l('Abruf läuft. Später erneut versuchen.','Busy. Try again shortly.'):l('Einstellungen, Passwort und App-Verschlüsselungsschlüssel prüfen.','Check settings, password and application encryption key.')}
 finally{form.inert=false;target.disabled=false}
 }
 form.onsubmit=e=>{e.preventDefault();const obj=Object.fromEntries(new FormData(form));obj.Port=Number(obj.Port);obj.Active=form.elements.Active.checked;run('',obj)}
 form.querySelectorAll('[data-op]').forEach(b=>b.onclick=()=>run(b.dataset.op,{}))
 }catch{panel.textContent=l('Postfach nicht verfügbar.','Mailbox unavailable.')}
 finally{target.disabled=false}
 }
 if(users.some(u=>u.id===me.id))target.value=String(me.id)
 target.onchange=()=>render();await render()
}
function mailReason69(data){
 const l=tr816
 return data.enabled?l('SMTP aktiv','SMTP enabled'):data.reason==='mail_config'?l('SMTP nicht eingerichtet oder ungültig','SMTP missing or invalid'):l('SMTP-Versand deaktiviert. Testmails bleiben möglich.','SMTP delivery is off. Test emails still work.')
}
function mailOptions69(pane,d){
 const l=tr816
 pane.querySelector('#state-mail').textContent=mailReason69(d)
 const row=pane.querySelector('#state-mail').closest('.service9')
 row.insertAdjacentHTML('beforeend','<details class="mailPrefs69"><summary>'+l('Absender und Signatur','Identity and signature')+'</summary><form class="settingsStack">'+
 '<label class="settingRow">'+l('Profilnamen verwenden','Use profile name')+'<input name="personal" type="checkbox" '+(d.personal?'checked':'')+'></label>'+
 note(d.reply?l('Mit Profilnamen gehen Antworten an ','With your profile name, replies go to ')+d.reply:l('Antworten gehen an die konfigurierte Serveradresse.','Replies go to the server address.'))+
 '<label>'+l('Signatur','Signature')+'<textarea name="signature" rows="3" maxlength="250">'+esc(d.signature)+'</textarea></label><div><button>'+t('Speichern')+'</button></div><small role="status"></small></form></details>')
 const form=row.querySelector('form')
 switches()
 form.onsubmit=async e=>{e.preventDefault();const label=form.querySelector('small');try{await request('mail','PATCH',{personal:form.elements.personal.checked,signature:form.elements.signature.value});label.textContent=l('Gespeichert','Saved')}catch{label.textContent=l('Fehler beim Speichern','Unable to save')}}
 if(!d.enabled&&canAdmin()){
 const b=document.createElement('button');b.textContent=l('Mailversand konfigurieren','Configure mail delivery');b.onclick=mailPage;row.prepend(b)
 }
}
async function retry69(id){
 try{
 const {article,message:m}=await request('sharing/history/'+id+'/retry')
 modal(tr816('Erneut senden','Retry delivery'),'<form id="retry69"><label>'+tr816('An','To')+'<input name="to" type="email" required></label><label>'+tr816('Betreff','Subject')+'<input name="subject" required></label><p class="note">'+tr816('Bei unbestätigter Zustellung sind Duplikate möglich.','Unconfirmed deliveries may arrive twice.')+'</p><div class="preview818"></div><div class="mailActions"><button type="button">'+tr816('Zurück','Back')+'</button><button class="selected">'+tr816('Erneut senden','Resend')+'</button></div><p role="status"></p></form>')
 const f=$('#retry69')
 f.elements.to.value=m.To;f.elements.subject.value=m.Subject;f.querySelector('button').onclick=()=>shareSettings('log')
 const d=await request('mail')
 f.querySelector('.preview818').textContent=m.Body+(d.signature?'\n\n—\n'+d.signature:'')
 f.onsubmit=async e=>{e.preventDefault();f.inert=true
 try{await request('articles/'+article+'/mail','POST',{To:f.elements.to.value,Subject:f.elements.subject.value,Body:m.Body});if(f.isConnected)shareSettings('log',tr816('Vom Mailserver angenommen','Accepted by mail server'))}
 catch(err){f.querySelector('[role=status]').textContent=mailError69(err.code)}
 finally{f.inert=false}}
 }catch{notify(tr816('Entwurf nicht verfügbar','Draft unavailable'))}
}
