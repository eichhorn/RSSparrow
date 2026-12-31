function accessBadge(a){
 const mode=book.items[a[0]]?.access_mode
 if(!mode||mode==='all')return ''
 const l=tr816
 const label={
  premium:l('Abo','Paid'),
  uncertain:l('Abo?','Paid?'),
  registration:l('Anmeldung','Sign-in'),
  consent:'Cookies'
 }[a.access_state]
 if(!label)return ''
 const reason={
  metadata:l('Uneindeutige Metadaten des Verlags','Inconclusive publisher metadata'),
  wall:l('Bezahlschranke auf der Artikelseite','Publisher paywall on the article page'),
  http402:'HTTP 402'
 }[a.access_reason]
 return '<span class="accessBadge" title="'+esc(reason||label)+'">'+label+'</span> '
}

async function accessPanel(r,back){
 const l=tr816,path='feeds/'+r.key+'/access'
 let cfg
 try{cfg=await request(path)}catch{problem(l('Abruf fehlgeschlagen.','Unable to load settings.'));return}
 if(!dialog.open)return
 panel(l('Bezahlschranke & Abo','Paywall & subscription'),
  '<form id="accessForm"><strong>'+esc(r.name)+'</strong><label>'+l('Artikelzugriff','Article access')+
  '<select id="accessMode"><option value="all">'+l('Alle anzeigen · Prüfung aus','Show all · checks off')+'</option>'+
  '<option value="highlight">'+l('Abo-Artikel kennzeichnen','Highlight paid articles')+'</option>'+
  '<option value="hide">'+l('Erkannte Abo-Artikel ausblenden','Hide detected paid articles')+'</option>'+
  '<option value="subscriber">'+l('Mit Abo lesen','Read with subscription')+'</option></select></label>'+
  '<p>'+l('Bei aktiver Prüfung ruft RSSparrow die letzten 60 Artikelseiten beim Verlag ohne Anmeldung ab. Unsichere Treffer bleiben sichtbar.','When enabled, RSSparrow checks the latest 60 article pages with the publisher without signing in. Uncertain matches stay visible.')+'</p>'+
  '<small>'+l('Erkannte Abo-Artikel','Detected paid articles')+' · '+Number(cfg.paid)+'</small>'+
  '<div id="subscriberOptions"><label>'+l('Persönlicher Volltextfeed des Verlags (optional)','Personal full-text feed from publisher (optional)')+
  '<input id="subscriberURL" type="password" autocomplete="off" placeholder="'+(cfg.connected?l('Gespeichert','Saved'):'https://')+'"></label>'+
  '<p>'+l('Nur HTTPS beim selben Verlag. Keine Passwörter oder Cookies. Ohne passenden Eintrag öffnest du das Original mit deinem Browser-Login.','HTTPS on the same publisher domain only. No passwords or cookies. If no entry matches, open the original with your browser login.')+'</p>'+
  (cfg.connected?'<label><input id="forgetSubscriber" type="checkbox">'+l('Verbindung löschen','Remove connection')+'</label>':'')+'</div>'+
  '<p id="accessRemoval">'+l('Beim Wechsel wird der gespeicherte Abo-Link gelöscht.','Switching mode deletes the saved subscriber link.')+'</p>'+
  '<footer class="accessActions"><button type="button" id="accessBack">'+l('Zurück','Back')+'</button><button type="submit" class="primary">'+l('Speichern','Save')+'</button></footer></form>')
 const mode=$('#accessMode')
 mode.value=cfg.mode
 mode.onchange=()=>{
  $('#subscriberOptions').hidden=mode.value!=='subscriber'
  $('#accessRemoval').hidden=!cfg.connected||mode.value==='subscriber'
 }
 mode.onchange()
 $('#accessBack').onclick=back
 $('#accessForm').onsubmit=async e=>{
  e.preventDefault()
  const remove=!!$('#forgetSubscriber')?.checked
  const url=mode.value==='subscriber'&&!remove?$('#subscriberURL').value.trim():''
  try{
   await request(path,'PUT',{mode:mode.value,url,remove})
  }catch{problem(l('Speichern fehlgeschlagen. Prüfe HTTPS-Adresse, Verlagsdomain und Server-Schlüssel.','Could not save. Check the HTTPS URL, publisher domain and server key.'));return}
  $('#subscriberURL').value=''
  await select(filter)
  back()
 }
}
