english['Server und Gerät']='Server and device'
Object.assign(english,{
 'Eigene Sitzung geschützt':'Current session protected','Persönlich':'Personal','Mein Konto':'My account','Profil und Rolle':'Profile and role','Lesen und Darstellung':'Reading and appearance',
 'Feeds und Ordner':'Feeds and folders','Import und Export':'Import and export','Benutzer':'Users',
 'Konten und Rollen':'Accounts and roles','Anmeldung und Gruppen':'Login and groups','Appicon und Favicon':'App icon and favicon',
 'Zurück zum Admin':'Return to admin','Ansicht testen':'Preview account','Vorschau':'Preview',
 'Aktiv':'Active','Gesperrt':'Disabled','Anmeldung nötig':'Login required','Lokal':'Local','Rolle':'Role',
 'Benutzer anlegen':'Add user','Benutzer bearbeiten':'Edit user','Konto aktiv':'Account enabled','Konto löschen?':'Delete account?',
 'Lokales Administratorkonto geschützt':'Local administrator protected','Konto gesperrt':'Account disabled','Konto fehlt':'Account missing',
 'Keine Berechtigung':'Permission denied','Ungültige Rolle':'Invalid role','Name und E-Mail prüfen':'Check name and email',
 'Diese E-Mail ist bereits vergeben.':'This email is already in use.',
 'Admin verwaltet die Instanz. User verwaltet nur eigene Abos und Einstellungen.':'Admins manage the instance. Users manage their own subscriptions and preferences.',
 'Lokaler Prototyp · Keine echte Anmeldung oder Zugriffskontrolle.':'Local prototype · No real authentication or access control.',
 'Das Konto und seine lokalen Lesedaten werden entfernt.':'This removes the account and its local reader data.',
 'Profil und Rolle kommen vom Identitätsanbieter.':'The identity provider supplies the profile and role.',
 'Das lokale Hauptkonto bleibt als Admin aktiv.':'The primary local account stays active as an admin.',
 'OIDC aktivieren':'Enable OIDC','Beim ersten Login anlegen':'Create on first login','Gruppen-Claim':'Groups claim','Admin-Gruppe':'Admin group','User-Gruppe':'User group',
 'HTTPS-Issuer ohne Parameter erforderlich':'Enter an HTTPS issuer without query parameters',
 'Alle Felder und zwei verschiedene Gruppen erforderlich':'Complete all fields with two distinct groups',
 'OIDC ist deaktiviert':'OIDC is disabled','Issuer oder Subject ungültig':'Invalid issuer or subject',
 'Keine passende Gruppe. Zugriff verweigert.':'No matching group. Access denied.',
 'Automatische Anlage deaktiviert':'Automatic provisioning disabled','Anmeldung simulieren':'Simulate login',
 'Testdaten':'Test data','Konto angelegt':'Account created','Konto aktualisiert':'Account updated',
 'Nur Beispieldaten verwenden. Keine Tokens einfügen. Änderungen wirken auf lokale Testkonten.':'Use sample data only. Do not paste tokens. Changes affect local test accounts.',
 'Ungültiges JSON':'Invalid JSON','Konfiguration':'Configuration','Gespeicherte Konfiguration testen':'Test saved configuration',
 'Bei beiden Gruppen gilt Admin. Ohne Zuordnung wird der Zugriff verweigert.':'Admin wins if both groups match. Unmapped accounts are denied access.',
 'Simulation ohne Verbindung zum Anbieter. Die Gruppenzuordnung wird bei jeder Testanmeldung aktualisiert.':'Simulation without a provider connection. Groups are mapped on each simulated login.',
 'Instanzname':'Instance name','Appicon':'App icon','Bild wählen':'Choose image','Zurücksetzen':'Reset',
 'Name mit 1 bis 32 Zeichen erforderlich':'Use a name between 1 and 32 characters','Ungültige Bilddatei':'Invalid image file',
 'Quadratisches Bild bis 512 KB erforderlich':'Choose a square image up to 512 KB',
 'Ohne eigenes Favicon wird das Appicon verwendet.':'The app icon is used when no favicon is selected.',
 'Übernehmen':'Apply','Eigene Lesedaten · Lokale Vorschau':'Separate reader data · Local preview',
 'OIDC-Konten nach Änderungen erneut simulieren.':'Simulate OIDC logins again after configuration changes.',
 'Speichern und testen':'Save and test','Änderungen gespeichert':'Changes saved',
 'Nur im Prototyp':'Prototype only','Ein lokales Konto dient nur zur Vorschau.':'Local accounts are for preview only.'
})
Object.assign(english,{
 'Sitzungen':'Sessions','Geräte und E-Mail':'Devices and email','Zugriff':'Access','Einladungen und Protokoll':'Invitations and audit log',
 'Authentifizierung':'Authentication','Anmeldung, OIDC und Zugriff':'Sign-in, OIDC and access',
 'Passkeys, 2FA und Sitzungen':'Passkeys, 2FA and sessions','Design und Schrift':'Theme and type',
 'Instanz und Branding':'Instance branding',
 'Zugriff und Protokoll':'Access and audit log',
 'Anmeldeverfahren':'Sign-in methods','Mit Docker Compose konfigurieren':'Configure in Docker Compose',
 'Design, Schrift und Branding':'Theme, type and branding'
})
// Pages retain their IDs for shortcuts, re-authentication and existing deep links.
const adminTabs=['access43','aiAdmin','users','policy','oidc','mail','brand','backup']
const sections37=[
 ['prefs','Darstellung','Design und Schrift','palette'],
 ['brand','Branding','Appicon und Favicon','art'],
 ['reading','Lesen','Später lesen und Sortierung','book'],
 ['regional','Region','Sprache und Zeit','globe'],
 ['keys','Tastenkürzel','Navigation und Aktionen','keyboard'],
 ['notices55','Mitteilungen','Hinweise und Push','bell'],
 ['offline','Offline lesen','Server und Gerät','download'],
 ['subs','Abonnements','Feeds und Ordner','rss'],
 ['noise','Noise Control','Feed-Prioritäten','balance'],
 ['blocker73','Werbefilter','Filterlisten und Feed-Hub','ban'],
 ['newsletter','Newsletter','E-Mail importieren','mail'],
 ['files','OPML','Import und Export','transfer'],
 ['insights','Statistik','Lesezeit und Quellen','chart'],
 ['rules','Regeln','Artikel automatisieren','workflow'],
 ['semantic','Intelligente Suche','Index und Datenschutz','search'],
 ['ai','Leseassistent','Sprache und Zusammenfassungen','spark'],
 ['versions','Artikelverlauf','Änderungen und Aufbewahrung','history'],
 ['personal','Mein Konto','Profil und Rolle','person'],
 ['security','Sicherheit','Passkeys, 2FA und Sitzungen','lock'],
 ['sessions','Sitzungen','Geräte und E-Mail','monitor'],
 ['devices','Externe Reader','Geräte und App-Passwörter','mobile'],
 ['portable','Meine Daten','Import und Export','archive'],
 ['users','Benutzer','Konten und Rollen','people'],
 ['policy','Authentifizierung','Anmeldung, OIDC und Zugriff','shield'],
 ['oidc','OpenID Connect','Anmeldung und Gruppen','key'],
 ['access43','Zugriff','Einladungen und Protokoll','log'],
 ['aiAdmin','KI-Anbieter','Modelle und Limits','cpu'],
 ['mail','Mailversand','Server und Absender','send'],
 ['backup','Sicherungen','Zeitplan und Verlauf','database'],
 ['about','Über RSSparrow','Version und Lizenz','info']
]
const groups37=[
 ['Allgemein','General',['prefs','reading','regional','keys','notices55','offline']],
 ['Quellen','Sources',['subs','noise','blocker73','newsletter','files']],
 ['Werkzeuge','Tools',['insights','rules','semantic','ai','versions']],
 ['Konto','Account',['personal','security','devices','portable']],
 ['Administration','Administration',['users','policy','aiAdmin','mail','backup']],
 ['','',['about']]
]
const subpages37={
 prefs:{prefs:'Design und Schrift',brand:'Instanz und Branding'},
 security:{security:'Anmeldeverfahren',sessions:'Sitzungen'},
 policy:{policy:'Anmelderichtlinien',oidc:'OpenID Connect',access43:'Zugriff und Protokoll'}
}
const hints37={
 ai:'ai ki summary zusammenfassung übersetzen byok',aiAdmin:'ai ki openai lm studio lmstudio ollama embedding api key provider',
 prefs:'theme font dark contrast schrift design quick actions schnellaktionen subtle animations animationen sparrow surprises überraschungen',regional:'timezone zeitzone datum sprache language date zeit',
 reading:'sidebar views seitenleiste starred favoriten notifications hinweise mitteilungen archive archiv recent recently read updates zuletzt gelesen aktualisiert unread sort ungelesen features funktionen instapaper read later später lesen oauth verbinden connect',keys:'shortcuts hotkeys',noise:'priority priorität',
 security:'2fa mfa totp passkey',policy:'registration register anmeldung mfa login signup',
 access43:'audit log invitations einladen zugang',oidc:'oidc issuer callback gruppen groups single sign-on sso',
 notices55:'quiet hours digest ruhezeit push sammelübersicht zustellung zeitplan',devices:'reeder google reader',mail:'imap newsletter smtp e-mail',backup:'restore backup',
 files:'opml xml',portable:'json export import',subs:'rss atom favicon cookie paywall',brand:'icon logo',
 blocker73:'easylist easyprivacy ads filter adblock hub tracking werbung cache',rules:'actions filter',about:'license lizenz version release notes versionshinweise changelog updates neuerungen'
}
const settingsPaths37={
 palette:'M12 2a10 10 0 1 0 0 20q3 0 1.5-3t2-4h2C24 15 23 2 12 2Z M6 12h.2M9 7.5h.2M14 6.5h.2M18 10h.2',
 book:'M12 6Q7 3 2 5v15q5-2 10 1 5-3 10-1V5q-5-2-10 1v15',
 globe:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M2 12h20M12 2q-8 10 0 20 8-10 0-20',
 keyboard:'M4 5h16q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V7q0-2 2-2M6 9h.1M10 9h.1M14 9h.1M18 9h.1M6 12h.1M10 12h.1M14 12h.1M18 12h.1M8 15h8',
 download:'M4 15v4q0 2 2 2h12q2 0 2-2v-4M12 3v12m-5-5 5 5 5-5',
 rss:'M4 4a16 16 0 0 1 16 16M4 11a9 9 0 0 1 9 9M6 19a1 1 0 1 1-2 0 1 1 0 1 1 2 0',
 ban:'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M5 5l14 14',
 chart:'M4 4v16h17M9 15V9m5 6V4m5 11v-4',
 workflow:'M3 3h7v7H3zM14 14h7v7h-7zM6.5 10v5q0 2.5 2.5 2.5h5',
 history:'M3 4v5h5M3 9a9.25 9.25 0 1 1 0 6M12 7v5l3 2',
 monitor:'M4 4h16q2 0 2 2v9q0 2-2 2H4q-2 0-2-2V6q0-2 2-2M12 17v4M8 21h8',
 mobile:'M7 6V4q0-2 2-2h10q2 0 2 2v12q0 2-2 2h-4M4 9h7q1 0 1 1v11q0 1-1 1H4q-1 0-1-1V10q0-1 1-1M7 19h1',
 shield:'M12 2l9 4v6q-1 6-9 10Q3 18 3 12V6ZM8 12l3 3 5-6',
 key:'M21 8a6 6 0 1 1-12 0 6 6 0 1 1 12 0M10 12l-8 8v2h5v-3h3v-3l3-3M17 7h.1',
 log:'M9 5H5v17h14V5h-4M9 3h6v4H9zM8 12h8m-8 5h6',
 cpu:'M5 5h14v14H5zM9 9h6v6H9zM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3M19 9h3m-3 6h3',
 send:'M22 2 2 10l8 4 4 8ZM10 14 22 2',
 database:'M20 6a8 3.5 0 1 1-16 0 8 3.5 0 1 1 16 0M4 6v12a8 3.5 0 0 0 16 0V6M4 12a8 3.5 0 0 0 16 0'
}
function settingsIcon37(key){
 return settingsPaths37[key]?'<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="'+settingsPaths37[key]+'"/></svg>':icon(key)
}
function searchable37(value){
 return value.toLowerCase().normalize('NFD').replace(/\p{M}/gu,'').replace(/ß/g,'ss')
}
function settingsModel37(){
 const pages=new Map(sections37.map(row=>[row[0],row]))
 const allowed=id=>!adminTabs.includes(id)||canAdmin()
 const groups=groups37.map(([de,en,ids])=>[de,en,ids.filter(allowed)]).filter(group=>group[2].length)
 const owner=new Map(),children=new Map(),terms=new Map()
 for(const [de,en,ids] of groups){
  for(const id of ids){
   const nested=subpages37[id]
   const list=nested?Object.keys(nested).filter(allowed):[id]
   children.set(id,list)
   for(const child of list){
    owner.set(child,id)
    const [,title,sub]=pages.get(child)
    const label=nested?.[child]||''
    terms.set(child,searchable37([de,en,title,sub,english[title],english[sub],label,english[label],hints37[child]].join(' ')))
   }
  }
 }
 return {pages,groups,owner,children,terms}
}
function settingsFrame(tab,content,heading=''){
 if(adminTabs.includes(tab))requireAdmin()
 const previous=dialog.open?dialog.querySelector('.settingsNav'):null
 const offset=previous?.scrollTop||0
 const restoreFocus=previous?.contains(document.activeElement)||document.activeElement?.matches('.mobileSettings')
 const restorePart=document.activeElement?.matches('[data-subpage]')
 const {pages,groups,owner,children,terms}=settingsModel37()
 const current=owner.get(tab)
 const label=t('Einstellungen')
 const placeholder=tr816('Einstellungen suchen','Search settings')
 const options=ids=>ids.map(id=>'<option value="'+id+'" '+(id===current?'selected':'')+'>'+esc(t(pages.get(id)[1]))+'</option>').join('')
 const chooser='<select class="mobileSettings" aria-label="'+label+'">'+groups.map(([de,en,ids])=>de?
  '<optgroup label="'+tr816(de,en)+'">'+options(ids)+'</optgroup>':options(ids)).join('')+'</select>'
 const search='<section class="filter37">'+icon('search')+'<input id="filter37" type="search" autocomplete="off" placeholder="'+placeholder+'" aria-label="'+placeholder+'"></section>'
 const navigation=groups.map(([de,en,ids])=>'<section class="group37'+(de?'':' aboutGroup')+'">'+(de?'<h3>'+tr816(de,en)+'</h3>':'')+ids.map(id=>{
  const [,title,sub,shape]=pages.get(id)
  const detail=id==='prefs'&&canAdmin()?'Design, Schrift und Branding':sub
  return '<button type="button" data-tab="'+id+'" '+(id===current?'class="selected" aria-current="page"':'')+'>'+settingsIcon37(shape)+'<span>'+esc(t(title))+'<small>'+esc(t(detail))+'</small></span></button>'
 }).join('')+'</section>').join('')
 const name=esc(heading||t(pages.get(current)[1]))
 const parts=children.get(current)
 const submenu=parts.length<2?'':'<div role="group" class="settingsParts" aria-label="'+name+'">'+parts.map(id=>
  '<button type="button" data-subpage="'+id+'" '+(tab===id?'aria-current="page"':'')+'>'+esc(t(subpages37[current][id]))+'</button>').join('')+'</div>'
 modal(label,'<div class="settingsGrid">'+chooser+'<div class="settingsNav" role="navigation" aria-label="'+label+'">'+search+navigation+'<p class="empty37" role="status" hidden>'+tr816('Keine Treffer','No matches')+'</p></div><div class="settingsContent"><h2>'+name+'</h2>'+submenu+content+'<p class="feedback" aria-live="polite"></p></div></div>')
 dialog.classList.add('settings');switches()
 dialog.scrollTop=0
 const nav=dialog.querySelector('.settingsNav'),selected=nav.querySelector('.selected'),q=nav.querySelector('input')
 const buttons=[...nav.querySelectorAll('[data-tab]')]
 nav.scrollTop=offset
 if(nav.clientHeight){
  const dy=selected.getBoundingClientRect().top-nav.getBoundingClientRect().top
  const top=q.parentNode.offsetHeight+6
  if(dy<top)nav.scrollTop+=dy-top
  else if(dy+selected.offsetHeight>nav.clientHeight)nav.scrollTop+=dy+selected.offsetHeight-nav.clientHeight+6
 }
 if(restoreFocus)(nav.clientHeight?selected:$('.mobileSettings')).focus({preventScroll:true})
 if(restorePart)dialog.querySelector('[data-subpage][aria-current]')?.focus({preventScroll:true})
 q.oninput=()=>{
  const words=searchable37(q.value.trim()).split(/\s+/)
  for(const b of buttons){
   const id=b.dataset.tab,ids=children.get(id)
   const match=ids.find(child=>words.every(word=>terms.get(child).includes(word)))
   const combined=ids.map(child=>terms.get(child)).join(' ')
   b.hidden=!words.every(word=>combined.includes(word))
   // Prefer exact page titles over incidental mentions in a parent subtitle.
   const exact=ids.find(child=>{
    const title=pages.get(child)[1]
    return [title,english[title],hints37[child]].filter(Boolean).some(value=>words.every(word=>searchable37(value).includes(word)))
   })
   b.dataset.target=exact||match||id
  }
  for(const group of nav.querySelectorAll('.group37'))group.hidden=!group.querySelector('button:not([hidden])')
  nav.querySelector('.empty37').hidden=buttons.some(b=>!b.hidden)
  nav.scrollTop=0
 }
 nav.onkeydown=e=>{
  if(e.isComposing)return
  if(e.key==='Escape'&&q.value){
   e.preventDefault();e.stopPropagation();q.value='';q.oninput();q.focus();return
  }
  const visible=buttons.filter(b=>!b.hidden)
  if(e.target===q&&e.key==='Enter'){e.preventDefault();visible[0]?.click();return}
  if(e.key==='ArrowDown'||e.key==='ArrowUp'){
   e.preventDefault()
   const i=visible.indexOf(e.target)
   const next=e.key==='ArrowDown'?visible[i+1]:visible[i-1]
   if(next)next.focus()
   else if(e.key==='ArrowUp')q.focus()
  }
 }
 $('.mobileSettings').onchange=e=>navigate60(e.target.value)
 buttons.forEach(b=>b.onclick=()=>navigate60(b.dataset.target||b.dataset.tab))
 dialog.querySelectorAll('[data-subpage]').forEach(b=>b.onclick=()=>navigate60(b.dataset.subpage))
}
const note=text=>'<p class="caption">'+esc(t(text))+'</p>'
const field=(id,label,value,type='text',disabled=false)=>'<label class="settingRow">'+esc(t(label))+'<input autocomplete="off" required type="'+type+'" id="'+id+'" value="'+esc(value)+'" '+(disabled?'disabled':'')+'></label>'
const toggleField=(id,label,value,disabled=false)=>'<label class="settingRow">'+t(label)+'<input type="checkbox" id="'+id+'" '+(value?'checked':'')+(disabled?' disabled':'')+'></label>'
const actionBar=html=>'<div class="actionBar">'+html+'</div>'
function feedback(message,failed=false){
 const el=$('.feedback')
 el.textContent=message
 el.classList.toggle('failed',failed)
 el.scrollIntoView({block:'nearest'})
}
const canAdmin=()=>me?.role==='Admin'
function requireAdmin(){if(!canAdmin())throw Error(t('Keine Berechtigung'))}
function profilePage(){
 const owner=me,tr=tr816
 const detail=(label,value)=>'<div class="settingRow"><span>'+label+'</span><span>'+esc(value)+'</span></div>'
 settingsFrame('personal','<form id="myProfile" method="post">'+
  '<label class="settingRow">'+tr('Anzeigename','Display name')+'<input id="displayName" name="name" autocomplete="name" required maxlength="80"></label>'+
  detail(tr('Benutzername (UID)','Username (UID)'),owner.login)+
  detail(tr('Kontotyp','Account type'),owner.federated?'OpenID Connect (OIDC)':tr('Lokal','Local'))+
  detail(tr('Rolle','Role'),owner.role)+
  actionBar(button('Abmelden','logout')+'<button type="submit" class="selected">'+t('Speichern')+'</button>')+'</form>')
 const form=$('#myProfile'),input=$('#displayName'),save=form.querySelector('[type=submit]')
 input.value=owner.name||''
 input.oninput=()=>{save.disabled=!input.value.trim()||input.value.trim()===owner.name}
 input.oninput()
 form.onsubmit=async e=>{
  e.preventDefault()
  if(save.disabled)return
  save.disabled=input.disabled=true
  try{
   const result=await request('me/profile','PATCH',{name:input.value.trim()})
   owner.name=input.value=result.name
   if(form.isConnected&&dialog.open)feedback(t('Änderungen gespeichert'))
  }catch(err){if(form.isConnected&&dialog.open)feedback(err.message,true)}
  finally{input.disabled=false;input.oninput()}
 }
 $('[data-action=logout]').onclick=logout816
}
// A late response must never replace a different page or reopen a closed dialog.
async function settingsLoad37(tab,path){
 settingsFrame(tab,'<p class="loading37" role="status">'+tr816('Laden …','Loading …')+'</p>')
 const marker=dialog.querySelector('.loading37'),owner=me
 const active=()=>dialog.open&&marker.isConnected&&owner===me
 try{
  const result=await request(path)
  if(active())return {result}
 }catch(error){
  if(active()){
   marker.textContent=error.message
   const retry=document.createElement('button')
   retry.type='button';retry.textContent=tr816('Erneut versuchen','Retry')
   retry.onclick=()=>navigate60(tab)
   marker.after(retry)
  }
 }
}
async function usersPage(){
 const load=await settingsLoad37('users','admin/users')
 if(!load)return
 const users=load.result
 settingsFrame('users',button('Benutzer anlegen','create','selected')+users.map((u,i)=>'<button class="accountRow" data-user="'+i+'">'+icon('person')+'<span class="accountName">'+esc(u.name||u.login)+'<small>'+(u.name?esc(u.login)+' · ':'')+(u.federated?'OIDC':t('Lokal'))+' · '+u.role+' · '+t(u.enabled?'Aktiv':'Gesperrt')+(u.last_login?' · '+new Date(u.last_login).toLocaleString(state.lang):'')+'</small></span>'+icon('left')+'</button>').join(''))
 $('[data-action=create]').onclick=()=>accountPage()
 dialog.querySelectorAll('[data-user]').forEach(b=>b.onclick=()=>accountPage(users[b.dataset.user]))
}
function accountPage(u){
 const self=u?.id===me.id
 settingsFrame('users','<form id="account">'+field('username','Login',u?.login||'','text',!!u)+(u?'':field('accountEmail312','Email','','email')+note(tr816('Diese Adresse erhält Links zum Zurücksetzen des Passworts.','Password reset links go to this address.'))+'<label class="settingRow">'+tr816('Ich habe die E-Mail-Adresse geprüft.','I have verified this email address.')+'<input id="confirmed312" type="checkbox" required></label>'+field('password','Passwort','','password')+note('15–256 characters'))+toggleField('admin','Admin',u?.role==='Admin',self||u?.federated)+(u?toggleField('enabled','Aktiv',u.enabled,self):'')+(self?note('Eigene Sitzung geschützt'):'<button class="selected">'+t('Speichern')+'</button>')+'</form>'+button('Zurück','back'))
 $('[data-action=back]').onclick=usersPage
 $('#account').onsubmit=async e=>{
  e.preventDefault()
  if(self)return
  const role=$('#admin').checked?'Admin':'User'
  if(u)await request('admin/users/'+u.id,'PATCH',{role,enabled:$('#enabled').checked})
  else await request('admin/users','POST',{role,email:$('#accountEmail312').value,confirmed:$('#confirmed312').checked,login:$('#username').value,password:$('#password').value})
  if(e.target.isConnected&&dialog.open)await usersPage()
 }
}
async function providerPage(){
 const load=await settingsLoad37('oidc','admin/oidc')
 if(!load)return
 const config=load.result,l=tr816
 const second=config?await settingsLoad37('oidc','admin/provider-brand'):null
 if(config&&!second)return
 const brand=second?.result
 const controls=brand?'<label class="settingRow">'+l('Anmeldeanbieter','Sign-in provider')+'<select id="brand310">'+['',...brand.choices].map(x=>'<option value="'+esc(x)+'" '+(x===brand.label?'selected':'')+'>'+esc(x||l('Automatisch','Automatic')+' · '+brand.detected)+'</option>').join('')+'</select></label>'+
 note(l('Ändert nur Name und Symbol auf der Anmeldeseite. Wähle bei eigener Domain den Anbieter, falls die Erkennung fehlschlägt.','Changes the sign-in name and icon only. For a custom domain, select your provider if automatic detection misses it.'))+
 '<div class="brandPreview"><span id="sample310"></span><button class="selected" id="save310">'+t('Speichern')+'</button></div><p role="status" id="brandStatus"></p>':''
 settingsFrame('oidc',controls+note('Mit Docker Compose konfigurieren')+Object.entries(config||{Callback:location.origin+'/api/v1/oidc/callback'}).map(([k,v])=>'<p><b>'+esc(k)+'</b><br>'+esc(v)+'</p>').join(''))
 if(!brand)return
 const picker=$('#brand310'),save=$('#save310'),status=$('#brandStatus')
 picker.onchange=()=>{
  const name=picker.value||brand.detected
  authAction308($('#sample310'),'Sign in with '+name,name)
  status.textContent='';save.disabled=picker.value===brand.label
 }
 picker.onchange()
 save.onclick=async()=>{
  save.disabled=picker.disabled=true
  try{
   await request('admin/provider-brand','PATCH',{label:picker.value})
   brand.label=picker.value;status.textContent=l('Gespeichert','Saved')
  }catch(e){status.textContent=e.message;save.disabled=false}
  finally{picker.disabled=false}
 }
}
async function pngField(id){
 const file=$('#'+id).files[0]
 if(!file)return $('#reset'+id)?.checked?'':undefined
 if(file.size>524288||file.type!=='image/png')throw Error(t('Quadratisches Bild bis 512 KB erforderlich'))
 const bytes=new Uint8Array(await file.arrayBuffer())
 let binary=''
 for(const byte of bytes)binary+=String.fromCharCode(byte)
 return btoa(binary)
}
Object.assign(english,{
 'Eigenes PNG':'Custom PNG','Eigenes Appicon löschen':'Delete custom app icon',
 'Für alle Benutzer dieser Instanz. Ein eigenes Favicon hat Vorrang.':'Applies to everyone on this instance. A custom favicon takes priority.',
 'PNG auswählen oder ein anderes Motiv wählen.':'Choose a PNG or select another icon.'
})
// Stored IDs and image paths must survive display name changes.
const sparrowPresets=[['singing','Classic Sparrow'],['pane','Pane Sparrow'],['rss','Feed Sparrow'],['classic','Retro Sparrow']]
const defaultSparrow='singing-color'
function brandPage(){
 const current=me.instance
 const choices=sparrowPresets.flatMap(([k,n])=>[[k,n],[k+'-color',n]])
 const cards=choices.map(([id,label])=>'<label class="sparrowChoice"><input type="radio" name="preset" value="'+id+'" '+(id===current.preset?'checked':'')+'><img alt="" width="44" height="44" src="/'+id+'.svg"><span>'+label+'<small>'+ (id.endsWith('-color')?tr816('Farbe','Color'):tr816('Monochrom','Monochrome'))+'</small></span></label>').join('')
 const custom='<div class="customChoice"><label><input type="radio" name="preset" value="custom" '+(current.preset==='custom'?'checked':'')+'>'+t('Eigenes PNG')+'</label><input type="file" id="appFile" aria-label="'+t('Eigenes PNG')+'" accept="image/png"></div>'
 const fav='<label><img width="32" height="32" alt="" src="'+esc($('#tabIcon').href)+'">Favicon<input type="file" id="favFile" accept="image/png"></label>'
 settingsFrame('brand','<form id="branding">'+field('title','Instanzname',current.title)+field('interval','Abrufintervall (Sekunden)',current.interval,'number')+
  '<fieldset class="sparrowSet"><legend>'+t('Appicon')+'</legend><div class="sparrowCards">'+cards+'</div>'+custom+'</fieldset>'+
  (current.hasApp?toggleField('resetappFile','Eigenes Appicon löschen',false):'')+note('PNG · 16–1024 px · ≤ 512 KB')+fav+
  (current.hasFav?toggleField('resetfavFile','Zurücksetzen',false):'')+note('Für alle Benutzer dieser Instanz. Ein eigenes Favicon hat Vorrang.')+
  '<button class="selected">'+t('Speichern')+'</button></form>')
 const form=$('#branding'),upload=$('#appFile'),reset=$('#resetappFile')
 upload.onchange=()=>{if(upload.files.length){form.elements.preset.value='custom';if(reset)reset.checked=false}}
 form.onchange=()=>{
  if(form.elements.preset.value!=='custom')upload.value=''
  if(reset?.checked){upload.value='';if(form.elements.preset.value==='custom')form.elements.preset.value=defaultSparrow}
 }
 form.onsubmit=async e=>{
  e.preventDefault()
  const preset=form.elements.preset.value
  const data={title:$('#title').value,interval:Number($('#interval').value),fav:await pngField('favFile')}
  if(upload.files.length)data.app=await pngField('appFile')
  else if(reset?.checked){data.app='';data.preset=preset}
  else if(preset==='custom'&&!current.hasApp)return feedback(t('PNG auswählen oder ein anderes Motiv wählen.'),true)
  else data.preset=preset
  await request('admin/branding','PATCH',data)
  me.instance=(await request('me')).instance
  applyBrand();brandPage();feedback(t('Änderungen gespeichert'))
 }
}


