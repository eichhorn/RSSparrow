// Keep consent values outside shared settings, catalog, exports and browser storage.
Object.assign(english,{'Volltext-Cookies':'Full-text cookies','Nur Cookie-Einstellungen des Anbieters sind zulässig.':'Only publisher preference cookies are allowed.','Schlüssel nicht verfügbar.':'Encryption key unavailable.'})
Object.assign(feedErrors,{invalid_consent:'Nur Cookie-Einstellungen des Anbieters sind zulässig.',consent_key:'Schlüssel nicht verfügbar.'})
async function consentPanel(i,back,article){
 const l=tr816,f=book.items[i],path='feeds/'+f.key+'/consent'
 panel('Volltext-Cookies','<div id="cookiePanel"><button type="button" data-action="back">← '+l('Zurück','Back')+'</button><h3>'+esc(f.name)+'</h3><div id="cookieFields">…</div><p id="cookieResult" role="status" aria-live="polite"></p></div>',{back})
 const box=$('#cookieFields'),result=$('#cookieResult')
 function invalidate(){for(const a of entries)if(a[0]===i)delete a.extracted}
 async function load(){
  const data=await request(path)
  if(!box.isConnected)return
  const hosts=Object.keys(data.hosts),active=data.active
  const status=active?l('Aktiv bis ','Active until ')+new Date(data.until*1000).toLocaleDateString(state.lang)+' · '+data.host:data.configured?l('Abgelaufen oder nicht lesbar','Expired or unreadable'):l('Aus · keine Cookies gespeichert','Off · no cookies saved')
  box.innerHTML='<p class="cookieState">'+esc(status)+'</p>'+(data.configured?'<button type="button" class="danger" id="forgetCookies">'+l('Cookies entfernen','Remove cookies')+'</button>':'')
  if(data.configured)$('#forgetCookies').onclick=async()=>{
   try{await request(path,'DELETE');invalidate();result.textContent=l('Aus RSSparrow entfernt.','Removed from RSSparrow.');await load()}catch(e){result.textContent=e.message}
  }
  if(!hosts.length||!data.available){box.append(document.createElement('p'),!hosts.length?l('Noch kein HTTPS-Artikel vorhanden.','No HTTPS articles yet.'):t('Schlüssel nicht verfügbar.'));return}
  const fields=document.createElement('div');box.append(fields)
  const row=()=>'<div class="cookieRow"><input autocomplete="off" spellcheck="false" maxlength="90" placeholder="'+l('Cookie-Name','Cookie name')+'" aria-label="'+l('Cookie-Name','Cookie name')+'"><input type="password" autocomplete="new-password" maxlength="4096" placeholder="'+l('Wert','Value')+'" aria-label="'+l('Cookie-Wert','Cookie value')+'"></div>'
  fields.innerHTML='<label>'+l('Artikel-Host','Article host')+'<select id="cookieHost">'+hosts.map(h=>'<option>'+esc(h)+'</option>').join('')+'</select></label><p>'+l('Öffne das Original und triff dort deine Auswahl. Übernimm aus den Browser-Entwicklertools unter Speicher → Cookies nur den Namen und Wert des Einwilligungs-Cookies. Keine Login-, Sitzungsdaten oder ganzen Cookie-Header.','Open the original and make your choice there. In browser developer tools under Storage → Cookies, copy only the consent cookie name and value. Never enter login details, session cookies or entire cookie headers.')+'</p><div id="cookieRows">'+row()+'</div><button type="button" id="moreCookies">+ '+l('Weiterer Cookie','Another cookie')+'</button><label>'+l('Gültigkeit','Remember for')+'<select id="cookieDays">'+[1,7,30,90].map(n=>'<option value="'+n+'" '+(n===30?'selected':'')+'>'+n+' '+(n===1?l('Tag','day'):l('Tage','days'))+'</option>').join('')+'</select></label><p>'+l('Verschlüsselt pro Feed. Nur für Volltext auf dem gewählten HTTPS-Host. Ersetzt die bisherige Auswahl. Keine automatische Zustimmung oder Abo-Anmeldung.','Encrypted per feed. Only for full text on the selected HTTPS host. Replaces the previous choice. No automatic consent or subscriber sign-in.')+'</p><div class="cookieButtons"><button type="button" id="testCookies">'+l('Volltext testen','Test full text')+'</button><button type="button" class="selected" id="saveCookies">'+l('Speichern','Save')+'</button></div>'
  const host=$('#cookieHost'),rows=$('#cookieRows'),more=$('#moreCookies')
  const preferred=article?.url?.startsWith('https://')?new URL(article.url).hostname:data.host
  if(hosts.includes(preferred))host.value=preferred
  more.onclick=()=>{rows.insertAdjacentHTML('beforeend',row());more.hidden=rows.children.length>=3}
  function wipe(){rows.innerHTML=row();more.hidden=false}
  host.onchange=()=>{wipe();result.textContent=''}
  dialog.addEventListener('close',wipe,{once:true})
  if(data.browser){
   const start=document.createElement('button')
   start.type='button';start.id='startBrowser';start.textContent=l('Im isolierten Browser einrichten','Set up in isolated browser')
   fields.querySelector('label').after(start)
   start.onclick=()=>{
    const session=crypto.randomUUID(),origin=host.value,id=article&&origin===preferred?article.id:data.hosts[origin]
    const panel=$('#cookiePanel'),view=document.createElement('div')
    const post=(op,coords={})=>request(path+'/browser','POST',{op,article:id,host:origin,session,days:Number($('#cookieDays').value),...coords})
    let busy=false,closed=false,src,timer
    panel.classList.add('browsing');view.id='browserView';panel.append(view)
    view.innerHTML='<strong>'+esc(origin)+'</strong><p>'+l('Wähle deine Cookie-Einstellungen im Bild. Kein Login. Nach 3 Minuten wird die Sitzung gelöscht. Nur geprüfte Präferenzen werden auf Wunsch übernommen.','Choose cookie preferences in the image. Do not sign in. The session expires after 3 minutes. Only verified preferences can be saved.')+'</p><img alt="'+l('Anbieterseite','Publisher page')+'" hidden><p aria-live="polite"></p><div></div>'
    const image=view.querySelector('img'),msg=view.querySelector('[aria-live]'),bar=view.querySelector('div')
    const labels={open:l('Browser startet …','Starting browser …'),missing:l('Keine passenden Cookies. Triff deine Auswahl und warte kurz.','No preference cookies yet. Make your choice and wait a moment.'),blocked:l('Cookie-Seite weiterhin aktiv. Nichts gespeichert.','Cookie screen still present. Nothing saved.'),failed:l('Kein Volltext verfügbar. Nichts gespeichert.','Article unavailable. Nothing saved.'),busy:l('Browser belegt. Bitte erneut versuchen.','Browser busy. Try again.'),expired:l('Sitzung beendet. Bitte neu starten.','Session ended. Please restart.'),unavailable:l('Browser oder Seite nicht erreichbar.','Browser or page unavailable.'),verified:l('Volltext geladen. Noch nicht gespeichert.','Article text extracted. Not saved yet.')}
    function end(saved=false){
     if(closed)return
     closed=true;clearTimeout(timer);dialog.removeEventListener('close',cancel)
     if(src)URL.revokeObjectURL(src)
     if(!saved)post('close').catch(()=>{})
     view.remove();panel.classList.remove('browsing')
    }
    function cancel(){end()}
    dialog.addEventListener('close',cancel,{once:true})
    timer=setTimeout(()=>{end();result.textContent=labels.expired},180000)
    function lock(value){busy=value;for(const b of bar.children)b.disabled=b.dataset.op!=='close'&&(busy||!src)}
    async function act(op,coords){
     if(op==='close'){end();return}
     if(busy||closed)return
     lock(true);msg.textContent=op==='open'?labels.open:l('Bitte warten …','Working …')
     try{
      const answer=await post(op,coords)
      if(closed)return
      if(answer.status==='saved'){
       end(true);invalidate()
       if(article&&id===article.id&&entries[current]===article){dialog.close();cancelArticle();await renderArticle(article)}
       else{await load();result.textContent=l('Gespeichert und Volltext geprüft.','Preferences saved and article text verified.')}
       return
      }
      if(answer.status==='ready'){
       if(src)URL.revokeObjectURL(src)
       src=URL.createObjectURL(new Blob([Uint8Array.from(atob(answer.image),c=>c.charCodeAt(0))],{type:'image/jpeg'}))
       image.src=src;image.hidden=false;msg.textContent=''
      }else msg.textContent=labels[answer.status]||labels.unavailable
     }catch{msg.textContent=labels.unavailable}finally{lock(false)}
    }
    image.onclick=e=>{const r=image.getBoundingClientRect();act('click',{x:Math.floor((e.clientX-r.left)*960/r.width),y:Math.floor((e.clientY-r.top)*720/r.height)})}
    for(const [op,title] of Object.entries({close:l('Abbrechen','Cancel'),up:'↑',down:'↓',refresh:l('Bild aktualisieren','Refresh view'),test:l('Testen','Test'),save:l('Prüfen und übernehmen','Verify and save')})){
     const b=document.createElement('button');b.type='button';b.textContent=title;b.dataset.op=op;b.onclick=()=>act(op);bar.append(b)
    }
    act('open')
   }
  }
  const test=$('#testCookies'),saveBtn=$('#saveCookies')
  const hints=document.createElement('div');hints.id='cookieHints';rows.before(hints,result)
  const mode=()=>Array.from(rows.querySelectorAll('input')).some(el=>el.value.trim())?'draft':active&&data.host===host.value?'saved':'empty'
  function update(){
   const state=mode(),seen=new Set()
   let message=''
   for(const pair of rows.children){
    const [key,value]=pair.children,k=key.value.trim(),v=value.value.trim()
    key.removeAttribute('aria-invalid');value.removeAttribute('aria-invalid')
    value.placeholder=l('Cookie-Wert einfügen','Paste cookie value')
    if(!pair.querySelector('button')){
     const remove=document.createElement('button');remove.type='button';remove.textContent='×';remove.setAttribute('aria-label',l('Cookie-Zeile entfernen','Remove cookie row'))
     remove.onclick=()=>{pair.remove();if(!rows.children.length)wipe();more.hidden=false;update()};pair.append(remove)
    }
    if(!k&&!v)continue
    const badKey=!k||seen.has(k)||!/^[a-zA-Z0-9_.-]{1,90}$/.test(k)
    if(badKey||!v||v.includes(';')){
     const bad=badKey?key:value
     bad.setAttribute('aria-invalid','true');bad.setAttribute('aria-describedby','cookieResult')
     if(!message)message=badKey?l('Pro Zeile einen eindeutigen Cookie-Namen eingeben.','Enter a unique cookie name in each row.'):!v?l('Für '+k+' fehlt der Wert. Die Erkennung ermittelt nur Namen. Kopiere den Wert aus dem Browser.','Value missing for '+k+'. Detection only finds names. Copy the value from your browser.'):l('Nur einen Wert einfügen. Keine vollständigen Cookie-Header.','Paste one value only. Do not paste a cookie header.')
    }
    seen.add(k)
   }
   for(const b of hints.querySelectorAll('button'))b.setAttribute('aria-pressed',String(seen.has(b.textContent)))
   test.textContent=state==='draft'?l('Eingaben testen','Test entries'):state==='saved'?l('Gespeicherte testen','Test saved cookies'):l('Cookie-Namen erkennen','Detect cookie names')
   test.disabled=!!message;saveBtn.disabled=state!=='draft'||!!message;result.textContent=message
  }
  const addRow=more.onclick
  more.onclick=()=>{addRow();update()}
  rows.onpaste=e=>{
   const text=e.clipboardData?.getData('text/plain')?.trim()||''
   const [key,value]=e.target.parentElement.children
   if(text.includes(';')||/[\r\n]/.test(text)||/^cookie:/i.test(text)){
    e.preventDefault();result.textContent=l('Bitte nur ein einzelnes Cookie einfügen.','Paste a single cookie only.');return
   }
   const pos=text.indexOf('=')
   if(pos>0&&(e.target===key||key.value.trim()===text.slice(0,pos))){
    e.preventDefault();key.value=text.slice(0,pos);value.value=text.slice(pos+1);update();value.focus()
   }
  }
  rows.oninput=update;host.onchange=()=>{wipe();hints.replaceChildren();update()};update()
  saveBtn.textContent=l('Speichern und testen','Save and test')
  function fieldsValue(){
   const values=Object.create(null)
   for(const pair of rows.children){
    const [name,val]=pair.children,k=name.value.trim(),v=val.value.trim()
    if(!k&&!v)continue
    if(!k||!v||k in values||k.includes('=')||v.includes(';'))throw Error(l('Name und Wert getrennt eintragen. Keine Cookie-Header.','Enter name and value separately. No cookie headers.'))
    values[k]=v
   }
   return {host:host.value,values}
  }
  function suggest(names){
   hints.replaceChildren()
   if(!names?.length)return
   hints.append(l('Namen auswählen und Wert aus dem Browser einfügen','Select a name, then paste its value from your browser'))
   for(const name of names){
    const button=document.createElement('button');button.type='button';button.textContent=name
    button.onclick=()=>{
     const pairs=Array.from(rows.children)
     let pair=pairs.find(r=>r.firstChild.value===name)||pairs.find(r=>!r.firstChild.value&&!r.children[1].value)
     if(!pair&&pairs.length<3){more.click();pair=rows.lastChild}
     if(pair){pair.firstChild.value=name;pair.children[1].focus();update()}
    };hints.append(button)
   }
  }
  async function check(persist){
   const kind=mode(),id=article&&host.value===preferred?article.id:data.hosts[host.value]
   let saved=false
   const controls=[...box.querySelectorAll('input,button,select')]
   try{
    const draft=kind==='draft'?fieldsValue():undefined
    if(persist&&!draft)return
    controls.forEach(el=>el.disabled=true)
    result.textContent=l('Volltext wird geprüft …','Checking full text …')
    if(persist){
     await request(path,'POST',{...draft,days:Number($('#cookieDays').value)})
     saved=true;invalidate();wipe()
    }
    const info=await request('articles/'+id+'/fulltext?probe=1','POST',saved?undefined:draft)
    if(!box.isConnected)return
    if(saved)await load()
    if(!box.isConnected)return
    const prefix=saved?l('Gespeichert. ','Saved. '):kind==='draft'?l('Test ohne Speichern. ','Unsaved test. '):kind==='empty'?l('Kein Cookie aktiv. ','No active cookie. '):l('Gespeicherte Auswahl. ','Saved preferences. ')
    result.textContent=prefix+(info.status==='extracted'?l('Artikeltext extrahiert.','Article text extracted.'):info.status==='consent_required'?l('Cookie-Auswahl erforderlich. Übernimm die Originalwerte aus dem Browser.','Cookie choice required. Enter the original values from your browser.'):l('Kein Artikeltext verfügbar. Original prüfen.','Article unavailable. Check original.'))
    if(!saved)suggest(info.names)
    if((saved||kind==='saved')&&info.status==='extracted'&&article&&article.id===id&&entries[current]===article&&dialog.open){
     dialog.close();cancelArticle();await renderArticle(article)
    }
   }catch(err){if(saved&&box.isConnected)await load().catch(()=>{});result.textContent=(saved?l('Gespeichert. ','Saved. '):'')+err.message}
   finally{controls.forEach(el=>el.disabled=false);saveBtn.disabled=mode()!=='draft'}
  }
  test.onclick=()=>check(false);saveBtn.onclick=()=>check(true)

 }
 try{await load()}catch(err){box.textContent=err.message}
}
