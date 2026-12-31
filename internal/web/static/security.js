Object.assign(english,{
 'Sicherheit':'Security','Passkeys und Zwei-Faktor-Anmeldung':'Passkeys and two-factor sign-in',
 'Anmelderichtlinien':'Sign-in policies','Lokale Konten und OIDC':'Local accounts and OIDC',
 'Lokale Anmeldung':'Local sign-in','Selbstregistrierung':'Self-registration'
})
const policyNames25=()=>({
 optional:tr816('Freiwillig','Optional'),
 either:tr816('Authenticator oder Passkey','Authenticator or passkey'),
 totp:tr816('Authenticator erforderlich','Authenticator required'),
 passkey:tr816('Passkey erforderlich','Passkey required'),
 both:tr816('Passkey und Authenticator','Passkey and authenticator')
})
function securityError25(code){
 const tr=tr816
 return ({
 reauthenticate:tr('Bitte abmelden und erneut anmelden. Die Bestätigung gilt zehn Minuten.','Sign out and back in. Confirmation lasts ten minutes.'),
 invalid_factor:tr('Code ungültig oder Bestätigung abgelaufen. Bitte starte erneut.','Invalid code or expired challenge. Please start again.'),
 invalid_password:tr('Passwort prüfen.','Check your password.'),
 registration_unavailable:tr('Bitte einen anderen Benutzernamen wählen.','Choose a different username.'),
 setup_code:tr('Einrichtungscode prüfen.','Check the setup code.'),
 registration_closed:tr('Registrierung deaktiviert.','Registration disabled.'),
 local_disabled:tr('Lokale Anmeldung deaktiviert.','Local sign-in disabled.'),
 oidc_admin_required:tr('Zuerst über OIDC als Admin anmelden.','Sign in as an OIDC administrator first.'),
 factor_required:tr('Die Richtlinie verlangt diesen Faktor.','This factor is required by policy.'),
 storage_key:tr('Der Server benötigt den konfigurierten Verschlüsselungsschlüssel.','The server needs its encryption key.'),
 passkey_origin:tr('Passkeys erfordern einen Domainnamen oder localhost.','Passkeys require a domain name or localhost.'),
 invalid_input:tr('Eingaben prüfen.','Check your input.'),
 try_later:tr('Bitte in einer Minute erneut versuchen.','Try again in one minute.'),
 invalid_login:tr('Anmeldung fehlgeschlagen.','Sign-in failed.')
 })[code]||tr('Bestätigung fehlgeschlagen. Bitte neu starten und einen aktuellen Code verwenden.','Verification failed. Restart and use a current code.')
}
async function authRequest25(path,data,method='POST'){
 const res=await fetch('/api/v1/'+path,{method,headers:{'Content-Type':'application/json'},cache:'no-store',body:JSON.stringify(data)})
 const out=await res.json()
 if(!res.ok)throw Object.assign(Error(securityError25(out.error)),{code:out.error})
 return out
}
// A local hint, independent of server-side byte limits and authentication.
function strength25(password,login,name){
 if(!password)return 0
 const lower=password.toLowerCase(),length=Array.from(password).length
 const personal=[login,...name.split(/\s+/)].some(x=>x.length>=3&&lower.includes(x.toLowerCase()))
 if(length<10||new Set(lower).size<6||/(.{1,8})\1{2,}|passwor[dt]|123456|qwert|abcdef|letmein/i.test(lower))return 1
 if(personal||length<15)return 2
 const kinds=[/\p{Lu}/u,/\p{Ll}/u,/\p{N}/u,/[^\p{L}\p{N}]/u].filter(re=>re.test(password)).length
 return (length>=20&&kinds>=2)||(length>=16&&kinds>=3)?4:kinds>=2?3:2
}
function loginForm25(config){
 const host=$('#signin'),signin=$('#login-form'),form=$('#registration-form')
 const name=$('#name25'),login=$('#signup-username'),pw=$('#new-password'),again=$('#confirm-password')
 const enter=$('#create25'),join=$('#signup25'),key=$('#key25'),prev=$('#prev25'),error=$('#loginError25')
 $('#local25').hidden=!config.local
 const provider=config.oidcProvider||'OpenID Connect'
 authAction308($('#enter25'),tr816('Mit Passwort anmelden','Sign in with password'),'password')
 authAction308(key,tr816('Mit Passkey anmelden','Sign in with a passkey'),'passkey')
 authAction308(host.querySelector('a'),config.setupOIDC?tr816('Mit '+provider+' einrichten','Set up with '+provider):tr816('Mit '+provider+' anmelden','Sign in with '+provider),provider)
 if(config.local&&!config.setupOIDC)key.after(host.querySelector('a'))
 const managed=$('#managedSetup')
 managed.hidden=!config.setupOIDC
 if(config.setupOIDC){
  managed.querySelector('h2').textContent=tr816('RSSparrow einrichten','Set up RSSparrow')
  managed.querySelector('p').textContent=tr816('Melde dich zuerst mit einem Konto der Administratorgruppe an. Damit legst du das erste Administratorkonto an.','Sign in with an account in the administrator group to create the first administrator.')
  return
 }
 join.hidden=!config.signup
 key.hidden=!window.PublicKeyCredential
 const emailRow=document.createElement('label')
 emailRow.innerHTML='Email<input type="email" required autocomplete="email" maxlength="254"><small>Without email delivery, password recovery is unavailable.</small>'
 const emailInput=emailRow.querySelector('input')
 $('#nameRow25').after(emailRow)
 let stage=0
 function show(n){
  stage=n
  error.textContent=''
  host.classList.toggle('register25',!!n)
  signin.hidden=!!n
  form.hidden=!n
  $('#joinHead25 small').textContent='Step '+n+' of 2'
  $('#joinHead25 h2').textContent=n===1?(config.setup?'Create your administrator account':'Your account'):'Set a password'
  $('#nameRow25').hidden=n!==1
  emailInput.disabled=emailRow.hidden=n!==1||!!config.setup||!!form.dataset.ticket
  if($('#setupRow67'))$('#setupRow67').hidden=n!==1
  login.readOnly=n===2
  $('#join25').hidden=prev.hidden=pw.disabled=again.disabled=n!==2
  enter.textContent=n===2?'Create account':'Continue'
  host.querySelector('a').hidden=!!n||!config.oidc
  host.scrollTop=0
  if(n===1)name.focus()
  if(n===2){pw.focus();rate()}
 }
 function rate(){
  if(stage!==2)return
  const score=strength25(pw.value,login.value,name.value),characters=Array.from(pw.value).length
  $('#strength25').value=score
  $('#score25').textContent=['Password strength','Weak','Fair','Good','Strong'][score]+' · '+characters+' / 256 characters · minimum 15'
  const match=$('#match25'),same=!!again.value&&again.value===pw.value
  match.classList.toggle('matched',same)
  match.textContent=!again.value?'Enter your password again.':same?'✓ Passwords match.':'Passwords do not match.'
  again.setAttribute('aria-invalid',String(!!again.value&&!same))
 }
 pw.oninput=again.oninput=pw.onchange=again.onchange=()=>{error.textContent='';rate()}
 form.onfocusin=rate
 join.onclick=()=>{signin.reset();show(1)}
 $('#cancelSignup25').onclick=()=>{form.reset();delete form.dataset.ticket;show(0);$('#login-username').focus()}
 prev.onclick=()=>show(1)
 async function begin(path,data){
  error.textContent=''
  const buttons=host.querySelectorAll('button')
  for(const button of buttons)button.disabled=true
  try{
   let next=await authRequest25(path,data)
   if(data.action==='passkey'&&next.stage==='discover'){
    const credential=await ceremony25(next)
    next=await authRequest25('auth/step',{flow:next.flow,credential})
   }
   signin.reset();form.reset();delete form.dataset.ticket;show(0)
   if(path==='setup'&&next.ok){location.reload();return}
   await factorView25(next,false)
  }catch(e){
   if(path==='setup'){
    if(e.code==='registration_closed'){form.reset();location.reload();return}
    if(e.code==='setup_code'||e.code==='registration_unavailable'){
     pw.value=again.value=''
     show(1)
     const field=e.code==='setup_code'?$('#setupCode67'):login
     field.focus();field.select()
    }
   }
   error.textContent=e.name==='NotAllowedError'?'Passkey sign-in cancelled. Please try again.':e.message
  }
  finally{for(const button of buttons)button.disabled=false}
 }
 key.onclick=()=>begin('auth/step',{action:'passkey'})
 signin.onsubmit=e=>{
  e.preventDefault()
  const {login,password}=signin.elements
  begin('login',{login:login.value.trim(),password:password.value})
  password.value=''
 }
 form.onsubmit=e=>{
  e.preventDefault()
  const data={login:login.value.trim(),password:pw.value,name:name.value.trim()}
  if(!data.name||!/^[a-z0-9._@+-]{1,120}$/i.test(data.login)){
   show(1);error.textContent='Enter a name and a valid username. Use letters A–Z, digits or . _ @ + -';return
  }
  if(stage===1)return show(2)
  rate()
  const characters=Array.from(data.password).length
  if(characters<15||characters>256){pw.focus();error.textContent='Your password must be 15–256 characters long.';return}
  if(data.password!==again.value){again.focus();error.textContent='Passwords do not match.';return}
  if(config.setup){
   if(config.codeRequired)data.code=$('#setupCode67').value.trim()
   return begin('setup',data)
  }
  if(form.dataset.ticket)data.token=form.dataset.ticket;else data.email=emailInput.value.trim();begin('register',data)
 }
 $('#cancelSignup25').hidden=!!config.setup
 if(config.setup){
  if(config.codeRequired)$('#nameRow25').insertAdjacentHTML('afterend','<label id="setupRow67">Setup code<input id="setupCode67" type="password" autocomplete="off" spellcheck="false" required aria-describedby="setupHint"><small id="setupHint">Find the code in the <code>setup_code</code> file on your server.</small></label>')
  show(1);return
 }
 show(0)
 if(host.querySelector('.releaseBadge')?.textContent==='demo'){
  signin.hidden=key.hidden=join.hidden=true
  const wrap=document.createElement('div')
  wrap.innerHTML='<p>Explore a shared sample library. Changes reset daily. Please keep personal information out of this demo.</p><button type="button" class="selected">Explore as guest</button>'
  signin.after(wrap)
  wrap.querySelector('button').onclick=()=>begin('login',{login:'guest',password:''})
  return
 }
 mailLogin43(config,show,form)
}