Object.assign(english,{
 'Über RSSparrow':'About','Version und Lizenz':'Version and license','Autor':'Author','Lizenz':'License'
})
// Add stable releases newest first. Fill in the previous GitHub publication date (UTC) at the next update.
function releaseNotes(){
 const l=tr816
 return [
  {version:'0.3.2.6',title:l('Titelbilder','Article covers'),
   fixed:[l('Titelbilder erscheinen nur einmal, wenn der Volltext bereits eine andere WordPress-Bildgröße enthält. Lade gespeicherte Volltexte bei Bedarf neu.','Avoid duplicate covers when full text already includes another WordPress image size. Reload saved full text to refresh it.')]},
  {version:'0.3.2.5',date:'2027-01-02',title:l('Offline-Bilder','Offline images'),
   fixed:[l('Fehlende Bilder lösen beim Offline-Abgleich seltener eine Zugriffssperre aus. Artikeltexte werden weiter gespeichert.','Missing images are less likely to trigger an access block during offline sync. Article text continues to download.')]},
  {version:'0.3.2.4',date:'2027-01-02',title:l('Ungelesene Artikel und Ordner','Unread articles and folders'),
   new:[
    l('Ziehe Ordner in die gewünschte Reihenfolge. Im Kontextmenü kannst du sie wieder alphabetisch sortieren.','Drag folders into the order you want. Use the context menu to sort them alphabetically again.'),
    l('Unter „Über RSSparrow“ findest du jetzt die Versionshinweise.','You can now read release notes in About.')
   ],
   improved:[
    l('Gelesene Artikel bleiben sichtbar, bis du den Feed verlässt. Beim nächsten Besuch siehst du nur ungelesene Artikel. Wähle im Feed-Menü „Alle Artikel anzeigen“, um die übrigen für diesen Besuch einzublenden.','Articles stay in place as you read them. When you return to the feed, only unread articles appear. Choose “Show all articles” in the feed menu to bring the others back for this visit.')
   ]},
  {version:'0.3.2.3',date:'2027-01-02',title:l('Persönliche Seitenleiste','Personal sidebar'),
   new:[
    l('Sortiere Feeds innerhalb eines Ordners per Drag & Drop oder über das Kontextmenü.','Reorder feeds within a folder by dragging them or using the context menu.'),
    l('Unter „Lesen“ kannst du Favoriten, Später lesen, Archiv und Hinweise einzeln ausblenden.','In Reading, you can hide Starred, Read later, Archive and Notifications individually.')
   ],
   improved:[
    l('Unter „… → Volltextdetails“ siehst du, wie viele Elemente gefiltert wurden und wann der Artikel vorgeladen wurde.','Open “⋯ → Full-text details” to see how many elements were filtered and when the article was preloaded.'),
    l('Neue Konten starten auf Englisch. Deine bisherige Sprachwahl bleibt erhalten.','New accounts start in English. Existing language choices stay the same.')
   ]},
  {version:'0.3.2.2',date:'2027-01-01',title:l('Feed-Suche und Volltext','Feed discovery and full text'),
   new:[
    l('Wenn die Vorschau aktiviert ist, kannst du dort Cookies auswählen und den Volltext vor dem Speichern testen.','When the preview is enabled, you can choose cookie preferences there and test full text before saving.'),
    l('Füge einen GitHub-Link zu einem öffentlichen Projekt ein, um dessen Releases zu abonnieren.','Paste a public GitHub repository link to follow its releases.')
   ],
   improved:[
    l('Neue Cookie-Einstellungen gelten standardmäßig unbegrenzt. Ablaufdaten der Website bleiben gültig.','New cookie preferences default to Unlimited. Expiry dates set by the website still apply.'),
    l('RSSparrow findet Feeds auch in verschachtelten Verzeichnissen und auf eigenen Feed-Servern.','RSSparrow also finds feeds in nested directories and on dedicated feed hosts.')
   ]},
  {version:'0.3.2.1',date:'2027-01-01',title:l('Websites abonnieren','Following websites'),
   new:[l('Zum Abonnieren genügt eine Domain wie golem.de. RSSparrow sucht nach dem passenden Feed.','Enter a domain such as golem.de to subscribe. RSSparrow looks for the feed for you.')],
   improved:[l('Fehlt einem Artikel ein Feed-Link, prüft RSSparrow auch die Startseite.','If an article has no feed link, RSSparrow checks the homepage too.')]},
  {version:'0.3.2',date:'2027-01-01',title:l('Feed-Kompatibilität','Feed compatibility'),
   fixed:[
    l('Die Feeds von Golem.de und MIT Technology Review lassen sich wieder hinzufügen.','You can add the Golem.de and MIT Technology Review feeds again.'),
    l('RSSparrow liest auch Feeds mit älteren Zeichensätzen wie ISO-8859-1.','RSSparrow can now read feeds with older text encodings such as ISO-8859-1.')
   ]},
  {version:'0.3.1',date:'2027-01-01',title:l('Installation','Installation'),
   fixed:[l('Beim Einrichten bleiben vorhandene Verschlüsselungsschlüssel erhalten.','Setup preserves existing encryption keys.')]},
  {version:'0.3.0',date:'2026-12-31',title:l('Erste stabile Version','First stable release'),
   new:[
    l('Abonniere RSS- und Atom-Feeds oder importiere deine Abos per OPML.','Follow RSS and Atom feeds or import subscriptions from OPML.'),
    l('Lies Artikel offline, speichere sie für später und filtere neue Beiträge mit Regeln.','Read articles offline, save them for later and filter new stories with rules.')
   ]}
 ]
}
function releaseNotesHTML(version){
 const l=tr816,labels={new:l('Neu','New'),improved:l('Verbessert','Improved'),fixed:l('Behoben','Fixed')}
 const dates=new Intl.DateTimeFormat(state.lang,{dateStyle:'medium',timeZone:'UTC'})
 return '<details class="releaseNotes"><summary>'+l('Versionshinweise','Release notes')+'</summary>'+
  releaseNotes().map(note=>{
   const current=note.version===version
   const stamp=note.date?'<time datetime="'+note.date+'">'+dates.format(Date.parse(note.date))+'</time>':''
   const groups=Object.entries(labels).map(([key,label])=>note[key]?.length?
    '<h3>'+label+'</h3><ul>'+note[key].map(item=>'<li>'+esc(item)+'</li>').join('')+'</ul>':'').join('')
   return '<details'+(current?' open':'')+'><summary>v'+esc(note.version)+' · '+esc(note.title)+' '+
    (current?'<small>'+l('Installiert','Installed')+'</small>':stamp)+'</summary>'+groups+'</details>'
  }).join('')+'</details>'
}
function aboutPage(){
 const l=tr816,version='__RELEASE_VERSION__',channel='__RELEASE_CHANNEL__'
 const link=(url,label)=>'<a target="_blank" rel="noopener noreferrer" href="'+url+'">'+esc(label)+' ↗</a>'
 const website='https://rssparrow.app/',repo='https://github.com/eichhorn/RSSparrow'
 const credits=[
  ['Go','BSD-3-Clause','/notices.txt'],
  ['Mozilla CA','MPL-2.0','/notices.txt'],
  ['Lucide 0.468.0','ISC / MIT','/lucide.txt'],
  ['PostgreSQL 18','PostgreSQL','https://www.postgresql.org/about/licence/'],
  ['Playwright Core 1.66.1','Apache-2.0','https://github.com/microsoft/playwright/blob/main/LICENSE'],
  ['Chromium','BSD & third parties','https://chromium.googlesource.com/chromium/src/+/main/LICENSE'],
  ['Node.js 24','MIT & third parties','https://github.com/nodejs/node/blob/v24.x/LICENSE'],
  ['Noto','OFL','https://github.com/notofonts/latin-greek-cyrillic/blob/main/OFL.txt'],
  ['codeberg.org/readeck/go-readability/v2 v2.1.3','MIT','/notices.txt'],
  ['filippo.io/age v1.2.1','BSD-3-Clause','/notices.txt'],
  ['github.com/andybalholm/cascadia v1.3.3','BSD-2-Clause','/notices.txt'],
  ['github.com/boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc','MIT','/notices.txt'],
  ['github.com/coreos/go-oidc/v3 v3.22.0','Apache-2.0','/notices.txt'],
  ['github.com/emersion/go-imap/v2 v2.0.0-beta.10','MIT','/notices.txt'],
  ['github.com/emersion/go-message v0.18.2','MIT','/notices.txt'],
  ['github.com/emersion/go-sasl v0.0.0-20241020182733-b788ff22d5a6','MIT','/notices.txt'],
  ['github.com/fxamacker/cbor/v2 v2.9.4','MIT','/notices.txt'],
  ['github.com/go-jose/go-jose/v4 v4.1.8','Apache-2.0','/notices.txt'],
  ['github.com/go-shiori/dom v0.0.0-20230515143342-73569d674e1c','MIT','/notices.txt'],
  ['github.com/go-viper/mapstructure/v2 v2.5.0','MIT','/notices.txt'],
  ['github.com/go-webauthn/webauthn v0.18.2','BSD-3-Clause','/notices.txt'],
  ['github.com/go-webauthn/x v0.3.1','BSD-3-Clause','/notices.txt'],
  ['github.com/gogs/chardet v0.0.0-20211120154057-b7413eaefb8f','MIT','/notices.txt'],
  ['github.com/golang-jwt/jwt/v5 v5.3.1','MIT','/notices.txt'],
  ['github.com/google/go-tpm v0.9.8','Apache-2.0','/notices.txt'],
  ['github.com/google/uuid v1.6.0','BSD-3-Clause','/notices.txt'],
  ['github.com/itlightning/dateparse v0.2.1','MIT','/notices.txt'],
  ['github.com/lib/pq v1.12.3','MIT','/notices.txt'],
  ['github.com/philhofer/fwd v1.2.0','MIT','/notices.txt'],
  ['github.com/pquerna/otp v1.5.0','Apache-2.0','/notices.txt'],
  ['github.com/tinylib/msgp v1.6.4','MIT','/notices.txt'],
  ['github.com/x448/float16 v0.8.4','MIT','/notices.txt'],
  ['golang.org/x/crypto v0.62.0','BSD-3-Clause','/notices.txt'],
  ['golang.org/x/image v0.49.0','BSD-3-Clause','/notices.txt'],
  ['golang.org/x/net v0.65.0','BSD-3-Clause','/notices.txt'],
  ['golang.org/x/oauth2 v0.38.0','BSD-3-Clause','/notices.txt'],
  ['golang.org/x/sys v0.51.0','BSD-3-Clause','/notices.txt'],
  ['golang.org/x/text v0.45.0','BSD-3-Clause','/notices.txt']
 ]
 settingsFrame('about','<div class="projectInfo">'+
  '<div class="projectTitle"><strong>RSSparrow</strong><span>v'+version+'</span><small class="releaseBadge">'+channel+'</small></div>'+
  '<p lang="en">Built with human imagination, artificial intelligence, and a suspicious amount of simulated emotional resilience. ❤️</p>'+
  (channel==='demo'?'<p role="note">'+l('Gemeinsame Demo mit täglichem Reset. Bitte keine persönlichen Daten eingeben.','Shared demo. Data and settings reset daily. Do not enter personal information.')+'</p>':'')+
  releaseNotesHTML(version)+
  '<dl><dt>'+t('Autor')+'</dt><dd>Martin Eichhorn · <a href="mailto:info@rssparrow.app">info@rssparrow.app</a></dd>'+
  '<dt>'+t('Lizenz')+'</dt><dd>'+link('/agpl.txt','AGPL-3.0-only')+'</dd></dl>'+
  '<div class="projectLinks">'+link(website,'rssparrow.app')+link('https://buymeacoffee.com/meichhorn','Buy Me a Coffee')+'</div>'+
  '<h3>'+l('Ressourcen','Resources')+'</h3><div class="resourceLinks">'+link('https://docs.rssparrow.app/',l('Dokumentation','Documentation'))+link(repo,'GitHub')+
  (['stable','beta'].includes(channel)?link(repo+'/archive/refs/tags/v'+version+'.tar.gz',l('Quellcode','Source code')):'')+'</div>'+
  '<details class="credits"><summary>'+l('Komponenten und Lizenzen','Components and licenses')+'</summary>'+
  '<table><thead><tr><th scope="col">'+l('Komponente','Component')+'</th><th scope="col">'+t('Lizenz')+'</th></tr></thead><tbody>'+
  credits.map(([name,license,url])=>'<tr><th scope="row">'+esc(name)+'</th><td>'+link(url,license)+'</td></tr>').join('')+
  '</tbody></table><p>'+l('Enthält auch optionale Browserkomponenten.','Includes optional browser components.')+'</p></details>'+
  '<div class="resourceLinks projectLegalLinks">'+link(website+'impressum.html',l('Impressum','Legal notice'))+link(website+'privacy.html',l('Datenschutz','Privacy'))+'</div></div>')
}


