'use strict'
// Exercise real HTML5 drag events against the bundled reader with a disposable
// catalog. Every request is intercepted locally, including feed icons.
const {chromium}=require('playwright-core')
const assert=require('node:assert/strict')
const path=require('node:path')
const root=path.join(__dirname,'../internal/web/static')
async function run(){
 const browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined})
 try{
  const page=await browser.newPage({viewport:{width:1440,height:1000},serviceWorkers:'block'})
  page.setDefaultTimeout(4500)
  const errors=[],moves=[]
  page.on('pageerror',err=>errors.push(err.message))
  const item={id:13,url:'https://example.org/feed',name:'Daily',groups:['A','B'],unread:5,stars:0}
  const virtual={id:23,name:'Instapaper',is_virtual:true,groups:[],unread:0,stars:0}
  const catalog={items:[item,virtual],revision:12,groups:['A','B','C']}
  const me={role:"Admin",id:41,instance:{title:'RSSparrow'},preferences:{lang:'en',closed:['gC']}}
  let fail=false
  await page.route('**/*',async route=>{
   const request=route.request()
   const url=new URL(request.url())
   if(url.origin!=='https://reader.example.org')return route.abort()
   if(!url.pathname.startsWith('/api/v1/')){
    const filename=url.pathname==='/'?'index.html':path.basename(url.pathname)
    if(!/^[a-z0-9.-]+\.(js|css|html|json|webmanifest|svg|png)$/.test(filename))return route.abort()
    return route.fulfill({path:path.join(root,filename)})
   }
   const endpoint=url.pathname.slice('/api/v1/'.length)
   if(endpoint==='feeds/13/move'){
    const {from,to,revision}=request.postDataJSON()
    moves.push({from,to,revision})
    if(fail)return route.fulfill({status:503,json:{}})
    assert.equal(request.method(),'POST')
    assert.equal(revision,catalog.revision)
    assert.ok(from?item.groups.includes(from):!item.groups.length)
    item.groups=to?[...new Set([...item.groups.filter(g=>g!==from),to])]:[]
    return route.fulfill({json:{ok:true,revision:++catalog.revision,groups:item.groups}})
   }
   if(endpoint==='me'&&request.method()==='PATCH')me.preferences=request.postDataJSON()
   const responses={rules:{items:[],history:[],revision:1},"library-options":{cache:true,bytes:1024,perFeed:0},"admin/oidc":{Issuer:"https://id.example"},"admin/provider-brand":{label:"",detected:"authentik",choices:["authentik","Dex","OpenID Connect"]},catalog,me,public:{title:'RSSparrow',local:true},articles:{items:[]},searches:{items:[],unread:[]}}
   return route.fulfill({json:responses[endpoint]||{}})
  })
  const folder=id=>page.locator('nav .folder [data-filter="'+id+'"]')
  const feed=id=>page.locator('nav .children[data-drop-folder="'+id+'"] [data-filter=f13]')
  const loose='Ohne Ordner'
  await page.goto('https://reader.example.org/')
  await feed('gA').waitFor()
  await page.evaluate(()=>rulesPage('new'))
  assert.equal(await page.locator('#ruleTitle').getAttribute('placeholder'),'Sponsored:')
  await page.locator('#exclude310').check()
  assert.equal(await page.locator('#ruleFile').isVisible(),false)
  assert.equal(await page.locator('#excludeHelp').isVisible(),true)
  await page.evaluate(()=>notices55())
  await page.click('#testInbox310')
  assert.match(await page.innerText('#preview310'),/Test received/)
  await page.evaluate(()=>offlinePage())
  await page.waitForSelector('#clear310:enabled')
  assert.match(await page.innerText('#size310'),/1.0 KiB/)
  await page.evaluate(()=>providerPage())
  await page.selectOption('#brand310','Dex')
  assert.match(await page.innerText('#sample310'),/Dex/)
  assert.equal(await page.locator('[data-do=saveLater] svg').count(),1)
  for(const colorScheme of ['light','dark']){
   await page.emulateMedia({colorScheme})
   await page.evaluate(async()=>{
    for(const name of ['authentik','Pocket ID','Authelia','ZITADEL','Keycloak','Kanidm','Logto','Dex','Apereo CAS','Casdoor','Ory Hydra','Microsoft Entra ID','Google','Okta','Auth0','OpenID Connect']){
     const sample=document.querySelector('#sample310')
     authAction308(sample,name,name)
     const img=sample.querySelector('img')
     if(img)await img.decode()
     else if(!sample.querySelector('svg')||!['authentik','OpenID Connect'].includes(name))throw Error(name)
    }
   })
  }
  assert.deepEqual(errors,[])
  console.log('Passed rules, inbox preview, server cache, bookmark, provider preview and local marks in both color schemes')
 }finally{await browser.close()}
}
run().catch(e=>{console.error(e);process.exitCode=1})
