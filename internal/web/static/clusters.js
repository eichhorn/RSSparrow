'use strict'

function coverageLabel(a){
 const tr=tr816
 const feeds=a.sources.map(key=>book.items.findIndex(f=>f.key===key)).filter(n=>n>=0)
 const names=feeds.map(n=>book.items[n].name).join(' · ')
 const count=a.sources.length
 return '<span class="eventIcons" aria-hidden="true">'+feeds.slice(0,3).map(badge).join('')+'</span>'+
  '<span title="'+esc(names)+'">'+count+tr(' Feeds',' feeds')+
  (a.copies>count?' · '+a.copies+tr(' Artikel',' articles'):'')+'</span>'
}

function coverageLink(i){
 const parent=entries[i].parentIndex??i,a=entries[parent]
 if(!a?.event_group||!a.sources?.length)return
 const btn=document.createElement('button')
 btn.id='eventOpen'
 btn.innerHTML=coverageLabel(a)
 btn.setAttribute('aria-haspopup','dialog')
 btn.onclick=()=>showCoverage(parent)
 $('#articleMenu').before(btn)
}

async function showCoverage(i){
 const a=entries[i],tr=tr816
 if(!a?.event_group||a.loadingCopies)return
 modal(tr('Zum selben Ereignis','More coverage'),'<div id="coverage20" aria-live="polite">…</div>')
 dialog.classList.add('wide')
 const panel=$('#coverage20')
 async function render(more=false){
  try{
   if(!a.expanded||more)await toggleCopies(i,more)
   if(!panel.isConnected||!dialog.open)return
   if(entries[i]!==a){dialog.close();return}
   const group=[i,...a.children19]
   panel.innerHTML=note(a.ai_group?tr('KI-Vergleich von Inhalt, Titel und Zeitpunkt. Jeder Artikel behält seinen Lesestatus.','AI comparison of content, headlines and time. Each story keeps its own read status.'):tr('Nach Überschrift, Textanfang und Zeitpunkt gruppiert. Jeder Artikel hat einen eigenen Lesestatus.','Grouped by headline, opening text and time. Every article keeps its own read status.'))+
    group.map(n=>{
     const row=entries[n]
     return '<button class="eventStory" data-story="'+n+'" aria-current="'+(n===current)+'">'+
      badge(row[0])+'<span><span class="eventMeta">'+esc(book.items[row[0]].name)+' · '+esc(absoluteStamp(row.published,false))+
      (unread(n)?tr(' · Ungelesen',' · Unread'):'')+'</span><strong>'+esc(row.title)+'</strong></span></button>'
    }).join('')+(a.moreCopies?'<button id="eventMore">'+t('Weitere laden')+'</button>':'')
   panel.querySelectorAll('[data-story]').forEach(btn=>btn.onclick=()=>{
    dialog.close()
    if(+btn.dataset.story!==current)openEntry(+btn.dataset.story)
   })
   if(a.moreCopies)$('#eventMore').onclick=()=>render(true)
   panel.querySelector('[aria-current=true]')?.focus()
  }catch(err){panel.textContent=err.message}
 }
 await render()
}