Object.assign(english,{'Externe Reader':'External readers','Geräte und App-Passwörter':'Devices and app passwords'})
async function devicePage(editID=0){
 const l=tr816
 settingsFrame('devices','<div class="settingsStack" id="devices24" aria-live="polite">…</div>')
 const root=$('#devices24'),data=await request('devices')
 if(!root.isConnected)return
 const edit=data.devices.find(d=>d.id===editID)
 const clients={other:l('Anderer Reader','Other reader'),reeder:'Reeder Classic',netnewswire:'NetNewsWire',readkit:'ReadKit'}
 const access={read:l('Nur lesen','Read only'),flags:l('Lesestatus und Favoriten','Read status and stars'),manage:l('Zusätzlich Abos verwalten','Also manage subscriptions')}
 const durations={0:l('Unbefristet','No expiry'),30:l('30 Tage','30 days'),90:l('90 Tage','90 days'),365:l('Ein Jahr','One year')}
 const selectRow=(id,label,choices,value)=>'<label class="settingRow">'+label+'<select id="'+id+'">'+Object.entries(choices).map(([k,v])=>'<option value="'+k+'" '+(k===value?'selected':'')+'>'+v+'</option>').join('')+'</select></label>'
 const when=value=>new Date(value).toLocaleString(state.lang)
 const errors={read_only:l('Nur Lesezugriff','Read-only access'),manage_required:l('Aboverwaltung gesperrt','Subscription changes disabled'),unsupported:l('Unbekannte Client-Anfrage','Unsupported client request'),stale_revision:l('Stand veraltet. Erneut synchronisieren.','Out of date. Sync again.'),invalid_input:l('Ungültige Anfrage','Invalid request')}
 function row(d){
  const failed=d.failed&&(!d.sync||Date.parse(d.failed)>Date.parse(d.sync))
  const status=d.expired?l('Abgelaufen','Expired'):failed?l('Fehler','Error'):d.sync?l('Synchronisiert','Synced'):d.used?l('Angemeldet','Signed in'):l('Noch nicht verbunden','Not connected yet')
  const last=d.sync?l('Letzter Abruf · ','Last fetch · ')+when(d.sync):''
  const until=d.expires?l('Ablauf · ','Expires · ')+when(d.expires):durations[0]
  const error=d.error?l('Letzter Fehler · ','Last error · ')+(errors[d.error]||d.error)+' · '+when(d.failed):''
  const lines=[clients[d.client]+' · '+access[d.access],last,until,error].filter(Boolean).map(v=>'<small>'+esc(v)+'</small>').join('')
  return '<section class="device72"><span class="badge72" aria-hidden="true">'+({reeder:'R',netnewswire:'N',readkit:'RK',other:icon('transfer')}[d.client])+'</span><div><b>'+esc(d.name)+'</b><small class="blue">'+status+'</small>'+lines+'</div>'+
   actionBar((d.expired?'':'<button data-config="'+d.id+'">'+l('Bearbeiten','Edit')+'</button>')+'<button class="danger" data-revoke="'+d.id+'">'+l('Widerrufen','Revoke')+'</button>')+'</section>'
 }
 root.innerHTML='<h3>'+l('1 · Reader auswählen','1 · Choose a reader')+'</h3>'+
 selectRow('client72','App',clients,edit?.client||'other')+'<p class="hint72" id="guide72"></p>'+
 '<label class="settingRow">Server<input readonly id="syncURL" value="'+esc(data.url)+'"></label>'+
 '<label class="settingRow">'+l('Benutzername','Username')+'<input readonly value="'+esc(data.username)+'"></label>'+
 '<h3>2 · '+(edit?l('Gerät bearbeiten','Edit device'):l('Gerät verbinden','Connect a device'))+'</h3>'+
 '<form id="pair24"><label class="settingRow">'+l('Gerätename','Device name')+'<input required maxlength="60" autocomplete="off" id="device24" placeholder="iPhone" value="'+esc(edit?.name||'')+'"></label>'+
 selectRow('scope72',l('Berechtigung','Access'),access,edit?.access||'flags')+
 '<p class="hint72" id="rules72"></p>'+
 (edit?'':selectRow('expiry72',l('Gültigkeit','Valid for'),durations,'365'))+
 toggleField('rich72',l('Gespeicherte Volltexte und Bilder','Cached full text and images'),!!edit?.rich)+
 (data.cache?'':note(l('Server-Cache unter „Offline lesen“ aktivieren, um Volltexte vorzuladen.','Enable the server cache under Offline reading to pre-load full articles.')))+
 note(l('Nur öffentliche Auszüge aus dem Volltext-Cache. Bilder kann die App direkt vom Verlag laden.','Only public extracts from the full-text cache. The app may load images directly from the publisher.'))+
 actionBar('<button class="selected">'+(edit?l('Speichern','Save'):l('App-Passwort erstellen','Create app password'))+'</button>'+(edit?'<button type="button" id="cancel72">'+l('Abbrechen','Cancel')+'</button>':''))+'</form>'+
 '<h3>'+l('Meine Geräte','My devices')+'</h3>'+
 (data.devices.map(row).join('')||note(l('Keine Geräte eingerichtet.','No devices configured.')))+
 actionBar('<button id="refresh72">'+l('Status aktualisieren','Refresh status')+'</button>')
 switches()
 const client=$('#client72'),scope=$('#scope72')
 client.onchange=()=>{
  const service=client.value==='other'?'Google Reader':'FreshRSS'
  $('#guide72').textContent=clients[client.value]+' · '+l('Konto hinzufügen → ','Add account → ')+service+'. '+l('Server und Benutzernamen übernehmen. Falls die App /api/greader.php selbst ergänzt, nur die Basisadresse verwenden.','Copy the server and username. If the app appends /api/greader.php, enter only the base address.')
 }
 scope.onchange=()=>$('#rules72').textContent=scope.value==='manage'?l('Diese App kann Feeds und zugehörige Artikel löschen sowie Ordner ändern.','This app can delete feeds and their articles and change folders.'):l('Die App erhält Feed-URLs und Artikel. Verwende pro Gerät ein eigenes Passwort.','The app receives feed URLs and articles. Use a separate password per device.')
 client.onchange();scope.onchange()
 $('#refresh72').onclick=()=>devicePage()
 if(edit)$('#cancel72').onclick=()=>devicePage()
 root.querySelectorAll('input[readonly]').forEach(input=>input.onclick=()=>input.select())
 root.querySelectorAll('[data-config]').forEach(b=>b.onclick=()=>devicePage(+b.dataset.config))
 root.querySelectorAll('[data-revoke]').forEach(b=>b.onclick=async()=>{
  if(!confirm(l('Zugriff für dieses Gerät sofort widerrufen?','Revoke access for this device immediately?')))return
  await request('devices/'+b.dataset.revoke,'DELETE')
  if(root.isConnected)await devicePage()
 })
 const form=$('#pair24')
 form.onsubmit=async e=>{
  e.preventDefault()
  const name=$('#device24').value.trim()
  if(!name)return
  const submit=form.querySelector('button')
  submit.disabled=true
  try{
   const payload={name,client:client.value,access:scope.value,rich:$('#rich72').checked,days:edit?0:+$('#expiry72').value}
   const created=await request(edit?'devices/'+edit.id:'devices',edit?'PATCH':'POST',payload)
   if(!root.isConnected)return
   if(edit)return devicePage()
   client.disabled=true
   form.innerHTML='<h3>'+l('3 · App-Passwort übernehmen','3 · Copy the app password')+'</h3>'+
    note(l('Nur einmal sichtbar. In der App statt des Kontopassworts einfügen, synchronisieren und anschließend den Gerätestatus prüfen.','Shown once. Paste into the app instead of your account password, sync, then refresh device status.'))+
    '<label class="settingRow">'+esc(name)+'<input readonly autocomplete="off" id="pass24"></label>'+
    actionBar('<button type="button" id="copy24">'+l('Kopieren','Copy')+'</button><button type="button" class="selected" id="finish24">'+l('Fertig','Done')+'</button>')
   const password=$('#pass24')
   password.value=created.password
   dialog.addEventListener('close',()=>{password.value=''},{once:true})
   password.onclick=()=>password.select()
   $('#copy24').onclick=async e=>{
    password.select()
    try{await navigator.clipboard.writeText(password.value);e.target.textContent=l('Kopiert','Copied')}
    catch{feedback(l('Bitte manuell kopieren.','Please copy manually.'))}
   }
   $('#finish24').onclick=()=>devicePage()
   password.scrollIntoView({block:'nearest'})
  }finally{submit.disabled=false}
 }
}

