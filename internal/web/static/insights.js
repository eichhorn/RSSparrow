// Reading time is independent of read flags. Do not count background or idle tabs.
let readingClock
function startClock(article){
 let last=performance.now(),active=last,ms=0
 const controller=new AbortController(),signal=controller.signal
 const awake=()=>{active=performance.now()}
 for(const event of ['pointerdown','keydown','wheel','touchmove'])window.addEventListener(event,awake,{signal,passive:true})
 $('#reader').addEventListener('scroll',awake,{signal})
 function flush(){
  const seconds=Math.min(30,Math.floor(ms/1000))
  if(!seconds)return
  ms-=seconds*1000
  return request('articles/'+article.id+'/activity','POST',{seconds}).catch(()=>{})
 }
 function tick(){
  const now=performance.now(),elapsed=now-last;last=now
  if(!state.pauseActivity&&document.hasFocus()&&!document.hidden&&!dialog.open&&now-active<90000&&elapsed<2500&&
    $('#reader').clientWidth&&(!matchMedia('(max-width:720px)').matches||body.dataset.pane==='article'))ms+=elapsed
  if(ms>=15000)flush()
 }
 const timer=setInterval(tick,1000)
 window.addEventListener('pagehide',flush,{signal});window.addEventListener('blur',flush,{signal})
 document.addEventListener('visibilitychange',()=>{last=performance.now();if(document.hidden)flush()},{signal})
 readingClock={flush,stop(){clearInterval(timer);controller.abort();flush()}}
}
const statsDate=d=>d.toISOString().slice(0,10)
// The API returns all sources in descending order. Small screens and the
// collapsed list must use the same denominator as the expanded list.
function sourceBreakdown11(data,mode,locale){
 const l=tr816,reading=mode==='reads'
 const rows=(reading?data.sources:data.publishedSources)||[]
 const metric=row=>reading?row.seconds:row.n
 const amount=rows.reduce((total,row)=>total+metric(row),0)
 const heading=l('Quellen · Letzte 30 Tage','Sources · Last 30 days')
 const share=reading?l('Anteil an der aktiven Lesezeit','Share of active reading time'):l('Anteil an veröffentlichten Artikeln','Share of published stories')
 const empty=reading?l('Noch keine Lesezeit erfasst.','No active reading time recorded yet.'):l('Keine Artikel aus diesem Zeitraum in deiner Bibliothek.','No stories from this period in your library.')
 const basis=reading
  ?l('Jeder gelesene Artikel zählt einmal. Erneutes Lesen erhöht die Lesezeit.','Each story counts once. Rereading adds to your reading time.')
  :l('Gezählt werden Artikel in deiner Bibliothek nach Veröffentlichungsdatum.','Counts stories in your library by publication date.')
 const title='<h3>'+heading+'</h3><h4>'+share+'</h4>'
 if(!amount)return title+'<p class="hint11">'+empty+'</p>'
 const percent=new Intl.NumberFormat(locale,{style:'percent',minimumFractionDigits:1,maximumFractionDigits:1})
 const count=new Intl.NumberFormat(locale)
 const stories=n=>count.format(n)+l(' Artikel',n===1?' story':' stories')
 function rowHTML(row){
  const value=metric(row),fraction=value/amount
  const label=fraction>0&&fraction<.001?'&lt;'+percent.format(.001):percent.format(fraction)
  const time=reading?' · '+(row.seconds<60?'&lt;1':count.format(Math.round(row.seconds/60)))+' min':''
  // Visible text carries the measurement so assistive tech need not announce it twice.
  return '<li class="balance36"><span dir="auto">'+esc(row.label)+'</span><b>'+label+'</b>'+
   '<progress aria-hidden="true" value="'+value+'" max="'+amount+'"></progress><small>'+stories(row.n)+time+'</small></li>'
 }
 const list=items=>'<ol role="list">'+items.map(rowHTML).join('')+'</ol>'
 return title+'<p class="hint11">'+basis+'</p>'+list(rows.slice(0,8))+
  (rows.length>8?'<details><summary>'+l('Weitere Quellen','More sources')+' ('+count.format(rows.length-8)+')</summary>'+list(rows.slice(8))+'</details>':'')
}
function activityCalendar(host,data){
 const translate=tr816,locale=state.lang==='en'?'en-US':'de-DE'
 const days=new Map((data.days||[]).map(d=>[d.d,d]))
 const today=new Date(data.today+'T00:00:00Z'),start=new Date(today)
 start.setUTCDate(start.getUTCDate()-364-(today.getUTCDay()+6)%7)
 const week=new Date(today);week.setUTCDate(week.getUTCDate()-(today.getUTCDay()+6)%7)
 const periods=[[translate('Heute','Today'),data.today],[translate('Diese Woche','This week'),statsDate(week)],[translate('Dieser Monat','This month'),data.today.slice(0,7)+'-01']]
 const number=new Intl.NumberFormat(locale)
 function total(min,mode){
  let n=0
  for(const [date,value] of days)if(date>=min&&date<=data.today)n+=value[mode==='reads'?'seconds':'posts']||0
  if(mode==='posts')return number.format(n)
  return n<60?n+' s':(n>=3600?Math.floor(n/3600)+' h ':'')+Math.floor(n%3600/60)+' min'
 }
 host.innerHTML='<div class="modes11" role="group" aria-label="'+translate('Aktivität','Activity')+'">'+
  '<button type="button" data-series="reads">'+translate('Gelesen','Read')+'</button>'+
  '<button type="button" data-series="posts">'+translate('Veröffentlicht','Published')+'</button></div>'+
  '<h3 class="metric11" aria-live="polite"></h3><div class="times11"></div>'+
  '<h3>'+translate('Artikel · 53 Wochen','Stories · 53 weeks')+'</h3>'+
  '<div class="pan11"><div class="calendar11"></div></div>'+
  '<div class="legend11"><output></output><small>'+translate('Weniger','Less')+'</small>'+
  [0,1,2,3,4].map(level=>'<i data-level="'+level+'"></i>').join('')+
  '<small>'+translate('Mehr','More')+'</small></div><div class="sources11"></div>'
 const grid=host.querySelector('.calendar11'),out=host.querySelector('output')
 function render(mode){
  host.querySelector('.metric11').textContent=mode==='reads'?translate('Aktive Lesezeit','Active reading time'):translate('Veröffentlichte Artikel','Published stories')
  host.querySelector('.times11').innerHTML=periods.map(([name,date])=>'<div><small>'+name+'</small><strong>'+total(date,mode)+'</strong></div>').join('')
  host.querySelector('.sources11').innerHTML=sourceBreakdown11(data,mode,locale)
  const max=Math.max(1,...[...days.values()].map(x=>x[mode]||0))
  host.querySelectorAll('[data-series]').forEach(b=>b.setAttribute('aria-pressed',b.dataset.series===mode))
  grid.replaceChildren()
  const date=new Date(start),formats=new Map()
  function format(options){
   const key=JSON.stringify(options)
   if(!formats.has(key))formats.set(key,new Intl.DateTimeFormat(locale,{timeZone:'UTC',...options}))
   return formats.get(key).format(date)
  }
  let selected
  for(let i=0;date<=today;i++,date.setUTCDate(date.getUTCDate()+1)){
   const col=2+Math.floor(i/7),row=i%7+2
   function cell(tag,x,y,text){const el=document.createElement(tag);el.style.gridColumn=x;el.style.gridRow=y;el.textContent=text;grid.append(el);return el}
   if(date.getUTCDate()===1&&col<52)cell('small',col,1,format({month:'short'}))
   if(i<7&&i%2===0)cell('small',1,row,format({weekday:'short'}))
   const value=days.get(statsDate(date))?.[mode]||0,button=cell('button',col,row,'')
   button.type='button'
   button.dataset.level=value?Math.ceil(4*Math.sqrt(value/max)):0
   button.tabIndex=-1;button.title=format({dateStyle:'medium'})+' · '+value
   button.setAttribute('aria-label',button.title)
   button.onmouseenter=()=>out.textContent=button.title
   button.onfocus=button.onclick=()=>{if(selected)selected.tabIndex=-1;selected=button;button.tabIndex=0;out.textContent=button.title}
   button.onkeydown=e=>{const step={ArrowLeft:-7,ArrowRight:7,ArrowUp:-1,ArrowDown:1}[e.key];if(step){e.preventDefault();grid.querySelectorAll('button')[i+step]?.focus()}}
  }
  grid.lastChild.click();grid.parentElement.scrollLeft=grid.scrollWidth
 }
 host.querySelectorAll('[data-series]').forEach(b=>b.onclick=()=>render(b.dataset.series));render('reads')
}