// Keep password manager overlays outside the native dialog top layer.
function closeGuide25(){
 const host=$('#guide25')
 host.hidden=true
 host.replaceChildren()
 $('#app').inert=$('#signin').inert=false
}
function guide25(title,subtitle){
 if(dialog.open)dialog.close()
 const host=$('#guide25')
 $('#app').inert=$('#signin').inert=true
 host.hidden=false
 host.innerHTML='<article aria-labelledby="heading25"><small>'+esc(subtitle)+'</small><h2 tabindex="-1" id="heading25">'+esc(title)+'</h2><div id="factor25"></div><p role="alert"></p></article>'
 host.scrollTop=0
 $('#heading25').focus()
 return $('#factor25')
}

async function ceremony25(step){
 const create=step.stage==='setupKey'
 const parse=create?'parseCreationOptionsFromJSON':'parseRequestOptionsFromJSON'
 if(!window.PublicKeyCredential||!PublicKeyCredential[parse])throw Error(tr816('Bitte einen aktuellen Browser mit Passkey-Unterstützung verwenden.','Use a current browser with passkey support.'))
 const publicKey=PublicKeyCredential[parse](step.options.publicKey)
 const credential=await navigator.credentials[create?'create':'get']({publicKey})
 return credential.toJSON()
}

async function factorView25(step,manage){
 const tr=tr816
 if(step.ok&&!step.codes){
  closeGuide25()
  if(manage)return security25()
  await start()
  if(step.recovered)security25(true)
  return
 }
 const setupOTP=step.stage==='setupOTP',setupKey=step.stage==='setupKey'
 const title=step.codes?tr('Backup-Codes','Backup codes'):setupOTP?tr('Authenticator einrichten','Set up authenticator'):setupKey?tr('Passkey einrichten','Set up passkey'):tr('Anmeldung bestätigen','Verify sign-in')
 const root=guide25(title,setupKey?tr('Passkey · Speichermethode wählen','Passkey · Choose where to save'):tr('Kontosicherheit','Account security'))
 const button=(id,label,primary=false)=>'<button type="button" id="'+id+'" class="'+(primary?'selected':'')+'">'+esc(label)+'</button>'
 const back=button('back25',tr('Abbrechen','Cancel'))
 const label=value=>'<label>'+tr('Bezeichnung','Name')+'<input autocomplete="off" maxlength="80" id="label25" value="'+value+'"></label>'
 function leave(){closeGuide25();if(manage)security25()}
 if(step.codes){
  root.innerHTML=note(tr('Bewahre diese Einmalcodes getrennt vom Passwort auf. Sie werden nur jetzt angezeigt.','Keep these single-use codes separate from your password. You will only see them once.'))+
   '<ol>'+step.codes.map(c=>'<li><code>'+esc(c)+'</code></li>').join('')+'</ol>'+button('copyCodes25',tr('Alle kopieren','Copy all'))+button('saved25',tr('Codes gesichert · Weiter','Codes saved · Continue'),true)
  $('#copyCodes25').onclick=async e=>{
   try{await navigator.clipboard.writeText(step.codes.join('\n'));e.target.textContent=tr('Kopiert','Copied')}
   catch{const range=document.createRange();range.selectNodeContents(root.querySelector('ol'));getSelection().removeAllRanges();getSelection().addRange(range)}
  }
  $('#saved25').onclick=()=>{delete step.codes;root.replaceChildren();factorView25(step,manage)}
  return
 }
 async function advance(fields){
  if(root.getAttribute('aria-busy')==='true')return
  root.setAttribute('aria-busy','true')
  const buttons=root.querySelectorAll('button')
  for(const b of buttons)b.disabled=true
  const alert=root.parentElement.querySelector('[role=alert]')
  alert.textContent=''
  let pending=!!fields.credential
  try{
   if(pending){
    root.closest('article').hidden=true
    try{fields.credential=await ceremony25(step)}
    finally{if(root.isConnected)root.closest('article').hidden=false}
    pending=false
   }
   if(!root.isConnected)return
   const next=await authRequest25('auth/step',{flow:step.flow,...fields})
   if(root.isConnected)await factorView25(next,manage)
  }catch(e){
   if(!root.isConnected)return
   root.removeAttribute('aria-busy')
   if(pending){
    for(const b of buttons)b.disabled=false
    alert.textContent=e.name==='NotAllowedError'?tr('Abgebrochen. Du kannst es erneut versuchen.','Cancelled. You can try again.'):e.message
    return
   }
   root.innerHTML=back
   alert.textContent=e.message
   $('#back25').onclick=leave
  }
 }
 if(step.stage==='choose'){
  root.innerHTML=note(tr('Wähle einen zweiten Faktor für dein Konto.','Choose a factor for your account.'))+button('chooseKey25','Passkey')+button('chooseOTP25','Authenticator')+back
  $('#chooseKey25').onclick=()=>advance({action:'setupKey'})
  $('#chooseOTP25').onclick=()=>advance({action:'setupOTP'})
 }else{
  const useKey=['key','setupKey','discover'].includes(step.stage)
  const backup=['otp','key'].includes(step.stage)
  root.innerHTML=(setupOTP?'<div id="scan25">'+label('Authenticator')+note(tr('Scanne den QR-Code mit deiner Authenticator-App.','Scan the QR code in your authenticator app.'))+
    '<img width="240" height="240" alt="QR-Code"><details><summary>'+tr('Schlüssel manuell eingeben','Enter key manually')+'</summary><code></code></details>'+button('scanned25',tr('Weiter zur Bestätigung','Continue to verification'),true)+'</div>':'')+
   (setupKey?label('Passkey')+note(tr('Wähle im nächsten Fenster deinen Passwortmanager oder dein Gerät. Bestätige dort die Erstellung des Passkeys.','Choose your password manager or device in the next window and confirm the new passkey.')):'')+
   (useKey?button('useKey25',setupKey?tr('Passkey erstellen','Create passkey'):tr('Passkey verwenden','Use passkey'),true):'')+
   (backup?button('backup25',tr('Backup-Code verwenden','Use backup code')):'')+
   '<form id="codeForm25"><label><span>'+tr('Sechsstelliger Code aus der App','Six-digit code from your app')+'</span><input id="code25" autocomplete="one-time-code" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" required></label><button class="selected">'+tr('Bestätigen','Verify')+'</button></form>'+
   (setupOTP?button('rescan25',tr('Zurück zum QR-Code','Back to QR code')):'')+back
  const form=$('#codeForm25'),code=$('#code25')
  form.hidden=useKey||setupOTP
  if(setupOTP){
   const img=root.querySelector('img')
   const url=URL.createObjectURL(new Blob([Uint8Array.from(atob(step.qr),c=>c.charCodeAt(0))],{type:'image/png'}))
   img.onload=img.onerror=()=>URL.revokeObjectURL(url)
   img.src=url
   root.querySelector('code').textContent=step.secret
   function scan(active){
    $('#scan25').hidden=!active
    form.hidden=$('#rescan25').hidden=active
    $('#heading25').textContent=active?tr('1 · App verbinden','1 · Connect your app'):tr('2 · Code bestätigen','2 · Verify code')
    $('#guide25').scrollTop=0
    if(!active)code.focus()
   }
   scan(true)
   $('#scanned25').onclick=()=>scan(false)
   $('#rescan25').onclick=()=>scan(true)
  }
  let recovery=false
  if(backup)$('#backup25').onclick=()=>{
   recovery=true;form.hidden=false
   form.querySelector('span').textContent=tr('Backup-Code','Backup code')
   code.inputMode='text';code.value='';code.removeAttribute('pattern');code.removeAttribute('maxlength');code.focus()
   $('#backup25').hidden=true
  }
  form.onsubmit=e=>{e.preventDefault();advance({code:code.value,action:recovery?'backup':'verify',label:setupOTP?$('#label25').value:''})}
  if(useKey)$('#useKey25').onclick=()=>advance({credential:true,label:setupKey?$('#label25').value:''})
  else if(!setupOTP)code.focus()
 }
 $('#back25').onclick=leave
}

