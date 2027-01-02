const english={
 'Alle Artikel':'All articles','Ungelesen':'Unread','Favoriten':'Starred','Ordner':'Folders',
 'Fotografie':'Photography','Nachrichten':'News','Reisen':'Travel','Technik':'Technology','Eigene':'My feeds',
 'Schließen':'Close','Feed hinzufügen':'Add feed','Einstellungen':'Settings','Quellen':'Sources',
 'Suchen (/)':'Search (/)','Alle als gelesen markieren':'Mark all as read','Artikel durchsuchen':'Search articles',
 'Suche schließen':'Close search','Zur Artikelliste':'Back to articles','Fokusmodus (F)':'Focus mode (F)',
 'Vorheriger Artikel (K)':'Previous article (K)','Nächster Artikel (J)':'Next article (J)',
 'Favorit (S)':'Star (S)','Darstellung':'Appearance','Artikel teilen':'Share article',
 'Als gelesen markieren (M)':'Mark as read (M)','Als ungelesen markieren (M)':'Mark as unread (M)',
 'Keine Artikel in dieser Ansicht':'No articles in this view','Kein Artikel ausgewählt':'No article selected',
 'Sprache':'Language','Hell':'Light','Dunkel':'Dark','Schwarz':'Black','Schriftgröße':'Font size','Schriftart':'Font',
 'Blättern':'Navigate','Favorit':'Star','Lesestatus':'Read status','Suche':'Search','Fokusmodus':'Focus mode',
 'Lokaler Prototyp mit fiktiven Beiträgen und KI-generiertem Titelbild.':'Local prototype with fictional articles and an AI-generated cover image.',
 'Als gelesen markieren?':'Mark as read?','Alle ungelesenen Artikel der aktuellen Liste werden als gelesen markiert.':'All unread articles in this list will be marked as read.',
 'Abbrechen':'Cancel','Bestätigen':'Confirm','Als gelesen markiert':'Marked as read','Text teilen':'Share text',
 'Titel und Quelle kopieren':'Copy title and source','Kopiert':'Copied','Mit ⌘C oder Strg+C kopieren':'Press ⌘C or Ctrl+C to copy',
 'Lokale Vorschau mit einem Beispielartikel.':'Local preview with a sample article.','Feed-URL':'Feed URL',
 'Hinzufügen':'Add','Bitte eine gültige Domain eingeben':'Enter a valid domain',
 'Original-Favicons laden':'Load original favicons','RSSparrow lädt die Symbole über den Server.':'RSSparrow loads icons through the server.',
 'Aufklappen':'Expand','Einklappen':'Collapse'
}
const t=label=>state.lang==='en'?(english[label]??label):label
function localize(){
 root.lang=state.lang
 document.querySelectorAll('#app button[title]').forEach(button=>{
  button.dataset.label??=button.title
  button.title=t(button.dataset.label)
 })
 $('[data-do=add] span').textContent=t('Feed hinzufügen')
 input.placeholder=t('Artikel durchsuchen')
 input.setAttribute('aria-label',input.placeholder)
}
function badge(i){
 if(book.items[i].is_virtual)return icon('bookmark')
 const host=new URL(book.items[i].url).hostname
 const newsletter=host==='newsletter.invalid',sender=newsletter?(book.items[i].name||'@'):host
 const hue=Array.from(sender).reduce((a,c)=>(a*31+c.charCodeAt(0))%360,0)
 const r=book.items[i]
 if(!r.paused&&(r.http_status===410||r.failures>=5))return unavailable(r)
 const image=r.artwork?'<img alt="" src="/api/v1/feeds/'+r.key+'/artwork?v='+r.artwork+'">':(!newsletter||state.senderIcons)&&!state.hideIcons?'<img loading="lazy" decoding="async" alt="" src="/api/v1/feeds/'+r.key+'/favicon">':''
 return '<span class="icon" aria-hidden="true"><span style="background:hsl('+hue+' 47% 45%)">'+esc(sender[0].toUpperCase())+'</span>'+image+'</span>'
}
document.addEventListener('error',e=>{if(e.target.matches?.('.icon img,.thumb'))e.target.remove()},true)
document.addEventListener('load',e=>{if(e.target.matches?.('.icon img'))e.target.previousElementSibling.hidden=true},true)
function folder(name,item,indices,label){
 const expanded=!state.closed.includes(name)
 const children=expanded?orderedFeedIndices(name,indices).map(i=>item(book.items[i].id,badge(i),true)).join(''):''
 const target=' data-drop-folder="'+esc(name)+'"'
 return '<div class="folder"'+target+'><button class="toggle" data-folder="'+esc(name)+'" aria-expanded="'+expanded+'" aria-label="'+t(expanded?'Einklappen':'Aufklappen')+' · '+esc(label)+'">'+icon('down')+'</button>'+item(name,folderSign(state.folderIcons?.[name]),true)+'</div><div class="children"'+target+'>'+children+'</div>'
}