Object.assign(english,{'Werbefilter':'Ad blocker','Filterlisten und Feed-Hub':'Filter lists and feed hub'})
const names73=['EasyList','EasyList Germany','EasyPrivacy']
const levels74=['off','light','standard','strict']
function fields73(value,feed=false){
 const l=tr816,inherit=value==='inherit',policy=inherit?book.adPolicy:value
 const [level,mask='3']=policy.split(':')
 const labels=[l('Aus','Off'),l('Sanft','Light'),'Standard',l('Streng','Strict')]
 return '<div id="ad74">'+(feed?toggleField('inherit74',l('Globale Einstellung verwenden','Use global setting'),inherit):'')+
 '<label class="heading74" for="level73">'+l('Filterstufe','Filter level')+'</label>'+
 '<div class="scale74"><input id="level73" type="range" min="0" max="3" step="1" value="'+levels74.indexOf(level)+'" aria-describedby="explain73 warning74">'+
 '<div class="ticks74">'+labels.map((text,i)=>'<button type="button" tabindex="-1" data-level="'+i+'">'+text+'</button>').join('')+'</div></div>'+
 '<div class="hint73" aria-live="polite"><div id="source74"></div><div id="explain73"></div><div id="warning74" hidden>⚠ '+l('Auch redaktionelle Inhalte können versehentlich ausgeblendet werden.','Editorial content may also be hidden by mistake.')+'</div></div>'+
 '<div id="lists73"><h3>'+l('Filterlisten','Filter lists')+'</h3>'+names73.map((title,i)=>toggleField('list73_'+i,title,(Number(mask)&(1<<i))!==0)+'<div class="hint73" id="status73_'+i+'"></div>').join('')+'</div></div>'
}
function bind73(){
 switches()
 const slider=$('#level73'),inherit=$('#inherit74'),l=tr816
 const buttons=Array.from($('#ad74').querySelectorAll('[data-level]'))
 const lists=names73.map((_,i)=>$('#list73_'+i))
 function drawLevel(){
  const index=slider.valueAsNumber,level=levels74[index],locked=!!inherit?.checked
  slider.disabled=locked
  slider.style.setProperty('--fill74',index*100/3+'%')
  slider.setAttribute('aria-valuetext',buttons[index].textContent)
  buttons.forEach((b,i)=>{b.disabled=locked;b.classList.toggle('active74',i===index);b.setAttribute('aria-pressed',String(i===index))})
  lists.forEach(el=>el.disabled=locked)
  $('#lists73').hidden=level==='off'
  $('#source74').textContent=locked?l('Für diesen Feed gilt die globale Einstellung','This feed uses the global setting')+' · '+buttons[index].textContent:''
  $('#warning74').hidden=level!=='strict'
  $('#explain73').textContent=({
   off:l('Keine zusätzliche Filterung.','No additional filtering.'),
   light:l('Entfernt markierte Werbeblöcke und bekannte Werbe- und Trackingbilder.','Removes marked ads and known advertising and tracking images.'),
   standard:l('Entfernt zusätzlich Elemente mit passenden CSS-Klassen oder IDs aus den Filterlisten.','Also removes elements matching classes or IDs in your filter lists.'),
   strict:l('Entfernt zusätzlich Hinweise wie „Anzeige“ und typische Werbeaufrufe.','Also removes standalone ad labels and common promotional prompts.')
  })[level]
 }
 slider.oninput=drawLevel
 buttons.forEach((b,i)=>b.onclick=()=>{slider.value=i;drawLevel()})
 if(inherit){
  let draft
  inherit.onchange=()=>{
   if(inherit.checked)draft=[slider.value,lists.map(el=>el.checked)]
   const [level,mask='3']=book.adPolicy.split(':')
   if(inherit.checked||draft){
    slider.value=inherit.checked?levels74.indexOf(level):draft[0]
    lists.forEach((el,i)=>el.checked=inherit.checked?!!(Number(mask)&(1<<i)):draft[1][i])
   }
   drawLevel()
  }
 }
 drawLevel()
}
function value73(){
 if($('#inherit74')?.checked)return 'inherit'
 const level=levels74[$('#level73').valueAsNumber]
 const mask=names73.reduce((sum,_,i)=>sum+($('#list73_'+i).checked?1<<i:0),0)
 return level==='off'?level:level+':'+mask
}
async function blocker73(){
 const l=tr816
 settingsFrame('blocker73','<div id="hub73" class="settingsStack">…</div>')
 const root=$('#hub73')
 let d
 try{d=await request('filtering')}catch(e){root.textContent=e.message;return}
 if(!root.isConnected)return
 const date=v=>v?new Date(v).toLocaleString(state.lang):'—'
 root.innerHTML=fields73(d.policy)+note(l('Wirkt auf Feedtexte und Volltexte, auch in externen Readern. Die Listen werden täglich auf dem Server aktualisiert. Pro Feed unter „Feed bearbeiten“ anpassbar.','Applies to feed text and full articles, including external readers. The server updates active lists daily. Override under Edit feed.'))+
 actionBar('<button id="save73" class="selected">'+t('Speichern')+'</button><button id="refresh73">'+l('Status aktualisieren','Refresh status')+'</button>')+
 '<h3>Feed Hub</h3>'+'<p class="caption">'+l('Aktive Feeds','Active feeds')+' · '+d.feeds+'<br>'+l('Letzter Abruf','Last successful fetch')+' · '+date(d.checked)+'<br>'+l('Volltexte im Cache','Cached articles')+' · '+d.cached+'<br>'+l('Noch zu filtern','Pending cleanup')+' · '+d.pending+'</p>'+
 note(l('Feeds werden auch bei geschlossener App aktualisiert. Für externe Volltexte zuerst den Server-Cache und dann die Volltexte am Gerät aktivieren. Bereits heruntergeladene Artikel bleiben je nach App unverändert.','Feeds refresh even when the app is closed. For full text enable server pre-caching and cached text on the device. Previously downloaded items may remain unchanged in other apps.'))+
 actionBar('<button id="server73">'+l('Server-Cache','Server cache')+'</button><button id="readers73">'+t('Externe Reader')+'</button>')
 bind73()
 for(const list of d.lists)$('#status73_'+list.id).textContent=(list.failed?l('Aktualisierung fehlgeschlagen · ','Update failed · '):'')+(list.saved?list.rules+l(' Regeln · ',' rules · ')+date(list.saved):l('Wird bei Nutzung geladen','Loads when in use'))
 $('#server73').onclick=()=>offlinePage()
 $('#readers73').onclick=()=>devicePage()
 $('#refresh73').onclick=blocker73
 $('#save73').onclick=async e=>{
  const button=e.currentTarget
  button.disabled=true
  try{
   await request('filtering','PATCH',{policy:value73()})
   if(!root.isConnected)return
   prepare(await request('catalog'))
   if(root.isConnected){await blocker73();feedback(l('Gespeichert · Aufbereitung im Hintergrund','Saved · Processing in the background'))}
  }catch(err){if(root.isConnected)feedback(err.message,true)}finally{button.disabled=false}
 }
}

function navigate60(id){
 if(adminTabs.includes(id))requireAdmin()
 if(id==='subs'||id==='files')return manage(id)
 const open={
  notices55,access43,sessions:sessions43,semantic:semanticSettings40,
  ai:()=>aiSettings38(false),aiAdmin:()=>aiSettings38(true),
  blocker73,offline:offlinePage,newsletter:newsletterPage,portable:portablePage,backup:backupPage,
  regional:regionalPage,insights:insightsPage,reading:readingPage,versions:versionPage,noise:noisePage,
  rules:rulesPage,keys:keyPage,security:security25,policy:policy25,devices:devicePage,
  about:aboutPage,personal:profilePage,prefs,users:usersPage,mail:mailPage,oidc:providerPage,brand:brandPage
 }
 if(Object.hasOwn(open,id))return open[id]()
}