async function security25(recovered=false){
 const tr=tr816
 settingsFrame('security','<div class="settingsStack" id="security25">…</div>')
 const root=$('#security25'),d=await request('security')
 if(!root.isConnected||!dialog.open)return
 if(!d.local){root.innerHTML=note(tr('Deine Anmeldung und zweiten Faktoren werden vom OIDC-Anbieter verwaltet.','Your OIDC provider manages sign-in and authentication factors.'));return}
 const action=(id,label,key='')=>'<button type="button" data-factor="'+id+'" data-key="'+key+'">'+esc(label)+'</button>'
 const remove=tr('Entfernen','Remove')
 const row=(name,detail,buttons)=>'<div class="settingRow"><span>'+esc(name)+'<small>'+esc(detail)+'</small></span>'+buttons+'</div>'
 root.innerHTML=(recovered?note(tr('Backup-Code verwendet. Ersetze den verlorenen Faktor und erstelle neue Codes.','Backup code used. Replace the missing factor and renew codes.')):'')+
 note(tr('Richtlinie · ','Policy · ')+policyNames25()[d.mode])+
 '<h3>Authenticator</h3>'+(d.totp?row(d.label,tr('Aktiv · Einmalcode','Active · one-time code'),action('renameOTP',tr('Umbenennen','Rename'))+action('removeOTP',remove))+(d.extra||[]).map(x=>row(x.label,'TOTP',action('renameOTP',tr('Umbenennen','Rename'),x.id)+action('removeExtra',remove,x.id))).join('')+action('setupOTP',tr('Hinzufügen','Add')):action('setupOTP',tr('Einrichten','Set up')))+
 '<h3>Passkeys</h3>'+d.keys.map(k=>row(k.label||'Passkey', '#'+k.id+' · '+new Date(k.created).toLocaleDateString(state.lang),action('renameKey',tr('Umbenennen','Rename'),k.id)+action('removeKey',remove,k.id))).join('')+
 action('setupKey',tr('Passkey hinzufügen','Add passkey'))+
 (d.totp||d.keys.length?'<h3>'+tr('Backup-Codes','Backup codes')+' · '+d.codes+'</h3>'+action('rotate',tr('Neue Codes erstellen','Generate new codes')):'')+
 note(tr('Bestätige Änderungen innerhalb von zehn Minuten nach der Anmeldung. Andere Web-Sitzungen werden beendet.','Confirm changes within ten minutes of sign-in. Changes end other web sessions.'))
 root.querySelectorAll('[data-factor]').forEach(b=>b.onclick=()=>{
  const id=b.dataset.factor,key=Number(b.dataset.key)
  const target=key?(id.endsWith('Key')?d.keys:d.extra).find(k=>k.id===key)?.label:d.label
  const label=id.startsWith('rename')?prompt(tr('Neuer Name','New name'),target):''
  if(id.startsWith('rename')&&!label?.trim())return
  const heading=label|| (id==='setupKey'?tr('Passkey hinzufügen','Add passkey'):id==='setupOTP'?'Authenticator':id==='rotate'?tr('Backup-Codes ersetzen','Replace backup codes'):remove+' · '+(target||'Passkey #'+key))
  const panel=guide25(heading,tr('Identität bestätigen','Confirm identity'))
  panel.innerHTML=note(id==='rotate'?tr('Alle bisherigen Codes werden ungültig.','This invalidates all existing codes.'):tr('Gib dein aktuelles Passwort ein, um fortzufahren.','Enter your current password to continue.'))+
   '<form id="confirm25"><label>'+tr('Aktuelles Passwort','Current password')+'<input autocomplete="current-password" type="password" required></label><button class="selected">'+(id.startsWith('setup')?tr('Weiter','Continue'):esc(b.textContent))+'</button></form><button type="button" id="back25">'+tr('Abbrechen','Cancel')+'</button>'
  const form=$('#confirm25'),password=form.querySelector('input'),submit=form.querySelector('button')
  $('#back25').onclick=()=>{closeGuide25();security25()}
  password.focus()
  form.onsubmit=async e=>{
   e.preventDefault()
   if(submit.disabled)return
   const data={action:id,key,label,password:password.value}
   password.value=''
   submit.disabled=$('#back25').disabled=true
   try{const step=await authRequest25('auth/step',data);if(panel.isConnected)await factorView25(step,true)}
   catch(e){if(panel.isConnected){
    panel.parentElement.querySelector('[role=alert]').textContent=e.message
    submit.disabled=$('#back25').disabled=false
    password.focus()
   }}
  }
 })
}

