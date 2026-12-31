const fs=require('node:fs')
async function build(){
const out=process.argv[2]
if(!out)throw Error('Provide an output directory')
fs.mkdirSync(out,{recursive:true})
const {handbook}=await import('./handbook/highlight.mjs')
const marked=await handbook(out)
const repo='https://github.com/eichhorn/RSSparrow'
const pages={install:'Installation', 'first-run':'First administrator', reader:'Reader & settings','read-later':'Instapaper',configuration:'Configuration',releases:'Release channels',architecture:'Architecture',roadmap:'Roadmap'}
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
 fs.writeFileSync(out+'/'+href(k),`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>${name} · RSSparrow Docs</title><link rel="icon" href="logo.svg"><link rel="stylesheet" href="guide.css?v=2"><script defer src="guide.js?v=2"></script><header><a href="index.html"><img src="logo.svg" alt="">RSSparrow <span>Docs</span></a><a href="https://rssparrow.app">Website ↗</a><a href="${repo}">GitHub ↗</a></header><main><nav><input type="search" aria-label="Filter guides" placeholder="Find a guide…">${Object.entries(pages).map(([key,title],i)=>(i===0?'<small>Get started</small>':i===2?'<small>Reading</small>':i===4?'<small>Operations</small>':'')+'<a '+(key===k?'aria-current="page"':'')+' href="'+href(key)+'">'+title+'</a>').join('')}</nav><article><small>Web &amp; Feed Hub · v${fs.readFileSync('VERSION','utf8').trim()}</small>${html}<footer><a href="${repo}/blob/main/docs/${k}.md">View source ↗</a><a href="#">Back to top ↑</a></footer></article><aside><small>On this page</small>${ids.map(([id,t])=>'<a href="#'+id+'">'+t+'</a>').join('')}</aside></main></html>`)
}
}
build().catch(error=>{console.error(error);process.exitCode=1})
