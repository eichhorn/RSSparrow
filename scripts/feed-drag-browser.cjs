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
  const me={id:41,instance:{title:'RSSparrow'},preferences:{lang:'en',closed:['gC']}}
  let fail=false
  await page.route('**/*',async route=>{
   const request=route.request()
   const url=new URL(request.url())
   if(url.origin!=='https://reader.example.org')return route.abort()
   if(!url.pathname.startsWith('/api/v1/')){
    const filename=url.pathname==='/'?'index.html':path.basename(url.pathname)
    if(!/^[a-z0-9.-]+\.(js|css|html|json|webmanifest|svg)$/.test(filename))return route.abort()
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
   const responses={catalog,me,public:{title:'RSSparrow',local:true},articles:{items:[]},searches:{items:[],unread:[]}}
   return route.fulfill({json:responses[endpoint]||{}})
  })
  const folder=id=>page.locator('nav .folder [data-filter="'+id+'"]')
  const feed=id=>page.locator('nav .children[data-drop-folder="'+id+'"] [data-filter=f13]')
  const loose='Ohne Ordner'
  await page.goto('https://reader.example.org/')
  await feed('gA').waitFor()
  assert.equal(await page.locator('nav [draggable=true]').count(),2)
  assert.equal(await page.locator('nav [data-filter=f23]').count(),0)
  await feed('gA').dragTo(folder('gA'))
  assert.equal(moves.length,0)
  await feed('gA').dragTo(folder('gC'))
  await feed('gC').waitFor()
  assert.deepEqual(moves,[{from:'A',to:'C',revision:12}])
  assert.equal(await feed('gA').count(),0)
  assert.equal(await feed('gB').count(),1)
  // The Unfiled target does not exist until the drag gesture begins.
  const source=await feed('gB').boundingBox()
  await page.mouse.move(source.x+20,source.y+15)
  await page.mouse.down()
  await page.mouse.move(source.x+40,source.y+15,{steps:5})
  const target=await page.locator('.feedUnfiled',{hasText:'Remove from all folders'}).boundingBox()
  await page.mouse.move(target.x+30,target.y+12,{steps:8})
  await page.mouse.move(target.x+30,target.y+13)
  await page.mouse.up()
  await feed(loose).waitFor()
  assert.equal(await feed('gC').count(),0)
  assert.equal(await page.locator('.feedUnfiled,.feedTarget,.feedOrigin').count(),0)
  await feed(loose).dragTo(folder('gA'))
  await feed('gA').waitFor()
  await page.reload()
  await feed('gA').waitFor()
  await feed('gA').press('Shift+F10')
  await page.getByRole('menuitem',{name:'Move to folder…'}).click()
  await page.locator('#feedDestination select').selectOption('gB')
  await page.locator('#feedDestination [type=submit]').click()
  await feed('gB').waitFor()
  fail=true
  await feed('gB').dragTo(folder('gA'))
  await page.locator('body>[role=status]',{hasText:'Could not save'}).waitFor()
  assert.equal(await feed('gB').count(),1)
  assert.equal(await feed('gA').count(),0)
  assert.deepEqual(errors,[])
  console.log('Sidebar drag, group preservation, unfiling, reload, keyboard and failure handling passed')
 }finally{await browser.close()}
}
run().catch(err=>{console.error(err);process.exitCode=1})