async function renewAdmin25(tab,draft){
 const next={id:me.id,tab,draft,until:Date.now()+600000}
 sessionStorage.setItem('adminReturn25',JSON.stringify(next))
 try{
  clearTimeout(saveTimer)
  await chain
  await request('logout','POST')
  if(next.tab && draft?.federated)location.replace('/api/v1/oidc/start')
  else signOut()
 }catch(err){sessionStorage.removeItem('adminReturn25');throw err}
}
function resumeAdmin25(){
 let next
 try{
  next=JSON.parse(sessionStorage.getItem('adminReturn25'))
  sessionStorage.removeItem('adminReturn25')
 }catch{return}
 if(!next||next.until<Date.now()||next.id!==me.id||!canAdmin())return
 if(next.tab==='policy')policy25(next.draft)
 if(next.tab==='backup')backupPage()
}
function mailWarning312(d){
 return '<p class="warning312" role="alert">'+(d.verify?tr816('Kein Mailversand eingerichtet. Die Registrierung ist bis zur Einrichtung gesperrt.','Email delivery is unavailable. Registration is blocked until delivery is configured.'):tr816('Sicherheitsrisiko bei öffentlichem Zugriff. Ohne Mailversand bleiben neue E-Mail-Adressen unbestätigt und ein Passwort-Reset ist nicht möglich. Richte den Mailversand ein.','Security risk on public instances. Without email delivery, new addresses are unverified and users cannot reset passwords. Configure Mail delivery.'))+'</p>'
}
async function policy25(draft){
 const tr=tr816
 settingsFrame('policy','<form id="policy25">…</form>')
 const root=$('#policy25'),d=await request('admin/security')
 if(!root.isConnected)return
 root.innerHTML=toggleField('localLogin25','Lokale Anmeldung',d.local,!d.federated&&d.local)+
 note(tr('Nur OIDC lässt sich ausschließlich nach einer frischen OIDC-Admin-Anmeldung aktivieren.','Only a recently signed-in OIDC admin can enable OIDC-only mode.'))+
 toggleField('register25','Selbstregistrierung',d.signup)+'<div id="warn312">'+mailWarning312(d)+'</div>'+
 note(tr('Jeder mit Zugriff auf diese Instanz kann bei aktiver Registrierung ein lokales User-Konto erstellen.','When enabled, anyone who can reach this instance can create a local User account.'))+
 '<label class="settingRow">'+tr('Lokale Konten','Local accounts')+'<select id="mode25">'+Object.entries(policyNames25()).map(([k,v])=>'<option value="'+k+'" '+(k===d.mode?'selected':'')+'>'+v+'</option>').join('')+'</select></label>'+
 note(tr('Änderungen an Anmeldeart oder Faktorpflicht beenden alle lokalen Sitzungen und widerrufen lokale Reader-Zugänge.','Changing login mode or factor requirements ends all local sessions and revokes local reader devices.'))+
 '<p id="review25" class="caption"></p>'+actionBar('<button class="selected"></button>')
 switches()
 const local=$('#localLogin25'),signup=$('#register25'),mode=$('#mode25'),save=root.querySelector('button.selected'),review=$('#review25')
 const original=JSON.stringify([d.local,d.signup,d.mode])
 if(draft?.original===original){
  local.checked=draft.local;signup.checked=draft.signup;mode.value=draft.mode
 }
 signup.onchange=()=>$('#warn312').hidden=d.ready||!local.checked||!signup.checked
 local.onchange=()=>{signup.onchange();signup.disabled=mode.disabled=!local.checked;if(!local.checked)signup.checked=false}
 local.onchange()
 function render(){
  save.textContent=d.recent?t('Speichern'):tr('Erneut anmelden','Sign in again')
  review.textContent=!d.recent?tr('Die Bestätigung ist abgelaufen. Melde dich erneut an und prüfe deinen Entwurf vor dem Speichern.','Confirmation expired. Sign in again to review your changes before saving.'):
   !draft?'':draft.original===original?tr('Entwurf wiederhergestellt. Bitte prüfen und speichern.','Draft restored. Review and save your changes.'):tr('Die Richtlinie wurde inzwischen geändert. Bitte erneut prüfen.','The policy changed. Review the current settings.')
  review.hidden=!review.textContent
 }
 render()
 root.onsubmit=async e=>{
  e.preventDefault()
  const values={local:local.checked,signup:signup.checked,mode:mode.value}
  if(!d.recent)return renewAdmin25('policy',{...values,original,federated:d.federated})
  if((d.local!==local.checked||d.mode!==mode.value)&&!confirm(tr('Lokale Sitzungen beenden und lokale Reader-Zugänge widerrufen?','End local sessions and revoke local reader devices?')))return
  save.disabled=true
  try{
   const result=await authRequest25('admin/security',values,'PUT')
   if(result.reauth)location.reload()
   else if(root.isConnected){await policy25();if($('#policy25'))feedback(t('Änderungen gespeichert'))}
  }catch(err){
   if(err.code!=='reauthenticate')throw err
   d.recent=false;render()
  }finally{save.disabled=false}
 }
}

