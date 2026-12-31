// Reader interactions. Keep actions outside the article button.
function appearance70(){
 const rows=[['noQuick','Schnellaktionen in der Liste','List quick actions'],['noMotion','Dezente Animationen','Subtle animations'],['noSparrow','Sparrow-Überraschungen','Sparrow surprises']]
 const tips={
  noQuick:tr816('Mit Maus oder Tastatur Artikel direkt in der Liste als gelesen markieren, favorisieren oder archivieren.','Hover over a story or focus it with the keyboard to mark it read, star it or archive it.'),
  noMotion:tr816('Kurze Animationen bestätigen Aktionen wie das Setzen eines Favoriten. Die Systemeinstellung für reduzierte Bewegung hat Vorrang.','A small animation confirms actions like starring a story. Your system’s reduced motion setting takes priority.'),
  noSparrow:tr816('Klicke dreimal schnell auf das Logo in der Seitenleiste, um den Spatz zu wecken.','Click the sidebar logo three times quickly to wake the sparrow.')
 }
 return '<div class="options">'+rows.map(([k,de,en])=>'<label><span>'+tr816(de,en)+'<small class="optionHelp">'+tips[k]+'</small></span><input type="checkbox" data-invert data-option="'+k+'" '+(state[k]?'':'checked')+'></label>').join('')+'</div>'
}
function quick70(i){
 if(state.noQuick)return ''
 const l=tr816,a=entries[i]
 const action=(key,glyph,label)=>'<button data-fast="'+key+'" data-index="'+i+'" title="'+label+'" aria-label="'+label+'">'+icon(glyph)+'</button>'
 return '<div class="quick70">'+action('read',unread(i)?'checks':'circle',unread(i)?l('Als gelesen markieren','Mark read'):l('Als ungelesen markieren','Mark unread'))+
 action('star','star',star(i)?l('Favorit entfernen','Unstar'):l('Favorit hinzufügen','Star'))+
 action('archive','archive',a.archived?l('Wiederherstellen','Restore'):l('Archivieren','Archive'))+'</div>'
}
function motion70(){return !state.noMotion&&!matchMedia('(prefers-reduced-motion: reduce)').matches}
function pulse70(i,key){
 if(!motion70())return
 const el=current===i?$('main [data-do="'+key+'"] svg'):$('#rows [data-id="'+i+'"] .source')
 el?.animate?.([{opacity:.55,transform:'scale(.94)'},{transform:'scale(1.08)'},{opacity:1,transform:'none'}],210)
}
function tips70(){
 for(const b of document.querySelectorAll('header [data-do]')){
  const k=b.dataset.do
  if(!Object.hasOwn(keyNames,k))continue
  const label=b.title.split(' (')[0]||tr816(...keyNames[k])
  b.title=label+(binding(k)?' ('+binding(k)+')':'')
  b.setAttribute('aria-label',label)
 }
}
function bird70(){
 return '<svg viewBox="0 0 100 80" aria-hidden="true"><path fill="#edaa46" d="M75 26l16 5-16 5M49 56v12h4V56m8 0v12h4V56"/><path fill="currentColor" d="M6 57l23-7C42 45 38 14 61 14c24 0 22 40 1 47-14 5-25-2-32-3L11 66l8-10Z"/><path fill="#fff" opacity=".8" d="M76 35Q64 37 53 60q20 0 23-25"/><path class="wing70" fill="#235395" d="M52 32Q28 30 14 55q36 5 38-23"/><circle cx="67" cy="27" r="4" fill="#10192a"/><circle cx="68" cy="26" r="1.5" fill="white"/></svg>'
}
function flight70(){
 if(state.noSparrow||!me||$('.flight70'))return
 notify(tr816('Piep! Du hast mich gefunden.','Chirp! You found me.'))
 if(!motion70())return
 const flight=document.createElement('div')
 flight.className='flight70';flight.setAttribute('aria-hidden','true')
 flight.innerHTML=bird70()
 document.body.append(flight)
 setTimeout(()=>flight.remove(),3500)
}
function gallery70(box,img){
 const images=[...box.querySelectorAll('img:not([hidden])')]
 let index=images.indexOf(img),scale=1,start
 modal('Artikelbild','<figure id="stage70"><img></figure><p id="caption70"></p><footer id="zoom70"><button aria-label="'+t('Zurück')+'">‹</button><output></output><button aria-label="'+tr816('Weiter','Next')+'">›</button><button aria-label="Zoom −">−</button><button>100%</button><button aria-label="Zoom +">+</button></footer>')
 dialog.classList.add('zoomImage')
 const stage=$('#stage70'),photo=stage.firstChild,[prev,next,minus,fit,plus]=$('#zoom70').querySelectorAll('button')
 function zoom(n){
  scale=Math.max(1,Math.min(4,n))
  photo.style.width=photo.style.height=fit.textContent=(scale*100)+'%'
  minus.disabled=scale===1;plus.disabled=scale===4
  stage.scrollLeft=(stage.scrollWidth-stage.clientWidth)/2
  stage.scrollTop=(stage.scrollHeight-stage.clientHeight)/2
 }
 function show(delta){
  index=(index+delta+images.length)%images.length
  const item=images[index]
  photo.src=item.src;photo.alt=item.alt
  $('#caption70').textContent=item.closest('figure')?.querySelector('figcaption')?.textContent.trim()||item.alt
  $('#zoom70 output').textContent=(index+1)+' / '+images.length
  next.hidden=prev.hidden=images.length===1
  zoom(1)
 }
 prev.onclick=()=>show(-1);next.onclick=()=>show(1)
 fit.onclick=()=>zoom(1);plus.onclick=()=>zoom(scale+1);minus.onclick=()=>zoom(scale-1)
 photo.onclick=()=>zoom(scale===1?2:1)
 stage.ontouchstart=e=>{start=e.touches.length===1?e.touches[0]:null}
 stage.ontouchend=e=>{
  if(!start||scale!==1)return
  const end=e.changedTouches[0],x=end.clientX-start.clientX
  if(Math.abs(x)>60&&Math.abs(x)>2*Math.abs(end.clientY-start.clientY))show(x>0?-1:1)
 }
 function keys(e){
  if(e.ctrlKey||e.metaKey||e.altKey)return
  const b={ArrowLeft:prev,ArrowRight:next,'+':plus,'-':minus,'0':fit}[e.key]
  if(b instanceof HTMLButtonElement){e.preventDefault();b.click()}
 }
 dialog.addEventListener('keydown',keys)
 dialog.addEventListener('close',()=>{
  dialog.removeEventListener('keydown',keys);dialog.classList.remove('zoomImage')
  if(img.isConnected)img.focus({preventScroll:true})
 },{once:true})
 show(0)
}
// Exclude retry, cleanup and full-text controls from whole-excerpt selections.
function passage70(s){
 const box=$('#reader .copy'),content=box?.querySelector('.fullArticle')||box?.querySelector(':scope > p')
 if(!content||!s?.rangeCount||s.isCollapsed||!box.contains(s.anchorNode)||!box.contains(s.focusNode))return ''
 const r=s.getRangeAt(0).cloneRange()
 if(!r.intersectsNode(content))return ''
 if(content.contains(r.startContainer)&&content.contains(r.endContainer))return s.toString().trim()
 if(!content.contains(r.startContainer))r.setStart(content,0)
 if(!content.contains(r.endContainer))r.setEnd(content,content.childNodes.length)
 return r.toString().trim()
}
function readerPopovers70(reader){
 let timer,selectionTimer,controller,objectURL,anchor
 const pop=document.createElement('div')
 pop.id='pop70';pop.hidden=true;document.body.append(pop)
 function clear(){
  clearTimeout(timer);clearTimeout(selectionTimer);controller?.abort();anchor=null
  if(objectURL)URL.revokeObjectURL(objectURL)
  objectURL=null;pop.replaceChildren();pop.hidden=true
 }
 function position(rect,kind){
  pop.className=kind;pop.hidden=false
  const w=pop.offsetWidth,h=pop.offsetHeight
  pop.style.left=Math.max(8,Math.min(innerWidth-w-8,(rect.left+rect.right-w)/2))+'px'
  pop.style.top=Math.max(8,rect.top>h+16?rect.top-h-10:Math.min(innerHeight-h-8,rect.bottom+10))+'px'
 }
 function preview(e){
  if(!state.linkCards||dialog.open||e.pointerType&&e.pointerType!=='mouse'||!getSelection()?.isCollapsed)return
  const a=e.target.closest('.fullArticle a[href],.meta a[href]'),item=entries[current]
  if(!a||anchor===a||!item||book.items[item[0]]?.access_mode==='subscriber'||['premium','registration','uncertain'].includes(item.access_state))return
  const url=new URL(a.href,location.href)
  if(!/^https?:$/.test(url.protocol)||url.origin===location.origin||url.username||url.password||/unsubscribe|signout|logout|abmelden|token=|password=|confirm|activate/i.test(url.href))return
  clear();anchor=a;url.hash=''
  timer=setTimeout(async()=>{
   controller=new AbortController()
   const signal=controller.signal
   try{
    const res=await fetch('/api/v1/link-card',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({url:url.href}),signal})
    if(!res.ok)return
    const card=await res.json()
    if(signal.aborted||dialog.open||!a.isConnected||item!==entries[current])return
    if(card.image){
     const pic=new Image();pic.alt=''
     objectURL=URL.createObjectURL(new Blob([Uint8Array.from(atob(card.image),v=>v.charCodeAt(0))],{type:'image/jpeg'}))
     pic.src=objectURL;pop.append(pic)
    }
    for(const [tag,value] of [['small',card.host],['b',card.title],['span',card.description]]){
     if(!value)continue
     const node=document.createElement(tag);node.textContent=value;pop.append(node)
    }
    position(a.getBoundingClientRect(),'card70')
   }catch{/* Follow the original link normally when a preview is unavailable. */}
  },550)
 }
 for(const type of ['pointerover','focusin'])reader.addEventListener(type,preview)
 for(const type of ['pointerout','focusout'])reader.addEventListener(type,e=>{
  if(anchor&&anchor.contains(e.target)&&!anchor.contains(e.relatedTarget))clear()
 })
 function selection(){
  const s=getSelection(),item=entries[current]
  if(!item||dialog.open||state.noSelection)return
  const value=passage70(s)
  if(!value)return
  const rect=s.getRangeAt(0).getBoundingClientRect(),l=tr816
  if(rect.bottom<0||rect.top>innerHeight)return
  clear()
  const add=(name,action)=>{
   const b=document.createElement('button');b.textContent=name
   b.onpointerdown=e=>e.preventDefault()
   b.onclick=async()=>{
    clear()
    if(entries[current]!==item)return
    try{await action()}catch{notify(l('Aktion fehlgeschlagen','Action failed'))}
   }
   pop.append(b)
  }
  add(l('Kopieren','Copy'),async()=>{await navigator.clipboard.writeText(value);notify(l('Kopiert','Copied'))})
  add(l('Teilen','Share'),()=>sharePage(value))
  if($('#aiRead38')){
   add(l('Übersetzen','Translate'),()=>aiReader38(item,'translate',value))
   add(l('Erklären','Explain'),()=>aiReader38(item,'simple',value))
  }
  position(rect,'selection70')
 }
 document.addEventListener('selectionchange',()=>{
  if(pop.contains(document.activeElement))return
  clear()
  if(!getSelection()?.isCollapsed)selectionTimer=setTimeout(selection,240)
 })
 document.addEventListener('pointerdown',e=>{if(!pop.contains(e.target))clear()},true)
 document.addEventListener('keydown',e=>{
  if(e.key==='Escape'&&(!pop.hidden||anchor)){e.stopPropagation();clear()}
 },true)
 new MutationObserver(clear).observe(dialog,{attributes:true,attributeFilter:['open']})
 window.addEventListener('resize',clear)
 reader.addEventListener('scroll',clear)
 return clear
}
let resetReader70
function refresh70(reset){
 tips70();scheduleProgress();resetReader70?.(reset)
}
function setupDelight70(){
 const reader=$('#reader'),main=$('main'),clear=readerPopovers70(reader)
 const top=document.createElement('button')
 top.id='top70';top.hidden=true;top.innerHTML=icon('up');main.append(top)
 const reveal=()=>main.classList.remove('tucked70')
 let last=0,taps=0,timeout
 resetReader70=reset=>{
  clear()
  document.documentElement.classList.toggle('motion70',motion70())
  main.classList.toggle('smart70',!!state.hideTools)
  if(reset||!state.hideTools)reveal()
  if(reset)last=0
  top.title=tr816('Nach oben','Back to top');top.setAttribute('aria-label',top.title)
  top.hidden=reset||!!state.noTop||reader.scrollTop<reader.clientHeight
 }
 reader.addEventListener('scroll',()=>{
  const y=reader.scrollTop
  top.hidden=!!state.noTop||y<reader.clientHeight
  if(!state.hideTools||y<100||y<last-12){reveal();last=y}
  else if(y>last+55){main.classList.add('tucked70');last=y}
 })
 main.querySelector('header').addEventListener('focusin',reveal)
 main.addEventListener('pointermove',e=>{if(state.hideTools&&e.clientY-main.getBoundingClientRect().top<35)reveal()})
 top.onclick=()=>reader.scrollTo({top:0,behavior:motion70()?'smooth':'instant'})
 $('#rows').addEventListener('click',async e=>{
  const b=e.target.closest('[data-fast]')
  if(!b||b.disabled)return
  const i=+b.dataset.index,key=b.dataset.fast,keyboard=e.detail===0
  b.disabled=true
  try{
   if(key==='archive')await file21(i,entries[i].archived?'restore':'archive')
   else await changeFlag(i,key)
   if(keyboard)$('#rows [data-fast="'+key+'"][data-index="'+i+'"]')?.focus({preventScroll:true})
  }catch{notify(tr816('Aktion fehlgeschlagen','Action failed'))}
  finally{b.disabled=false}
 })
 $('#appIcon').addEventListener('click',()=>{
  clearTimeout(timeout)
  if(++taps===3){flight70();taps=0}
  timeout=setTimeout(()=>taps=0,850)
 })
}
