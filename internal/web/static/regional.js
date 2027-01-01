Object.assign(english,{'Region':'Regional','Sprache und Zeit':'Language and time'})
const formats=new Map()
function formatter(locale,options){
 const key=JSON.stringify([locale,state.zone,options])
 if(!formats.has(key)){
  if(formats.size>40)formats.clear()
  let fmt
  try{fmt=new Intl.DateTimeFormat(locale,{...options,timeZone:state.zone||undefined})}
  catch{fmt=new Intl.DateTimeFormat(locale,options)}
  formats.set(key,fmt)
 }
 return formats.get(key)
}
function absoluteStamp(unix,detail){
 const de=state.lang==='de',locale=de?'de-DE':'en-US',date=unix*1000
 const style=(!state.dateStyle||state.dateStyle==='auto')?(de?'dmy':'short'):state.dateStyle
 const numeric={year:'numeric',month:'2-digit',day:'2-digit'}
 const numberLocale={dmy:'de-DE',mdy:'en-US',iso:'sv-SE'}[style]
 const day=numberLocale?formatter(numberLocale,numeric).format(date):formatter(locale,{year:detail?'numeric':undefined,month:style==='long'&&detail?'long':'short',day:'numeric'}).format(date)
 const hourCycle=(!state.clock||state.clock==='auto')?(de?'h23':'h12'):state.clock
 let time=formatter(hourCycle==='h12'?'en-US':locale,{hour:hourCycle==='h12'?'numeric':'2-digit',minute:'2-digit',hourCycle}).format(date).replace(/\s/g,' ')
 if(hourCycle==='h12')time=time.replace(':00 ',' ')
 if(!detail)return day+', '+time
 return de?'Veröffentlicht am '+day+' um '+time+(hourCycle==='h23'?' Uhr':''):'Published on '+day+' at '+time
}
const relativeFormats={de:new Intl.RelativeTimeFormat('de'),en:new Intl.RelativeTimeFormat('en')}
function stampText(unix,detail){
 const diff=unix-Date.now()/1000,age=Math.abs(diff)
 if(state.stamp!=='relative'&&!(state.stamp==='smart'&&age<86400))return absoluteStamp(unix,detail)
 if(age<60)return tr816('gerade eben','just now')
 const [scale,unit]=age<3600?[60,'minute']:age<86400?[3600,'hour']:[86400,'day']
 return relativeFormats[state.lang].format(Math.sign(diff)*Math.floor(age/scale),unit)
}
function stampHTML(unix,detail){
 if(!Number.isFinite(new Date(unix*1000).getTime()))return '—'
 return '<time data-unix="'+Number(unix)+'" data-detail="'+Number(detail)+'" datetime="'+new Date(unix*1000).toISOString()+'" title="'+esc(absoluteStamp(unix,true))+'">'+esc(stampText(unix,detail))+'</time>'
}
function refreshTimes(){
 if(document.hidden||!['smart','relative'].includes(state.stamp))return
 document.querySelectorAll('time[data-unix]').forEach(el=>{el.textContent=stampText(+el.dataset.unix,el.dataset.detail==='1')})
}
setInterval(refreshTimes,60000)
document.addEventListener('visibilitychange',refreshTimes)
function regionalPage(){
 const tr=tr816,auto=tr('Nach Sprache','Language default')
 const device=Intl.DateTimeFormat().resolvedOptions().timeZone
 const zones=new Set(['UTC','Europe/Berlin',device,...(Intl.supportedValuesOf?.('timeZone')||[])])
 if(state.zone)zones.add(state.zone)
 function field(key,label,choices){
  return '<label class="settingRow regionalField"><span>'+label+'</span><select id="region-'+key+'" data-region="'+key+'">'+choices.map(([value,name])=>'<option value="'+esc(value)+'" '+(value===state[key]?'selected':'')+'>'+esc(name)+'</option>').join('')+'</select></label>'
 }
 const year=new Date().getFullYear()
 const sample=Math.floor(Date.now()/1000)-7200
 settingsFrame('regional',field('lang',tr('Sprache','Language'),[['de','Deutsch'],['en','English']])+
  field('dateStyle',tr('Datumsformat','Date format'),[['auto',auto],['dmy',`26.12.${year}`],['mdy',`12/26/${year}`],['iso',`${year}-12-26`],['short',tr(`26. Dez. ${year}`,`Dec 26, ${year}`)],['long',tr(`26. Dezember ${year}`,`December 26, ${year}`)]])+
  field('clock',tr('Uhrzeitformat','Time format'),[['auto',auto],['h23','14:00'],['h12','2 PM']])+
  field('zone',tr('Zeitzone','Time zone'),[['',tr('Gerät','Device')+' · '+device],...Array.from(zones).sort().map(z=>[z,z.replaceAll('_',' ')])])+
  field('stamp',tr('Zeitangaben','Timestamps'),[['absolute',tr('Absolut','Absolute')],['relative',tr('Relativ','Relative')],['smart',tr('Relativ für 24 Stunden','Relative for 24 hours')]])+
  '<section class="regionPreview" aria-live="polite"><strong>'+tr('Vorschau','Preview')+'</strong><p>'+stampHTML(sample,false)+'</p>'+stampHTML(sample,true)+'<p>'+(state.stamp==='relative'||state.stamp==='smart'?esc(absoluteStamp(sample,true)):'')+'</p></section>')
 document.querySelectorAll('[data-region]').forEach(el=>el.onchange=()=>{
  state[el.dataset.region]=el.value
  save();draw(true);regionalPage();document.getElementById(el.id).focus()
 })
}
