function healthNames(){
 const l=tr816
 return {healthy:l('Erreichbar','Healthy'),degraded:l('Beeinträchtigt','Degraded'),inactive:l('Inaktiv','Inactive'),unavailable:l('Nicht erreichbar','Unavailable'),gone:l('Entfernt','Gone'),auth:l('Anmeldung erforderlich','Sign-in required'),paused:l('Pausiert','Paused'),pending:l('Ausstehend','Pending')}
}
function healthFilter(){
 const all=tr816('Alle Zustände','All health states')
 return '<select disabled id="healthFilter" aria-label="'+all+'"><option value="">'+all+'</option>'+Object.entries(healthNames()).map(([k,v])=>'<option value="'+k+'">'+v+'</option>').join('')+'</select>'
}
function healthSummary(m){
 if(!m)return ''
 return '<span class="healthDot '+esc(m.state)+'"></span>'+esc(healthNames()[m.state])+(m.uptime==null?'':' · '+m.uptime+'% · '+m.avg_ms+' ms · 7d')
}
function healthNotifications(items){
 if(!book)return
 const prev=new Map(book.items.map(r=>[r.key,r]))
 const alerts=[]
 for(const r of items){
  const before=prev.get(r.id)
  if(!r.health_alerts||!before?.health_alerts||r.paused||before.paused)continue
  if(r.failures>=5&&before.failures<5)alerts.push(r.name+' · '+tr816('Nicht erreichbar','Unavailable'))
  if(!r.failures&&before.failures>=5)alerts.push(r.name+' · '+tr816('Wieder erreichbar','Recovered'))
 }
 if(alerts.length)notify(alerts.join(' · '))
}
function healthChart(series,latency){
 const max=latency?Math.max(1,...series.map(p=>p.n?p.ms/p.n:0)):100
 const label=latency?tr816('Ø Abrufzeit','Avg. fetch time'):tr816('Erfolgsquote','Success rate')
 const bars=series.map(p=>{
  const value=latency?Math.round(p.ms/p.n):Math.round(p.ok*1000/p.n)/10
  const tip=new Date(p.stamp*1000).toISOString().slice(0,16).replace('T',' ')+' UTC · '+(p.n?value+(latency?' ms':'%')+' · '+p.ok+'/'+p.n:'—')
  return '<span title="'+tip+'" class="'+(!p.n?'missing':latency?'speed':p.n!==p.ok?'loss':'')+'"><i style="height:'+(p.n?Math.min(100,Math.max(5,100*value/max)):0)+'%"></i></span>'
 }).join('')
 return '<small>'+label+' · '+Math.round(max)+(latency?' ms':'%')+'</small><div class="healthBars" role="img" aria-label="'+label+'">'+bars+'</div>'
}
async function healthPanel(r,back,days=7){
 const l=tr816,path='feeds/'+r.key+'/health'
 const data=await request(path+'?days='+days)
 if(!dialog.open)return
 const f=data.feed,series=data.series
 const time=v=>v?absoluteStamp(Date.parse(v)/1000,false):'—'
 const sum=k=>series.reduce((a,p)=>a+p[k],0)
 const n=sum('n'),ok=sum('ok'),avg=n?Math.round(sum('ms')/n)+' ms':'—'
 const stat=(label,val)=>'<div><small>'+label+'</small><strong>'+esc(val??'—')+'</strong></div>'
 const field=(label,val)=>'<div class="healthRow"><span>'+label+'</span><span>'+esc(val??'—')+'</span></div>'
 const toggle=(key,label,value)=>'<label class="settingRow">'+label+'<input type="checkbox" role="switch" data-health-toggle="'+key+'" '+(value?'checked':'')+'></label>'
 const empty=l('Noch keine Messungen','No measurements yet')
 const actions={back,refresh:async()=>{await request('feeds/'+r.key+'/refresh','POST');notify(t('Abruf vorgemerkt'))},
  test:async()=>{
   const result=$('#healthResult')
   result.textContent=l('Prüfung läuft …','Testing …')
   try{
    const {measurement:m,count,ok}=await request(path,'POST')
    result.textContent=[ok?l('Erfolgreich','Success'):m.issue,m.status?'HTTP '+m.status:'',m.ms+' ms',m.kind,m.encoding,m.redirect?'↗ '+m.redirect:'',ok?count+' '+l('Artikel','articles'):''].filter(Boolean).join(' · ')
   }catch(e){result.textContent=e.message}
  },
  repair:async()=>{
   const result=$('#healthResult')
   result.textContent=l('Suche auf der Verlagsseite …','Checking the publisher website …')
   try{
    const {choices}=await request(path+'?repair=1','POST')
    if(!result.isConnected)return
    const alternatives=choices.filter(x=>x.url!==r.url)
    if(!alternatives.length){result.textContent=l('Keine Alternative gefunden.','No alternative found.');return}
    back();showFeedChoices(alternatives)
   }catch(e){result.textContent=e.message}
  }
 }
 const periods=[1,7,30,90].map(d=>{
  actions['range'+d]=()=>healthPanel(r,back,d)
  return button(d===1?'24 h':d+l(' Tage',' days'),'range'+d,d===days?'selected':'')
 }).join('')
 const info=healthNames()[f.state]
 panel(l('Feed-Diagnose','Feed health'),'<div id="health28"><div class="healthHeading">'+button('Zurück','back')+'<strong>'+esc(r.name)+'</strong><span><span class="healthDot '+esc(f.state)+'"></span>'+info+'</span></div>'+
 '<div class="tabs">'+periods+'</div><div class="healthStats">'+stat(l('Verfügbarkeit','Availability'),n?(ok*100/n).toFixed(1)+'%':'—')+stat(l('Ø Abrufzeit','Avg. fetch'),avg)+stat(l('Erfolgreich','Successful'),ok+' / '+n)+'</div>'+
 (n?healthChart(series,false)+healthChart(series,true)+'<small>'+new Date(series[0].stamp*1000).toISOString().slice(0,16).replace('T',' ')+' UTC · '+l('bis jetzt · Lücken ohne Messung','to now · gaps have no data')+'</small>':'<p>'+empty+'</p>')+
 '<div class="healthButtons">'+button(l('Feed testen','Test feed'),'test')+(f.paused?'':button(l('Jetzt abrufen','Refresh now'),'refresh'))+button(l('Alternativen suchen','Repair feed'),'repair')+'</div><p id="healthResult" aria-live="polite"></p>'+
 field(l('Letzter Abruf','Last check'),time(f.checked))+field(l('Letzter Erfolg','Last success'),time(f.last_ok))+field(l('Letzter Artikel','Last publication'),f.latest?absoluteStamp(f.latest,false):'—')+field(l('Nächster Abruf','Next check'),f.paused?'—':time(f.due))+
 field('HTTP',[f.http_status,f.error,f.latency?f.latency+' ms':''].filter(Boolean).join(' · ')||'—')+
 field(l('Weiterleitung','Redirect'),f.redirect_host)+field(l('Format','Format'),[f.feed_kind,f.feed_encoding].filter(Boolean).join(' · ')||'—')+
 field(l('Letzter Volltext','Last extraction'),f.extraction?f.extraction+' · '+time(f.extracted_at):'—')+
 field(l('Volltext-Cache','Full-text cache'),!data.cache.enabled||f.access_mode==='subscriber'?l('Aus','Off'):data.cache.ready+l(' bereit · ',' ready · ')+Math.round(data.cache.bytes/1024)+' KiB · '+data.cache.failed+l(' fehlgeschlagen',' failed'))+
 (data.cache.last?field(l('Zuletzt vorab geladen','Last preloaded'),time(data.cache.last)):'')+
 field(l('Bezahlschranke','Paywall'),f.access_mode==='all'?l('Prüfung aus','Checks off'):data.paid+' '+l('erkannt','detected'))+
 toggle('paused',l('Abrufe pausieren','Pause polling'),f.paused)+toggle('adaptive',l('Adaptives Abrufintervall','Adaptive polling'),f.adaptive)+
 '<small>'+l('Verlängert das Intervall für seltene Veröffentlichungen. Minimum','Slows down polling for infrequent sources. Minimum')+' '+Math.ceil(data.poll/60)+' min</small>'+
 toggle('alerts',l('Ausfall und Wiederherstellung im Reader melden','Notify in reader on outage and recovery'),f.health_alerts)+
 '<h3>'+l('Fehlerverlauf','Error history')+'</h3>'+(data.errors.map(e=>field(time(e.error_at),e.last_error+' · '+e.failures+'×')).join('')||'<small>'+l('Keine Fehler im Zeitraum','No errors in this period')+'</small>')+'</div>',actions)
 for(const el of dialog.querySelectorAll('[data-health-toggle]')){
  el.onchange=async()=>{
   el.disabled=true
   try{
    await request(path,'PUT',{[el.dataset.healthToggle]:el.checked})
    if(!el.isConnected)return
    if(el.dataset.healthToggle==='paused')r.paused=el.checked
    if(el.dataset.healthToggle==='alerts')r.health_alerts=el.checked
    await healthPanel(r,back,days)
   }catch(e){el.checked=!el.checked;el.disabled=false;problem(e.message)}
  }
 }
}
