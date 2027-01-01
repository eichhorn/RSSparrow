'use strict'

// Suggestions are bundled with the reader. No request goes to a source until
// the user confirms the normal subscription form.
const feedTopics=[
 ['news','Nachrichten','News','news nachrichten',[
  ['tagesschau','www.tagesschau.de/xml/rss2/'],
  ['DER SPIEGEL · Schlagzeilen','www.spiegel.de/schlagzeilen/index.rss'],
  ['BBC News','feeds.bbci.co.uk/news/rss.xml']]],
 ['politics','Politik','Politics','politik politics',[
  ['ZEIT Politik','newsfeed.zeit.de/politik/index'],
  ['DER SPIEGEL · Politik','www.spiegel.de/politik/index.rss'],
  ['Politico Europe','www.politico.eu/feed/']]],
 ['technology','Technik','Technology','technik technology hardware software linux apple',[
  ['heise online','www.heise.de/rss/heise-atom.xml'],
  ['Golem.de','rss.golem.de/rss.php?feed=RSS2.0'],
  ['Ars Technica','feeds.arstechnica.com/arstechnica/index']]],
 ['security','IT-Sicherheit','IT security','security sicherheit cybersecurity cve',[
  ['Krebs on Security','krebsonsecurity.com/feed/'],
  ['BleepingComputer','www.bleepingcomputer.com/feed/'],
  ['SecurityWeek','www.securityweek.com/feed/']]],
 ['science','Wissenschaft','Science','wissenschaft science research forschung',[
  ['ScienceDaily','www.sciencedaily.com/rss/all.xml'],
  ['Nature','www.nature.com/nature.rss']]],
 ['space','Raumfahrt','Space','space nasa raumfahrt weltraum astronomie astronomy',[
  ['NASA','www.nasa.gov/feed/'],
  ['ESA','www.esa.int/rssfeed/Science_Exploration/Human_and_Robotic_Exploration']]],
 ['biology','Biologie','Biology','biologie biology nature natur tiere wildlife',[
  ['ScienceDaily · Biology','www.sciencedaily.com/rss/plants_animals/biology.xml'],
  ['PLOS Biology','journals.plos.org/plosbiology/feed/atom']]],
 ['engineering','Entwicklung','Engineering','development engineering code github web docker programming',[
  ['GitHub Blog','github.blog/feed/'],
  ['Go Blog','go.dev/blog/feed.atom'],
  ['Cloudflare Blog','blog.cloudflare.com/rss/']]],
 ['opensource','Open Source','Open source','opensource homelab linux home assistant kubernetes',[
  ['Home Assistant','www.home-assistant.io/atom.xml'],
  ['Kubernetes','kubernetes.io/feed.xml']]],
 ['ai','KI','AI','ai ki llm machine learning',[
  ['Hugging Face','huggingface.co/blog/feed.xml'],
  ['OpenAI','openai.com/news/rss.xml']]],
 ['environment','Umwelt','Environment','klima environment climate birds vögel',[
  ['Carbon Brief','www.carbonbrief.org/feed/'],
  ['Mongabay','news.mongabay.com/feed/']]],
 ['positive','Gute Nachrichten','Good news','good positive',[
  ['Positive News','www.positive.news/feed/'],
  ['Good News Network','www.goodnewsnetwork.org/feed/']]]
]
const topicWords=text=>new Set(text.toLowerCase().split(/[^\p{L}\d]+/u).filter(Boolean))
// Accept shorthand only for interactive input. OPML URLs remain strict.
// A query or path can itself contain a URL, so inspect only the prefix.
function feedInputAddress(value){
 const raw=value.trim()
 if(/[\x00-\x20\\]/.test(raw))return ''
 const explicit=/^https?:\/\//i.test(raw)
 const rest=raw.replace(/^(?:https?:)?\/\//i,'')
 const host=rest.split(/[/?#]/,1)[0]
 if(!host||host.includes('@')||host.endsWith(':')||(!explicit&&!host.includes('.')))return ''
 const url=address(explicit?raw:'https://'+rest)
 if(!url||url.length>2000||new URL(url).port)return ''
 return url
}
function feedSearchQuery(value){
 const url=feedInputAddress(value)
 return url?new URL(url).hostname.replace(/^www\./,''):value.trim().toLowerCase()
}
function selectedFeedTopics(value){
 const words=topicWords(value||'')
 return new Set(feedTopics.filter(([id,,,terms])=>words.has(id)||terms.split(' ').some(x=>words.has(x))).map(([id])=>id))
}
function rankFeedTopics(chosen,profile,topics=feedTopics){
 const words=topicWords(profile)
 const score=([id,,,terms])=>Number(chosen.has(id))*100+terms.split(' ').filter(term=>words.has(term)).length
 return topics.slice().sort((a,b)=>score(b)-score(a))
}
function bindFeedSources(form,cancel){
 const l=tr816
 form.insertAdjacentHTML('beforebegin',
  '<section class="feedSources" role="group" aria-label="'+l('Quelle auswählen','Choose a source')+'">'+
  '<button type="button" aria-controls="editFeed" data-feed-source="url" aria-pressed="true">URL</button>'+
  '<button type="button" aria-controls="feedDiscover" data-feed-source="discover" aria-pressed="false">'+l('Entdecken','Discover')+'</button>'+
  '<button type="button" aria-controls="feedReleases" data-feed-source="releases" aria-pressed="false">Release Watch</button></section>'+
  '<section class="feedPicker" id="feedDiscover" hidden>'+
  '<input type="search" id="query48" aria-label="'+l('Quellen suchen','Find sources')+'" placeholder="'+l('Thema, Name oder Domain','Topic, title or domain')+'">'+
  '<p>'+l('Wähle deine Interessen, um passende Vorschläge nach oben zu holen.','Pick interests to move matching suggestions to the top.')+'</p>'+
  '<section class="feedTopics" role="group" aria-label="'+l('Interessen','Interests')+'"></section>'+
  '<button type="button" id="reset59" hidden></button><section id="sites48"></section></section>'+
  '<section class="feedPicker" id="feedReleases" hidden>'+
  '<form id="releaseSearch"><select id="releaseProvider" aria-label="'+l('Anbieter','Provider')+'"><option value="github">GitHub</option><option value="gitlab">GitLab</option></select>'+
  '<input id="releaseQuery" type="search" required maxlength="250" autocapitalize="none" autocomplete="off" spellcheck="false" aria-label="'+l('Öffentliches Repository','Public repository')+'" placeholder="'+l('Name oder owner/repo','Name or owner/repo')+'">'+
  '<button type="submit" class="selected">'+l('Suchen','Search')+'</button></form>'+
  '<p id="releaseHint"></p><section id="releaseResults" aria-live="polite"></section></section>'+
  '<button type="button" class="feedPickerCancel" hidden>'+t('Abbrechen')+'</button>')
 const manager=form.closest('.manager'),toolbar=manager.querySelector('.feedSources')
 const discover=manager.querySelector('#feedDiscover'),releases=manager.querySelector('#feedReleases')
 const back=manager.querySelector('.feedPickerCancel'),url=form.querySelector('#url'),name=form.querySelector('#feedName')
 const modes={url:form,discover,releases}
 function show(mode){
  for(const [key,pane] of Object.entries(modes))pane.hidden=mode!==key
  for(const b of toolbar.children)b.setAttribute('aria-pressed',String(b.dataset.feedSource===mode))
  back.hidden=mode==='url'
  problem('')
 }
 let suggestion=''
 function review(address,label){
  url.value=address
  form.querySelector('#feedChoices').replaceChildren()
  if(!name.value.trim()||name.value===suggestion)name.value=label
  suggestion=label
  show('url')
  name.focus()
  name.select()
 }
 for(const b of toolbar.children)b.onclick=()=>show(b.dataset.feedSource)
 back.onclick=cancel
 bindDiscover(discover,review)
 bindReleases(releases,review)
}

function bindDiscover(root,review){
 const l=tr816,input=root.querySelector('#query48'),sites=root.querySelector('#sites48')
 const chips=root.querySelector('.feedTopics'),restore=root.querySelector('#reset59')
 const subscriptions=active()
 const domain=raw=>{try{return new URL(raw).hostname.replace(/^www\./,'')}catch{return ''}}
 const owned=new Set(subscriptions.map(x=>x.url))
 const profile=subscriptions.map(f=>[f.name,...f.groups.map(id=>book.groups.find(g=>g.id===id)?.name)].join(' ')).join(' ')
 const chosen=selectedFeedTopics(state.interests),hidden=new Set(state.hiddenSites||[])
 for(const [id,de,en] of feedTopics){
  const chip=document.createElement('button')
  chip.type='button'
  chip.dataset.topic=id
  chip.textContent=l(de,en)
  chip.setAttribute('aria-pressed',String(chosen.has(id)))
  chip.onclick=()=>{
   if(chosen.has(id))chosen.delete(id)
   else chosen.add(id)
   chip.setAttribute('aria-pressed',String(chosen.has(id)))
   state.interests=[...chosen].join(' ')
   save()
   render()
  }
  chips.append(chip)
 }
 function render(){
  const q=feedSearchQuery(input.value)
  sites.replaceChildren()
  restore.hidden=!hidden.size
  restore.textContent=l('Ausgeblendete wiederherstellen','Restore hidden')+' ('+hidden.size+')'
  for(const [,de,en,terms,sources] of rankFeedTopics(chosen,profile)){
   const section=document.createElement('section'),heading=document.createElement('h3')
   heading.textContent=l(de,en)
   section.append(heading)
   for(const [title,raw] of sources){
    const address='https://'+raw,host=domain(address)
    if(hidden.has(host)||owned.has(address)||![title,host,de,en,terms].some(value=>value.toLowerCase().includes(q)))continue
    const row=document.createElement('section'),pick=document.createElement('button'),detail=document.createElement('small'),hide=document.createElement('button')
    row.className='feedSourceRow'
    pick.type=hide.type='button'
    pick.dataset.domain=host
    pick.textContent=title
    detail.textContent=host
    pick.append(detail)
    pick.onclick=()=>review(address,title)
    hide.textContent='×'
    hide.setAttribute('aria-label',l('Ausblenden','Hide')+' '+title)
    hide.onclick=()=>{hidden.add(host);state.hiddenSites=[...hidden];save();render();restore.focus()}
    row.append(pick,hide)
    section.append(row)
   }
   if(section.childElementCount>1)sites.append(section)
  }
  if(!sites.childElementCount)sites.textContent=l('Keine weiteren Vorschläge','No more suggestions')
 }
 input.oninput=render
 restore.onclick=()=>{hidden.clear();state.hiddenSites=[];save();render();input.focus()}
 render()
}

function releaseAddress(provider,raw){
 const github=provider==='github'
 if(!github&&provider!=='gitlab')return null
 const base=github?'https://github.com/':'https://gitlab.com/'
 const suffix=github?'/releases.atom':'/-/tags?format=atom'
 let path=raw.trim()
 const absolute=path.toLowerCase().startsWith(base)
 if(absolute)path=path.slice(base.length)
 path=path.replace(/\/$/,'')
 if(absolute&&path.split('/').length>2){
  if(path.endsWith(suffix))path=path.slice(0,-suffix.length)
  else path=path.replace(github?/\/releases$/:/\/-\/(tags|releases)$/,'')
 }
 path=path.replace(/\.git$/i,'')
 if(path.length>250||!/^([a-z0-9_][a-z0-9_.-]*\/)+[a-z0-9_][a-z0-9_.-]*$/i.test(path))return null
 if(github&&path.split('/').length!==2)return null
 return {path,url:base+path+suffix}
}
function bindReleases(root,review){
 const l=tr816,form=root.querySelector('#releaseSearch'),provider=root.querySelector('#releaseProvider')
 const input=root.querySelector('#releaseQuery'),submit=form.querySelector('button'),results=root.querySelector('#releaseResults')
 const providerNames={github:'GitHub',gitlab:'GitLab'}
 const owned=new Set(active().map(f=>f.url))
 let sequence=0
 function reset(){
  sequence++
  results.replaceChildren()
  submit.disabled=false
  const github=provider.value==='github'
  root.querySelector('#releaseHint').textContent=(github?l('GitHub liefert Releases.','GitHub tracks releases.'):l('GitLab liefert alle Tags, auch ohne Release.','GitLab tracks all tags, including those without a release.'))+' '+
   l('Die Suche sendet nur den eingegebenen Namen an ','Search sends only the name you enter to ')+providerNames[provider.value]+'. '+
   l('Mit owner/repo direkt zur Vorschau.','Enter owner/repo to skip search.')
 }
 function result(repo,stars){
  const pick=document.createElement('button'),label=document.createElement('strong'),meta=document.createElement('small')
  pick.type='button'
  pick.dataset.repository=repo.path
  pick.disabled=owned.has(repo.url)
  label.textContent=repo.path
  const stat=Number.isSafeInteger(stars)?'★ '+stars.toLocaleString(state.lang)+' · ':''
  meta.textContent=pick.disabled?t('Bereits abonniert'):stat+l('Prüfen','Review')+' ›'
  pick.append(label,meta)
  pick.onclick=()=>review(repo.url,repo.path)
  results.append(pick)
 }
 form.onsubmit=async e=>{
  e.preventDefault()
  const key=provider.value,q=input.value.trim(),direct=releaseAddress(key,q)
  reset()
  if(direct){
   if(owned.has(direct.url))return result(direct)
   return review(direct.url,direct.path)
  }
  if(!/^[\p{L}\d._-][\p{L}\d._ -]{0,79}$/u.test(q)){
   results.textContent=l('Gib einen Namen, owner/repo oder die passende Projekt-URL ein.','Enter a name, owner/repo or a matching project URL.')
   return
  }
  const current=sequence
  submit.disabled=true
  results.textContent=l('Suche läuft …','Searching …')
  try{
   const matches=await request('releases/search','POST',{provider:key,query:q})
   if(!root.isConnected||current!==sequence)return
   results.replaceChildren()
   for(const item of matches){
    const repo=releaseAddress(key,item.path)
    if(repo)result(repo,item.stars)
   }
   if(!results.childElementCount)results.textContent=l('Keine öffentlichen Projekte gefunden.','No public projects found.')
  }catch{
   if(root.isConnected&&current===sequence)results.textContent=l('Suche gerade nicht verfügbar. Versuche es später erneut oder nutze owner/repo.','Search is unavailable. Try again later or enter owner/repo directly.')
  }finally{if(current===sequence)submit.disabled=false}
 }
 input.oninput=provider.onchange=reset
 reset()
}
