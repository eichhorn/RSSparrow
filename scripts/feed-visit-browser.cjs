'use strict'
// Render the bundled reader against two local feeds. The fixture retains read
// articles only for IDs explicitly sent with a visit request.
const {chromium}=require('playwright-core')
const assert=require('node:assert/strict')
const path=require('node:path')
const root=path.join(__dirname,'../internal/web/static')

function fixture(){
 const lists=[],articles=[]
 const add=(id,feed,title,is_read=false)=>articles.unshift({id,feed,title,is_read,starred:false,summary:'News',published:1700000000+id})
 add(1,13,'Previously read',true)
 add(2,13,'Second')
 add(3,13,'First')
 add(4,24,'Other feed')
 function respond(url,method,body){
  const endpoint=url.pathname.slice('/api/v1/'.length),q=url.searchParams
  if(endpoint==='articles'||endpoint==='articles/visit'){
   const feed=q.get('feed'),view=q.get('view')
   lists.push({endpoint,method,feed,view,folder:q.get('folder'),body})
   const keep=endpoint==='articles/visit'?body.keep:[]
   return {items:articles.filter(a=>(!feed||a.feed===Number(feed))&&(view!=='unread'||!a.is_read||keep.includes(a.id)))}
  }
  if(/^articles\/\d+$/.test(endpoint)){
   const article=articles.find(a=>a.id===Number(endpoint.split('/')[1]))
   if(method==='PATCH')article.is_read=body.is_read
   return article
  }
  const feed=(id,name)=>({id,name,url:'https://example.org/'+id,groups:['News'],stars:0,
   unread:articles.filter(a=>a.feed===id&&!a.is_read).length})
  const responses={
   catalog:{items:[feed(13,'Daily'),feed(24,'Weekly')],groups:['News'],revision:1},
   me:{id:41,instance:{title:'RSSparrow'},preferences:{lang:'en',thumbs:false,autoRead:true}},
   public:{title:'RSSparrow',local:true},searches:{items:[],unread:[]}
  }
  return responses[endpoint]||{}
 }
 return {add,respond,lists}
}

async function run(){
 const browser=await chromium.launch(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{channel:'chrome'})
 try{
  const page=await browser.newPage({viewport:{width:1440,height:1000},serviceWorkers:'block'})
  page.setDefaultTimeout(4500)
  const errors=[],{add,respond,lists}=fixture()
  page.on('pageerror',err=>errors.push(err.message))
  await page.route('**/*',async route=>{
   const request=route.request(),url=new URL(request.url())
   if(url.origin!=='https://reader.example.org')return route.abort()
   if(url.pathname.startsWith('/api/v1/'))
    return route.fulfill({json:respond(url,request.method(),request.postData()?request.postDataJSON():undefined)})
   const filename=url.pathname==='/'?'index.html':path.basename(url.pathname)
   if(!/^[a-z0-9.-]+\.(js|css|html|json|webmanifest|svg)$/.test(filename))return route.abort()
   return route.fulfill({path:path.join(root,filename)})
  })
  const nav=id=>page.locator('nav [data-filter="'+id+'"]')
  const row=title=>page.locator('#rows .row').filter({hasText:title})
  const titles=()=>page.locator('#rows .row b').allTextContents()
  const visit=async id=>{
   await nav(id).click()
   await page.locator('nav .selected[data-filter="'+id+'"]').waitFor()
  }
  const read=async title=>{
   await row(title).click()
   await page.locator('#rows .row.read').filter({hasText:title}).waitFor()
  }
  const fresh={endpoint:'articles',method:'GET',feed:'13',view:'unread',folder:null,body:undefined}
  await page.goto('https://reader.example.org/')
  await visit('f13')
  await page.locator('#rows .row.selected:not(.read)').waitFor()
  assert.deepEqual(lists.at(-1),fresh)
  assert.deepEqual(await titles(),['First','Second'])
  await read('First')
  assert.deepEqual(await titles(),['First','Second'])

  // Reopening the same sidebar item refreshes this visit, including new rows.
  add(5,13,'Just in')
  await nav('f13').click()
  await row('Just in').waitFor()
  assert.deepEqual(lists.at(-1),{...fresh,endpoint:'articles/visit',method:'POST',body:{keep:[3,2]}})
  assert.deepEqual(await titles(),['Just in','First','Second'])
  assert.equal(await page.locator('#rows .row.read b').textContent(),'First')
  await visit('f24')
  assert.deepEqual(await titles(),['Other feed'])
  await visit('f13')
  assert.deepEqual(lists.at(-1),fresh)
  assert.deepEqual(await titles(),['Just in','Second'])
  await read('Second')
  await read('Just in')
  assert.equal(await page.locator('#rows .row.read').count(),2)
  await visit('f24')
  await visit('f13')
  const empty=page.locator('#rows').getByText('No unread articles',{exact:true})
  await empty.waitFor()
  assert.deepEqual(await titles(),[])
  await page.getByRole('button',{name:'Show all articles',exact:true}).click()
  await page.locator('#rows .row.selected').waitFor()
  assert.deepEqual(await titles(),['Just in','First','Second','Previously read'])
  await nav('f13').press('Shift+F10')
  await page.getByRole('menuitem',{name:'Show unread only',exact:true}).click()
  await empty.waitFor()
  assert.deepEqual(lists.at(-1),fresh)

  const all=['Just in','Other feed','First','Second','Previously read']
  await visit('gNews')
  assert.equal(lists.at(-1).folder,'News')
  assert.deepEqual(await titles(),all)
  await visit('Alle Artikel')
  assert.equal(lists.at(-1).folder,null)
  assert.deepEqual(await titles(),all)
  assert.deepEqual(errors,[])
  console.log('Feed visit retention, revisit, empty state, history, folder and all articles passed')
 }finally{await browser.close()}
}
run().catch(err=>{console.error(err);process.exitCode=1})
