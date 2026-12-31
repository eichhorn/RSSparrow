'use strict'
// Preserve punctuation and spacing. Bound work for long or unrelated excerpts.
function editionDiff(before,after){
 const tokens=s=>s.match(/[\p{L}\p{M}\p{N}_]+|\s+|./gu)||[]
 const a=tokens(before),b=tokens(after),runs=[]
 function add(kind,text){
  if(!text)return
  if(runs.at(-1)?.kind===kind)runs.at(-1).text+=text
  else runs.push({kind,text})
 }
 let start=0,x=a.length,y=b.length
 while(start<x&&start<y&&a[start]===b[start])start++
 while(x>start&&y>start&&a[x-1]===b[y-1]){x--;y--}
 add('',a.slice(0,start).join(''))
 const n=x-start,m=y-start
 if(!n||!m||n*m>1000000||n+m>12000){
  add('del',a.slice(start,x).join(''))
  add('ins',b.slice(start,y).join(''))
 }else{
  const w=m+1,lcs=new Uint16Array((n+1)*w)
  for(let i=n-1;i>=0;i--)for(let j=m-1;j>=0;j--){
   const k=i*w+j
   lcs[k]=a[start+i]===b[start+j]?1+lcs[k+w+1]:Math.max(lcs[k+w],lcs[k+1])
  }
  let i=0,j=0
  while(i<n||j<m){
   if(i<n&&j<m&&a[start+i]===b[start+j]){add('',a[start+i++]);j++}
   else if(j===m||i<n&&lcs[(i+1)*w+j]>=lcs[i*w+j+1])add('del',a[start+i++])
   else add('ins',b[start+j++])
  }
 }
 add('',a.slice(x).join(''))
 return runs
}
function editionMarkup(left,right){
 return editionDiff(left,right).map(({kind,text})=>kind?'<'+kind+'>'+esc(text)+'</'+kind+'>':esc(text)).join('')
}
async function showVersions(a){
 const tr=tr816
 modal(tr('Artikelverlauf','Article history'),'<div id="versions18" aria-live="polite">…</div>')
 dialog.classList.add('wide')
 const root=$('#versions18')
 try{
  const {items}=await request('articles/'+a.id+'/versions')
  if(!root.isConnected||!dialog.open)return
  const last=items.length-1
  if(last<1){root.textContent=tr('Keine frühere Fassung verfügbar.','No earlier version available.');return}
  const seen=items.findIndex(v=>v.edition===a.opened_edition)
  let from=seen>=0&&seen<last?seen:last-1,to=last,mode='diff'
  const options=items.map((v,i)=>'<option value="'+i+'">v'+v.edition+' · '+(v.stamp?esc(absoluteStamp(v.stamp,false)):tr('Erste Fassung','Initial version'))+(i===last?tr(' · Aktuell',' · Current'):'')+'</option>').join('')
  root.innerHTML='<div class="editionPick">'+['from','to'].map((k,i)=>'<label>'+[tr('Von','From'),tr('Bis','To')][i]+'<select id="edition_'+k+'">'+options+'</select></label>').join('')+'</div>'+
   '<div class="editionTabs"><button data-mode="before">'+tr('Vorher','Before')+'</button><button data-mode="diff">'+tr('Änderungen','Changes')+'</button><button data-mode="after">'+tr('Nachher','After')+'</button></div>'+
   '<div class="editionInfo"></div><h3></h3><div class="editionText"></div>'
  const older=$('#edition_from'),newer=$('#edition_to')
  function render(){
   const l=items[from],r=items[to]
   older.value=from;newer.value=to
   for(const opt of older.options)opt.disabled=opt.index>=to
   for(const opt of newer.options)opt.disabled=opt.index<=from
   for(const btn of root.querySelectorAll('button'))btn.setAttribute('aria-pressed',btn.dataset.mode===mode)
   const markup=k=>mode==='diff'?editionMarkup(l[k],r[k]):esc((mode==='before'?l:r)[k])
   root.querySelector('h3').innerHTML=markup('title')
   root.querySelector('.editionText').innerHTML=markup('content')
   root.querySelector('.editionInfo').textContent=[tr('Feedtext','Feed text'),items.length+tr(' Fassungen',' versions'),
    from===seen&&to===last?tr('Seit dem letzten Öffnen','Since last opened'):'',
    l.title===r.title&&l.content===r.content?tr('Identischer Text','Identical text'):'',
    mode==='diff'?tr('+ Ergänzt · − Entfernt','+ Added · − Removed'):''].filter(Boolean).join(' · ')
  }
  older.onchange=()=>{from=older.selectedIndex;render()}
  newer.onchange=()=>{to=newer.selectedIndex;render()}
  root.querySelectorAll('button').forEach(btn=>btn.onclick=()=>{mode=btn.dataset.mode;render()})
  render()
 }catch(err){root.textContent=err.message}
}
Object.assign(english,{'Artikelverlauf':'Article history','Änderungen und Aufbewahrung':'Changes and retention'})
async function versionPage(feedID){
 const tr=tr816
 settingsFrame('versions','<div class="settingsStack" id="versionSettings">…</div>')
 const root=$('#versionSettings')
 try{
  const cfg=await request('versions')
  if(!root.isConnected)return
  const num=(id,label,v,max)=>'<label class="settingRow">'+label+'<input type="number" id="'+id+'" min="1" max="'+max+'" required value="'+v+'"></label>'
  root.innerHTML='<form id="versionDefaults">'+toggleField('keepEditions',tr('Artikelverlauf speichern','Save article history'),cfg.enabled)+
   toggleField('ignoreSpacing',tr('Leerraumänderungen ignorieren','Ignore whitespace changes'),cfg.spacing)+
   toggleField('reopenEdition',tr('Bei Änderungen als ungelesen markieren','Mark updated articles as unread'),cfg.reopen)+
   num('historyDays',tr('Aufbewahrung in Tagen','Retention in days'),cfg.days,365)+num('historyLimit',tr('Frühere Fassungen pro Artikel','Past versions per article'),cfg.limit,30)+
   note(tr('Nur Feedtext und Titel. Kürzere Fristen entfernen ältere Fassungen dauerhaft.','Feed text and title only. Shorter limits permanently remove older versions.'))+
   actionBar('<button class="selected">'+t('Speichern')+'</button>')+'</form><h3>'+tr('Pro Feed','Per feed')+'</h3>'+
   note(tr('Die Auswahl wird sofort gespeichert. Aus deaktiviert neue Fassungen und erneutes Markieren für diesen Feed.','Changes save immediately. Off stops recording new versions and marking updates unread for this feed.'))+
   '<label class="settingRow">Feed<select id="editionFeed">'+active().map(f=>'<option value="'+Number(f.key)+'">'+esc(f.name)+'</option>').join('')+'</select></label>'+
   '<label class="settingRow">'+tr('Verlauf','History')+'<select id="editionMode"><option value="default">'+tr('Kontostandard','Account default')+'</option><option value="on">'+tr('Ein','On')+'</option><option value="off">'+tr('Aus','Off')+'</option></select></label>'
  switches()
  const feed=$('#editionFeed'),mode=$('#editionMode'),overrides=cfg.overrides||{}
  if(feedID)feed.value=feedID
  feed.onchange=()=>{mode.value=overrides[feed.value]==null?'default':overrides[feed.value]?'on':'off';mode.disabled=!feed.value}
  feed.onchange()
  mode.onchange=async()=>{
   const key=feed.value,val=mode.value
   mode.disabled=feed.disabled=true
   try{
    await request('feeds/'+key+'/versions','PUT',{mode:val})
    overrides[key]=val==='default'?null:val==='on'
    if(root.isConnected)feedback(tr('Gespeichert','Saved'))
   }catch(err){if(root.isConnected)feedback(err.message,true)}
   finally{feed.disabled=false;feed.onchange()}
  }
  $('#versionDefaults').onsubmit=async e=>{
   e.preventDefault()
   try{
    await request('versions','PUT',{enabled:$('#keepEditions').checked,spacing:$('#ignoreSpacing').checked,reopen:$('#reopenEdition').checked,days:+$('#historyDays').value,limit:+$('#historyLimit').value})
    if(root.isConnected)feedback(tr('Gespeichert','Saved'))
   }catch(err){if(root.isConnected)feedback(err.message,true)}
  }
 }catch(err){root.textContent=err.message}
}
