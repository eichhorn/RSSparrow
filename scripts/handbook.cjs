const fs=require('node:fs')
async function build(){
const out=process.argv[2]
if(!out)throw Error('Provide an output directory')
fs.mkdirSync(out,{recursive:true})
const {handbook}=await import('./handbook/highlight.mjs')
const marked=await handbook(out)
const repo='https://github.com/eichhorn/RSSparrow'
const groups={
 'Get started':{install:'Installation','first-run':'First administrator'},
 'Self-hosting':{'file-layout':'File layout',compose:'Release Compose file',traefik:'Compose & Traefik',configuration:'Configuration',browser:'Consent browser',releases:'Release channels'},
 Reading:{reader:'Reader & settings','read-later':'Instapaper'},
 Project:{architecture:'Architecture',roadmap:'Roadmap'}
}
const pages=Object.assign({},...Object.values(groups))
const href=k=>k==='install'?'index.html':k+'.html'
fs.copyFileSync('internal/web/static/singing-color.svg',out+'/logo.svg')
fs.copyFileSync('docs/handbook.css',out+'/guide.css')
fs.copyFileSync('docs/handbook.js',out+'/guide.js')
for(const [k,name] of Object.entries(pages)){
 const ids=[]
 const html=marked.parse(fs.readFileSync('docs/'+k+'.md','utf8')).replace(/href="\.\.\//g,'href="'+repo+'/blob/main/').replace(/href="([\w-]+)\.md/g,(_,key)=>'href="'+href(key)).replace(/<h([23])>(.*?)<\/h\1>/g,(_,n,t)=>{
 const id=t.toLowerCase().replace(/<[^>]*>/g,'').replace(/[^a-z0-9 ]/g,'').trim().replace(/ +/g,'-')
 if(n==='2') ids.push([id,t])
 return '<h'+n+' id="'+id+'">'+t+'</h'+n+'>'}).replace(/<table>/g,'<div class="scroll"><table>').replace(/<\/table>/g,'</table></div>')
 fs.writeFileSync(out+'/'+href(k),`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>${name} · RSSparrow Docs</title><link rel="icon" href="logo.svg"><script>
try {
 const pref=localStorage.getItem('rssparrow.docs.theme')
 if(pref==='dark'||pref==='light')document.documentElement.dataset.theme=pref
} catch {}
</script><link rel="stylesheet" href="guide.css?v=3"><script defer src="guide.js?v=3"></script><header><a href="index.html"><img src="logo.svg" alt="">RSSparrow <span>Docs</span></a><a href="https://rssparrow.app">Website ↗</a><a href="${repo}">GitHub ↗</a><button type="button" class="theme" aria-label="Dark mode" aria-pressed="false" title="Dark mode">
<svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
<path class="moon" d="M21 13A9 9 0 0 1 11 3a9 9 0 1 0 10 10Z"/>
<g class="sun"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5"/></g>
</svg></button></header><main><nav><input type="search" aria-label="Filter guides" placeholder="Find a guide…">${Object.entries(groups).map(([label,links])=>'<section><small>'+label+'</small>'+Object.entries(links).map(([key,title])=>'<a '+(key===k?'aria-current="page"':'')+' href="'+href(key)+'">'+title+'</a>').join('')+'</section>').join('')}</nav><article><small>Web &amp; Feed Hub · v${fs.readFileSync('VERSION','utf8').trim()}</small>${html}<footer><a href="${repo}/blob/main/docs/${k}.md">View source ↗</a><a href="#">Back to top ↑</a></footer></article><aside><small>On this page</small>${ids.map(([id,t])=>'<a href="#'+id+'">'+t+'</a>').join('')}</aside></main></html>`)
}
}
build().catch(error=>{console.error(error);process.exitCode=1})