async function sessions43(){
 const l=tr816,load=await settingsLoad37('sessions','sessions')
 if(!load)return
 const d=load.result
 settingsFrame('sessions','<div class="settingsStack">'+(d.local?'<h3>E-Mail</h3>'+(d.email?'<p>✓ '+esc(d.email)+'</p>':'<form id="link43"><label class="settingRow">E-Mail<input type="email" required></label><label class="settingRow">'+l('Aktuelles Passwort','Current password')+'<input type="password" autocomplete="current-password" required></label><button>'+l('Bestätigung senden','Send confirmation')+'</button></form>'):'')+
 '<h3>'+l('Web-Sitzungen','Web sessions')+'</h3>'+note(l('Externe Reader und OIDC-Sitzungen beim Anbieter bleiben aktiv.','External readers and upstream OIDC sessions stay active.'))+
 d.items.map(x=>'<div class="settingRow"><span>'+esc(x.agent||'Browser')+'<small>'+new Date(x.seen).toLocaleString(state.lang)+'</small></span>'+(x.current_session?l('Aktuell','Current'):'<button data-end="'+x.sid+'">'+l('Beenden','End')+'</button>')+'</div>').join('')+'<button data-end="others">'+l('Alle anderen beenden','End all others')+'</button></div>')
 for(const b of dialog.querySelectorAll('[data-end]'))b.onclick=async()=>{await request('sessions/'+b.dataset.end,'DELETE');if(b.isConnected&&dialog.open)sessions43()}
 if($('#link43'))$('#link43').elements[0].value=d.pendingEmail||''
 if($('#link43'))$('#link43').onsubmit=async e=>{e.preventDefault();const f=e.target;try{await request('verify-email','POST',{email:f.elements[0].value,password:f.elements[1].value});notify(l('Postfach prüfen','Check your inbox'))}finally{f.reset()}}
}
async function access43(){
 const l=tr816,load=await settingsLoad37('access43','admin/access')
 if(!load)return
 const d=load.result
 settingsFrame('access43','<div class="settingsStack"><h3>'+l('Lokale Konten','Local accounts')+'</h3>'+
 note(l('Öffentliche Registrierung unter Anmelderichtlinien. Einladungen funktionieren auch bei geschlossener Registrierung. Beide benötigen lokale Anmeldung.','Public registration is under Sign-in policies. Invitations work with closed registration. Both require local sign-in.'))+
 (d.open&&d.local&&!d.ready?mailWarning312(d):'')+
 note(l('Bei aktivem Mailversand ist der Bestätigungscode Pflicht.','With email delivery enabled, a verification code is required.'))+
 toggleField('verify43',l('Registrierung ohne Mailversand sperren','Block registration without email delivery'),d.verify)+toggleField('invites43',l('Einladungen erlauben','Allow invitations'),d.invites)+
 '<label class="settingRow">'+l('Protokoll aufbewahren (Tage)','Audit retention (days)')+'<input type="number" min="1" max="365" id="days43" value="'+d.days+'"></label>'+actionBar('<button class="selected" id="save43">'+t('Speichern')+'</button>')+
 (d.invites&&d.local?'<h3>'+l('Einladungen · 24 Stunden','Invitations · 24 hours')+'</h3><form id="invite43"><input aria-label="Email" type="email" required><button>'+l('Einladen','Invite')+'</button></form>'+d.pending.map(x=>'<div class="settingRow"><span>'+esc(x.address)+'</span><button data-again="'+esc(x.address)+'">'+l('Erneut','Resend')+'</button><button data-revoke="'+x.id+'">'+l('Widerrufen','Revoke')+'</button></div>').join(''):'')+
 '<h3 id="audit43">'+l('Zugriffsprotokoll','Audit log')+'</h3><input id="filter43" type="search" aria-label="'+l('Protokoll durchsuchen','Search audit log')+'" placeholder="'+l('Konto, Ereignis oder Datum','Account, event or date')+'">'+
 '<ol id="events43" aria-labelledby="audit43"></ol><p id="empty43" role="status" hidden></p></div>')
 const list=$('#events43'),query=$('#filter43'),empty=$('#empty43')
 const update=async p=>{try{await request('admin/access','POST',p);if(list.isConnected&&dialog.open)await access43()}catch{notify(l('SMTP und aktuelle Anmeldung prüfen','Check SMTP and recent sign-in'))}}
 $('#save43').onclick=()=>update({verify:$('#verify43').checked,invites:$('#invites43').checked,days:+$('#days43').value})
 if($('#invite43'))$('#invite43').onsubmit=e=>{e.preventDefault();update({email:e.target.elements[0].value})}
 for(const b of dialog.querySelectorAll('[data-again],[data-revoke]'))b.onclick=()=>update(b.dataset.again?{email:b.dataset.again}:{revoke:+b.dataset.revoke})
 const clock=formatter(state.lang,{dateStyle:'medium',timeStyle:'medium'})
 const rows=d.events.map(x=>{
  const date=new Date(x.at),stamp=clock.format(date)
  const status=x.success?l('Erfolgreich','Success'):l('Fehlgeschlagen','Failed')
  const event=x.event+(x.target?' #'+x.target:'')
  const words=searchable37([stamp,x.at,x.actor,event,status].join(' '))
  const html='<li><b>'+esc(event)+'</b><span class="auditResult'+(x.success?'':' failed')+'">'+
   '<span aria-hidden="true">'+(x.success?'✓':'×')+'</span> '+status+'</span>'+
   '<span class="auditDetail">'+esc(x.actor)+' · <time datetime="'+date.toISOString()+'">'+esc(stamp)+'</time></span></li>'
  return {words,html}
 })
 query.oninput=()=>{
  const text=searchable37(query.value.trim())
  list.innerHTML=rows.filter(row=>row.words.includes(text)).map(row=>row.html).join('')
  empty.hidden=!!list.childElementCount
  empty.textContent=empty.hidden?'':rows.length?l('Keine Treffer','No matches'):l('Noch keine Einträge','No events yet')
 }
 query.oninput()
}
function if(host.querySelector('.releaseBadge')?.textContent==='demo'){
  signin.hidden=key.hidden=join.hidden=true
  const wrap=document.createElement('div')
  wrap.innerHTML='<p>Explore a shared sample library. Changes reset daily. Please keep personal information out of this demo.</p><button type="button" class="selected">Explore as guest</button>'
  signin.after(wrap)
  wrap.querySelector('button').onclick=()=>begin('login',{login:'guest',password:''})
  return
 }
 mailLogin43(config,show,form){
 const match=location.hash.match(/^#account=(link|reset|invite|signup|verify)\.([A-Za-z0-9_-]+)$/)
 if(match)history.replaceState(null,'',location.pathname)
 if(!config.local)return
 const error=$('#loginError25')
 if(match?.[1]==='link'){
  if(confirm('Link this email address to your signed-in account?'))authRequest25('recovery',{kind:'link',token:match[2]}).then(()=>alert('Email verified.')).catch(()=>alert('Invalid link or expired session.'))
  return
 }
 const box=document.createElement('form')
 box.hidden=true;box.method='post';$('#local25').append(box)
 function open(kind,token,email=''){
  $('#login-form').hidden=true
  box.hidden=false
  const verify=kind==='verify',reset=kind==='reset'&&token
  error.textContent=''
  box.innerHTML='<h2>'+(verify?'Check your email':kind==='signup'?'Verify your email':'Reset your password')+'</h2>'+
   (verify?'<p>Enter the six-digit verification code from RSSparrow. It expires in 10 minutes.</p><label>Verification code<input class="code312" type="text" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" autocomplete="one-time-code" required></label>':reset?'<label>New password<input type="password" autocomplete="new-password" required></label><label>Confirm password<input type="password" autocomplete="new-password" required></label>':'<label>Email<input type="email" autocomplete="email" maxlength="254" required></label>')+
   '<button class="selected">'+(verify?'Verify code':reset?'Save password':kind==='signup'?'Send verification code':'Send reset link')+'</button>'+
   (verify?'<button type="button" class="resend312">Request a new code</button>':'')+'<button type="button">Back to sign in</button>'
  if(kind==='signup' && config.signupInfo?.notice){
   const info=config.signupInfo,details=document.createElement('details'),summary=document.createElement('summary'),text=document.createElement('p')
   summary.textContent='How we use your email'
   text.textContent=[info.operator,info.contact,info.notice].filter(Boolean).join('\n\n')
   text.style.whiteSpace='pre-line'
   details.style.cssText='font-size:14px;line-height:1.55;text-align:left;overflow-wrap:anywhere'
   summary.style.cursor='pointer'
   details.append(summary,text)
   box.querySelector('button').before(details)
  }
  if(verify)box.querySelector('.resend312').onclick=()=>open('signup',null,email)
  else if(!reset)box.elements[0].value=email
  box.lastElementChild.onclick=()=>location.reload()
  box.elements[0].focus()
  box.onsubmit=async e=>{
   e.preventDefault()
   const v=box.elements[0].value,submit=box.querySelector('.selected')
   if(reset&&(v!==box.elements[1].value||Array.from(v).length<15||Array.from(v).length>256)){error.textContent='Enter matching passwords of 15–256 characters.';return}
   submit.disabled=true;error.textContent=''
   try{
    const out=await authRequest25('recovery',verify?{kind,challenge:token,code:v}:reset?{kind,token,password:v}:{kind,email:v})
    if(!submit.isConnected)return
    if(kind==='signup')return open('verify',out.challenge,v)
    box.reset();box.hidden=true
    if(verify){form.dataset.ticket=out.ticket;show(1);return}
    show(0);error.textContent=reset?'Password updated. Please sign in.':'If your request is eligible, you will receive an email.'
   }catch(err){
    error.textContent=err.code==='try_later'?'Too many attempts. Please wait and request a new code.':verify?'Incorrect or expired code. Try again or request a new code.':kind==='signup'?'Could not send the verification code. Check your email address or contact the administrator.':'Request failed. Check the link or email address.'
   }finally{submit.disabled=false}
  }
 }
 const b=document.createElement('button');b.type='button';b.textContent='Forgot your password?';b.onclick=()=>open('reset');$('#login-form').append(b)
 if(config.verify)$('#signup25').onclick=()=>open('signup')
 if(['reset','verify'].includes(match?.[1]))open(match[1],match[2])
 else if(match){form.dataset.ticket=match[2];show(1)}
}

// Local artwork keeps the signed-out screen free of third-party requests.
function authAction308(button,label,kind){
 const marks={
  "Pocket ID": "/idp-pocket-id.svg",
  "Authelia": "/idp-authelia.svg",
  "ZITADEL": "/idp-zitadel.svg",
  "Keycloak": "/idp-keycloak.svg",
  "Kanidm": "/idp-kanidm.svg",
  "Logto": "/idp-logto.svg",
  "Dex": "/idp-dex.svg",
  "Apereo CAS": "/idp-cas.png",
  "Casdoor": "/idp-casdoor.png",
  "Ory Hydra": "/idp-hydra.svg",
  "Microsoft Entra ID": "/idp-microsoft-entra-id.svg",
  "Google": "/idp-google.svg",
  "Okta": "/idp-okta.svg",
  "Auth0": "/idp-auth0.svg"
}
 if(Object.hasOwn(marks,kind)){
  const mark=document.createElement('img')
  mark.className='providerMark';mark.alt='';mark.src=marks[kind]
  button.replaceChildren(mark,document.createTextNode(label))
  return
 }
 const glyphs={
  password:'M5 10h14v11H5z M8 10V7a4 4 0 0 1 8 0v3 M12 14v3',
  oidc:'M13 3v18 M10 7a7 7 0 1 0 0 14 M16 7l5 4 M21 6v5h-5'
 }
 const svg=document.createElementNS('http://www.w3.org/2000/svg','svg')
 svg.setAttribute('aria-hidden','true')
 if(kind==='authentik'){
  // Original color icon from https://goauthentik.io/img/press-kit/icon-color.svg
  svg.setAttribute('viewBox','0 0 1000 1000')
  for(const d of ['M829.67,0h-425.28c-93.1,0-169.27,76.17-169.27,169.27v425.28c0,93.1,76.17,169.27,169.27,169.27h50.18v-165.68h324.96v165.68h50.14c93.1,0,169.27-76.17,169.27-169.27V169.27C998.94,76.17,922.77,0,829.67,0ZM755.98,463.53H235.4v-114.49h268.96v-158.97h43.68v94.7h25.61v-94.7h30.88v69.64h25.61v-69.64h30.88v116.35h25.61v-116.35h43.68v158.97h25.69v114.49Z', 'M237.36,342.19h-.02c-25.34-34.27-63.32-69.15-105.42-69.15-48.4.03-92.89,26.58-115.91,69.15-48.08,83.85,18.39,196.94,115.91,194.36,75.46,0,137.69-111.95,137.69-131.75,0-8.76-12.18-35.49-32.25-62.61ZM77.32,342.19c27.16-23.43,66.59-30.27,95.1,0h.02c21.51,19.51,40.28,47.91,47.08,62.35-84.6,176.88-232.87,26.13-142.2-62.35Z']){
   const mark=document.createElementNS(svg.namespaceURI,'path')
   mark.setAttribute('d',d)
   mark.setAttribute('transform','translate(1 117.03)')
   mark.setAttribute('fill','#fd4b2d')
   mark.setAttribute('stroke','none')
   svg.append(mark)
  }
  button.replaceChildren(svg,document.createTextNode(label))
  return
 }
 svg.setAttribute('viewBox','0 0 24 24')
 if(kind==='passkey'){
  svg.style.strokeWidth='2.1'
  for(const [d,solid] of [['M11.6 6a3.6 3.6 0 1 1-7.2 0 3.6 3.6 0 1 1 7.2 0 M1.5 20v-1a6.5 6.5 0 0 1 8-6.3',false],['M17 7a3.7 3.7 0 1 1 7 0q-.8 2.8-3.8 2.8L17 13v2h-2v2h-4v-3L17 8ZM22 5.7a1.5 1.5 0 1 0-3 0 1.5 1.5 0 1 0 3 0',true]]){
   const part=document.createElementNS(svg.namespaceURI,'path')
   part.setAttribute('d',d)
   if(solid){part.setAttribute('fill','currentColor');part.setAttribute('fill-rule','evenodd');part.setAttribute('stroke','none')}
   svg.append(part)
  }
  button.replaceChildren(svg,document.createTextNode(label))
  return
 }
 const path=document.createElementNS(svg.namespaceURI,'path')
 path.setAttribute('d',Object.hasOwn(glyphs,kind)?glyphs[kind]:glyphs.oidc)
 svg.append(path);button.replaceChildren(svg,document.createTextNode(label))
}
