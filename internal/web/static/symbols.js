// Only these local paths can enter folder SVGs. Preferences contain a key and a palette index.
const signs={
 'Technology · Technik':[
 ['monitor','Bildschirm','M2 4h20v13H2zM12 17v4M7 21h10'],['code','Code','M7 6l-6 6 6 6m10-12 6 6-6 6M14 3l-4 18'],['cloud','Wolke','M6 19a5 5 0 0 1 0-10 7 7 0 0 1 14 2 4 4 0 0 1-1 8Z'],['phone','Handy','M6 2h12v20H6zM11 18h2'],['rss','RSS','M3 4a17 17 0 0 1 17 17M3 11a10 10 0 0 1 10 10M5 18a1 1 0 1 0 .1 0'],['security','Sicherheit','M12 2l9 4v6q-1 6-9 10Q3 18 3 12V6ZM8 12l3 3 5-6'],['server','Server','M2 3h20v7H2zM2 14h20v7H2zM6 6h1M6 17h1'],['camera','Kamera','M2 7h5l2-3h6l2 3h5v13H2ZM16 13a4 4 0 1 1-8 0 4 4 0 0 1 8 0']],
 'Life · Alltag':[
 ['home','Haus','M2 11l10-9 10 9M5 9v12h14V9M10 21v-7h4v7'],['books','Bücher','M3 4h4v16H3zM10 4v16M14 5l4-1 4 15-4 1Z'],['briefcase','Arbeit','M2 7h20v14H2zM8 7V3h8v4M2 12h20M12 11v3'],['news','Nachrichten','M3 3h18v18H3zM6 7h12M6 11h5v6H6zM14 11h4m-4 4h4'],['coffee','Kaffee','M3 8h14v6a6 6 0 0 1-6 6H9a6 6 0 0 1-6-6ZM17 9h2a3 3 0 0 1 0 6h-2M7 2v3m5-3v3'],['music','Musik','M9 17V5l12-3v13M9 17a3 3 0 1 1-3-3h3M21 15a3 3 0 1 1-3-3h3'],['film','Film','M2 4h20v16H2zM7 4v16M17 4v16M2 9h5m10 0h5M2 15h5m10 0h5'],['heart','Herz','M12 21L3 12C-2 5 7 0 12 7c5-7 14-2 9 5Z']],
 'Activity · Aktivität':[
 ['mountain','Berge','M1 20L10 3l6 10 3-4 4 11ZM7 9l3 2 3-2'],['travel','Reisen','M2 12l8-3 1-6q1-3 2 0l1 6 8 3v2l-8-1-1 6 3 2H8l3-2-1-6-8 1Z'],['sport','Sport','M2 9v6M5 6v12M5 12h14M19 6v12M22 9v6'],['game','Spiel','M4 8q1-3 5-2h6q4-1 5 2l2 10q-1 3-5-2H7q-4 5-5 2ZM6 11h4m-2-2v4m7-2h1m1-2h1'],['sun','Sonne','M17 12a5 5 0 1 1-10 0 5 5 0 0 1 10 0M12 1v3m0 16v3M1 12h3m16 0h3M4 4l2 2m12 12 2 2M4 20l2-2M18 6l2-2'],['time','Zeit','M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M12 6v6l4 2'],['bolt','Blitz','M14 1L4 14h7l-1 9 10-13h-7Z'],['gift','Geschenk','M3 10h18v11H3zM2 6h20v4H2zM12 6v15M12 6C1 7 6-5 12 6c6-11 11 1 0 0']]
}
const signList=Object.values(signs).flat(),inks=['inherit','#438dea','#26aa86','#e5a331','#e66762','#b078dc']
const categories=[['history','Zuletzt','Recent'],['monitor','Technik','Technology',/monitor|cpu|code|computer|phone|laptop|server|wifi|network|database|file|mouse|screen|keyboard|terminal|tablet|bluetooth|disc|cable|usb|printer|camera|tv|radio|cloud|battery|plug|power|router/],['briefcase','Arbeit','Business',/bank|briefcase|book|chart|office|calculator|dollar|wallet|credit|coin|money|building|receipt|calendar|clipboard|presentation|euro|store|mail|shopping/],['leaf','Natur','Nature',/tree|leaf|flower|sun|rain|bird|dog|cat|fish|snow|wind|moon|mountain|sprout|waves|bug|rabbit|paw|earth|flame/],['pizza','Essen','Food',/cup|coffee|beer|wine|glass|utensils|cake|candy|cookie|croissant|pizza|apple|cherry|banana|carrot|beef|soup|chef|salad|sandwich|milk|citrus|egg|pot-|cooking|ice-cream|popcorn|grape/],['bike','Aktivität','Activity',/bike|ball|dumbbell|sport|heart|person|game|music|headphone|trophy|medal|play|guitar|drum|tent|piano|swim|volley|weight|goal|dices|chess|golf/],['plane','Reisen','Travel',/air|plane|car-|^car$|bus|train|tram|compass|map|luggage|ship|hotel|truck|globe|sail|rocket|route|tent|landmark|waypoint|baggage/],['box','Objekte','Objects',/lamp|hammer|tool|box|chair|house|bed|key|lock|shirt|scissors|brush|gift|pen|wrench|bell|watch|clock|sofa|door|lightbulb|sword|umbrella|backpack|package/],['shapes','Symbole','Symbols',/.*/]]
let glyphs={},loadingGlyphs
function loadGlyphs(){
 if(!loadingGlyphs)loadingGlyphs=fetch('/glyphs.json').then(r=>r.json()).then(data=>{glyphs=data;return data}).catch(e=>{loadingGlyphs=null;throw e})
 return loadingGlyphs
}
function glyph(name,color=0){
 const entry=signList.find(x=>x[0]===name)
 const shape=entry?'<path d="'+entry[2]+'"/>':Object.hasOwn(glyphs,name)?glyphs[name]:''
 if(!shape)return icon('folder')
 return '<svg class="folderGlyph" style="color:'+inks[Number(color)%inks.length]+'" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'+shape+'</svg>'
}
function folderSign(value){
 const [name,color]=String(value||'').split(':')
 if(name&&!loadingGlyphs&&!signList.some(x=>x[0]===name))loadGlyphs().then(()=>{if(me)draw()}).catch(()=>{})
 return glyph(name,color)
}
function pickSign(g){
 const root=$('#signs');let [name,color]=(state.folderIcons?.[g?.id]||'folder:0').split(':'),tab=-1
 root.innerHTML='<div class="signTools"><input type="search" placeholder="Filter …" aria-label="Filter"><button type="button" title="'+tr816('Zufall','Shuffle')+'">⤨</button><button type="button" title="'+tr816('Farbe','Color')+'">●</button><button type="button" title="'+t('Zurücksetzen')+'">'+icon('folder')+'</button></div><div class="signResults"></div><div class="iconTabs"></div>'
 const [shuffle,paint,reset]=root.querySelectorAll('button'),input=root.querySelector('input'),grid=root.querySelector('.signResults'),tabs=root.lastElementChild
 let names,groups
 function setup(){
 names=[...new Set([...signList.map(x=>x[0]),...Object.keys(glyphs)])].filter(k=>k!=='folder').sort()
 groups=categories.map(()=>[]);groups[0]=(state.recentIcons||[]).filter(k=>names.includes(k))
 for(const k of names)groups[categories.findIndex(c=>c[3]?.test(k))].push(k)
 render()
 }
 function render(){
 root.dataset.value=name==='folder'?'':name+':'+color;paint.style.color=inks[color];shuffle.innerHTML=glyph('shuffle');reset.innerHTML=glyph('folder')
 const query=input.value.toLowerCase().trim()
 const button=(k,label,attr,selected)=>'<button type="button" '+attr+' title="'+esc(label)+'" aria-label="'+esc(label)+'" aria-pressed="'+selected+'">'+glyph(k,attr.startsWith('data-symbol')?color:0)+'</button>'
 tabs.innerHTML=categories.map(([k,de,en],i)=>button(k,tr816(de,en),'data-cat="'+i+'"',tab===i)).join('')
 grid.innerHTML=groups.map((keys,i)=>{
 if(tab>=0&&tab!==i)return ''
 const [,de,en]=categories[i]
 const list=keys.filter(k=>[k.replaceAll('-',' '),k,signList.find(x=>x[0]===k)?.[1],de,en].join(' ').toLowerCase().includes(query))
 return list.length?'<h3>'+tr816(de,en)+'</h3>'+list.map(k=>button(k,k,'data-symbol="'+k+'"',name===k)).join(''):''
 }).join('')||'<p>'+tr816('Keine Symbole','No icons')+'</p>'
 }
 input.oninput=()=>{tab=-1;render();grid.scrollTop=0}
 tabs.onclick=e=>{const b=e.target.closest('button');if(!b)return;tab=tab===+b.dataset.cat?-1:+b.dataset.cat;input.value='';render();grid.scrollTop=0;tabs.children[+b.dataset.cat].focus()}
 grid.onclick=e=>{const b=e.target.closest('button');if(!b)return;name=b.dataset.symbol;root.dataset.value=name+':'+color;grid.querySelectorAll('button').forEach(el=>el.setAttribute('aria-pressed',el.dataset.symbol===name))}
 grid.onkeydown=e=>{const b=e.target.closest('button');if(!b||!e.key.startsWith('Arrow'))return;e.preventDefault();const all=[...grid.querySelectorAll('button')],cols=getComputedStyle(grid).gridTemplateColumns.split(' ').length;all[all.indexOf(b)+({ArrowLeft:-1,ArrowRight:1,ArrowUp:-cols,ArrowDown:cols}[e.key])]?.focus()}
 shuffle.onclick=()=>{name=names[Math.floor(Math.random()*names.length)];tab=-1;input.value='';render();grid.querySelector('[aria-pressed=true]')?.scrollIntoView({block:'nearest'})}
 paint.onclick=()=>{color=(+color+1)%inks.length;render()};reset.onclick=()=>{name='folder';color=0;input.value='';tab=-1;render()}
 setup();loadGlyphs().then(()=>{if(root.isConnected)setup()}).catch(()=>{})
}
function commitSign(id,name,sign){
 const icons={...state.folderIcons};if(id)delete icons[id];if(name&&sign)icons[groupID(name)]=sign
 if(name&&sign)state.recentIcons=[...new Set([sign.split(':')[0],...(state.recentIcons||[])])].slice(0,12)
 state.folderIcons=icons;save();draw()
}
async function readArtwork(){
 const file=$('#artFile').files[0]
 if(!file)return $('#clearArt')?.checked?'':undefined
 const fail=()=>new Error(tr816('Bitte PNG, SVG oder WebP bis 512 KB wählen.','Choose PNG, SVG or WebP up to 512 KB.'))
 if(!['image/png','image/svg+xml','image/webp'].includes(file.type)||file.size>524288)throw fail()
 const src=URL.createObjectURL(file),img=new Image()
 try{
  img.src=src;await img.decode()
  const size=Math.max(img.naturalWidth,img.naturalHeight);if(!size||size>4096)throw fail()
  const canvas=document.createElement('canvas');canvas.width=canvas.height=96
  const w=96*img.naturalWidth/size,h=96*img.naturalHeight/size
  canvas.getContext('2d').drawImage(img,(96-w)/2,(96-h)/2,w,h)
  return canvas.toDataURL('image/png').split(',')[1]
 }catch{throw fail()}finally{URL.revokeObjectURL(src)}
}
function unavailable(feed){return feed.paused?'':feed.http_status===410?'<span class="skull" title="HTTP 410 · Gone">☠</span>':feed.failures>=5?'<span class="skull" title="'+tr816('Mindestens fünf Abruffehler in Folge','At least five consecutive fetch failures')+'">☠</span>':''}
function trend(stats,detail=false){
 if(!stats)return ''
 const now=Math.floor(Date.now()/1000),today=Math.floor(now/86400),counts=Array.from({length:30},(_,i)=>Number(stats.days?.[today-29+i]||0)),peak=Math.max(1,...counts),sum=counts.reduce((x,y)=>x+y,0)
 const seconds=now-stats.last,delta=seconds<3600?Math.floor(seconds/60)+'m':seconds<86400?Math.floor(seconds/3600)+'h':Math.floor(seconds/86400)+'d'
 const last=stats.last?absoluteStamp(stats.last,false):'—'
 const caption=tr816('Letzter Artikel','Last article')+' · '+last+' · '+sum+tr816(' in 30 Tagen',' in 30 days')
 const points=counts.map((n,i)=>i*4+','+(27-24*n/peak)).join(' ')
 return '<span class="trend'+(detail?' large':'')+'" title="'+esc(caption)+'"><svg role="img" aria-label="'+esc(caption)+'" viewBox="0 0 116 30" preserveAspectRatio="none"><polygon points="0,29 '+points+' 116,29" fill="currentColor" opacity=".1"/><polyline points="'+points+'" fill="none" stroke="currentColor" stroke-width="1.4" vector-effect="non-scaling-stroke"/>'+counts.map((n,i)=>'<rect x="'+(4*i-2)+'" width="4" height="30" fill="transparent"><title>'+new Date((today-29+i)*86400000).toISOString().slice(0,10)+' UTC · '+n+'</title></rect>').join('')+'</svg><small>'+(detail?esc(caption):(stats.last?delta:'—')+' · '+sum+'/30d')+'</small></span>'
}
function loadTrends(){
 const nodes=Array.from(dialog.querySelectorAll('[data-history]'))
 if(!nodes.length)return
 request('activity').then(stats=>nodes.forEach(node=>{if(node.isConnected)node.innerHTML=trend(stats[node.dataset.history],node.hasAttribute('data-detail'))})).catch(()=>{})
}
