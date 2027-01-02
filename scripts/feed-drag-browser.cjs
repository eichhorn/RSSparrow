'use strict'
// Exercise real HTML5 drag events against the bundled reader with a disposable
// catalog. Every request is intercepted locally, including feed icons.
const {chromium}=require('playwright-core')
const assert=require('node:assert/strict')
const path=require('node:path')
const root=path.join(__dirname,'../internal/web/static')
async function run(){
 const browser=await chromium.launch(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{channel:'chrome'})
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
  const folders=()=>page.locator('nav .folder').evaluateAll(rows=>rows.map(row=>row.dataset.dropFolder))
  const children=id=>page.locator('nav .children[data-drop-folder="'+id+'"]')
  const feed=(id,key=13)=>children(id).locator('[data-filter=f'+key+']')
  const order=id=>children(id).locator('button').evaluateAll(rows=>rows.map(row=>Number(row.dataset.filter.slice(1))))
  const saveAfter=async action=>{
   const saved=page.waitForResponse(r=>r.url().endsWith('/api/v1/me')&&r.request().method()==='PATCH'&&r.ok())
   await action()
   await saved
  }
  const loose='Ohne Ordner'
  await page.goto('https://reader.example.org/')
  await feed('gA').waitFor()
  assert.equal(await page.locator('nav .children [draggable=true]').count(),2)
  assert.equal(await page.locator('nav .folder [draggable=true]').count(),3)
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

  // Alphabetical by default. Remember separate positions for the same
  // subscription in multiple folders, without sending membership changes.
  fail=false
  item.groups=['A','B']
  catalog.items.push({...item,id:24,name:'Zebra'},{...item,id:18,name:'Apple'})
  const priorMoves=moves.length
  await page.reload()
  await feed('gA',24).waitFor()
  assert.deepEqual(await order('gA'),[18,13,24])
  await saveAfter(()=>feed('gA',24).dragTo(feed('gA',18),{targetPosition:{x:24,y:4}}))
  assert.deepEqual(me.preferences.feedOrder.gA,[24,18,13])
  await page.reload()
  await feed('gA',24).waitFor()
  assert.deepEqual(await order('gA'),[24,18,13])
  assert.deepEqual(await order('gB'),[18,13,24])
  const box=await feed('gA',18).boundingBox()
  await saveAfter(()=>feed('gA',24).dragTo(feed('gA',18),{targetPosition:{x:24,y:box.height-4}}))
  assert.deepEqual(await order('gA'),[18,24,13])
  await feed('gA',24).press('Shift+F10')
  await saveAfter(()=>page.getByRole('menuitem',{name:'Move up',exact:true}).click())
  assert.deepEqual(await order('gA'),[24,18,13])

  // Folder moves preserve expansion, feed ordering and catalog memberships.
  assert.deepEqual(await folders(),['gA','gB','gC'])
  await saveAfter(()=>folder('gC').dragTo(folder('gA'),{targetPosition:{x:24,y:4}}))
  assert.deepEqual(me.preferences.folderOrder,['gC','gA','gB'])
  await page.reload()
  await feed('gA',24).waitFor()
  assert.deepEqual(await folders(),['gC','gA','gB'])
  const row=await folder('gA').boundingBox()
  await saveAfter(()=>folder('gC').dragTo(folder('gA'),{targetPosition:{x:24,y:row.height-4}}))
  assert.deepEqual(await folders(),['gA','gC','gB'])
  await folder('gC').press('Shift+F10')
  await saveAfter(()=>page.getByRole('menuitem',{name:'Move down',exact:true}).click())
  assert.deepEqual(await folders(),['gA','gB','gC'])
  await saveAfter(()=>folder('gA').dragTo(feed('gB',24)))
  assert.deepEqual(await folders(),['gB','gA','gC'])
  await folder('gA').press('Shift+F10')
  await saveAfter(()=>page.getByRole('menuitem',{name:'Sort folders alphabetically'}).click())
  assert.deepEqual(await folders(),['gA','gB','gC'])
  assert.equal(me.preferences.folderOrder,undefined)
  assert.deepEqual(await order('gA'),[24,18,13])
  assert.deepEqual(await order('gB'),[18,13,24])
  await folder('gA').press('Shift+F10')
  await saveAfter(()=>page.getByRole('menuitem',{name:'Sort feeds alphabetically'}).click())
  assert.deepEqual(await order('gA'),[18,13,24])
  assert.equal(me.preferences.feedOrder.gA,undefined)
  assert.equal(moves.length,priorMoves)
  assert.equal(await page.locator('.feedBefore,.feedAfter,.feedOrigin').count(),0)
  assert.deepEqual(errors,[])
  console.log('Sidebar drag order, membership, unfiling, reload, keyboard reset and failure handling passed')
 }finally{await browser.close()}
}
run().catch(err=>{console.error(err);process.exitCode=1})