Object.assign(english,{'Statistik':'Insights','Lesezeit und Quellen':'Reading time and sources'})
async function insightsPage(){
 const l=tr816
 settingsFrame('insights','<label class="settingRow">'+l('Aktive Lesezeit erfassen','Track active reading time')+'<input id="trackReading" type="checkbox" '+(!state.pauseActivity?'checked':'')+'></label><div id="stats11">…</div><p class="hint11">'+l('Die Lesezeit pausiert im Hintergrund und nach 90 Sekunden Inaktivität. Im Kalender zählt jeder aktiv gelesene Artikel einmal pro Tag.','Reading time pauses in the background and after 90 idle seconds. The calendar counts each actively read story once per day.')+'</p>')
 const host=$('#stats11')
 $('#trackReading').onchange=e=>{state.pauseActivity=!e.target.checked;save()}
 try{
  await readingClock?.flush()
  const data=await request('insights?zone='+encodeURIComponent(state.zone||Intl.DateTimeFormat().resolvedOptions().timeZone||'UTC'))
  if(host.isConnected)activityCalendar(host,data)
 }catch(err){host.textContent=err.message}
}
function wordStarts(container){
 if(!container)return
 if(!state.wordStarts){
  for(const mark of container.querySelectorAll('b[data-prefix]'))mark.replaceWith(mark.textContent)
  container.normalize()
  delete container.dataset.emphasis;return
 }
 if(container.dataset.emphasis)return
 container.dataset.emphasis='yes'
 const walker=document.createTreeWalker(container,NodeFilter.SHOW_TEXT),nodes=[]
 while(walker.nextNode())if(!walker.currentNode.parentElement.closest('b,strong,code,pre,kbd,button,svg,style,script'))nodes.push(walker.currentNode)
 for(const node of nodes){
  const text=node.data,frag=document.createDocumentFragment();let offset=0
  for(const match of text.matchAll(/\p{L}[\p{L}\p{M}]{2,}/gu)){
   const letters=Array.from(match[0]),end=Math.ceil(letters.length*.45),bold=document.createElement('b')
   bold.dataset.prefix='';bold.textContent=letters.slice(0,end).join('')
   frag.append(text.slice(offset,match.index),bold,letters.slice(end).join(''));offset=match.index+match[0].length
  }
  if(offset){frag.append(text.slice(offset));node.replaceWith(frag)}
 }
}
function typeControls(){
 const l=tr816
 const fonts=[['Georgia,serif','Georgia'],['system-ui,sans-serif','System'],['Palatino,serif','Palatino'],['Verdana,sans-serif','Verdana'],['ui-monospace,monospace','Mono']]
 function toggle(id,label,value){return '<label class="settingRow">'+label+'<input type="checkbox" data-style="'+id+'" '+(value?'checked':'')+'></label>'}
 function slider(id,label,min,max,step,value){return '<label>'+label+'<input type="range" data-option="'+id+'" min="'+min+'" max="'+max+'" step="'+step+'" value="'+value+'"><output>'+value+'</output></label>'}
 return '<h3>'+l('Lesestil','Reading style')+'</h3><div id="sample11">'+l('Ein guter Text braucht Ruhe. Entdecke die','A good story deserves your attention. Explore the')+' <span class="sampleLink">'+l('Welt der Nachrichten','world of news')+'</span>.</div><label class="settingRow">'+t('Schriftart')+'<select id="face11">'+fonts.map(([v,label])=>'<option value="'+v+'" '+(v===state.font?'selected':'')+'>'+label+'</option>').join('')+'</select></label><div class="options">'+slider('size',l('Standardschriftgröße (px)','Default font size (px)'),14,26,1,state.size)+slider('tracking',l('Zeichenabstand (em)','Letter spacing (em)'),0,.12,.01,state.tracking||0)+'</div>'+toggle('wordStarts',l('Wortanfänge betonen','Emphasize word beginnings'),state.wordStarts)+toggle('plainLinks',l('Farbige Links','Colored links'),!state.plainLinks)+toggle('highContrast',l('Kontrast erhöhen','Increase contrast'),state.highContrast)+'<button id="typeReset">'+l('Lesestil zurücksetzen','Reset reading style')+'</button>'
}
function styleReader(){
 const root=document.documentElement
 root.classList.toggle('contrast11',!!state.highContrast);root.classList.toggle('plain11',!!state.plainLinks)
 root.style.setProperty('--tracking',(state.tracking||0)+'em')
}
function bindType(){
 wordStarts($('#sample11'))
 $('#face11').onchange=e=>{state.font=e.target.value;save();draw()}
 dialog.querySelectorAll('[data-style]').forEach(input=>input.onchange=()=>{
  const id=input.dataset.style
  state[id]=id==='plainLinks'?!input.checked:input.checked
  if(id==='wordStarts'){wordStarts($('#sample11'));wordStarts($('#reader .copy'))}
  styleReader();save();scheduleProgress()
 })
 $('#typeReset').onclick=()=>{
  Object.assign(state,{font:'Georgia,serif',size:18,spacing:1.7,measure:720,tracking:0,plainLinks:false,wordStarts:false,highContrast:false})
  wordStarts($('#reader .copy'));save();draw();prefs()
 }
}
