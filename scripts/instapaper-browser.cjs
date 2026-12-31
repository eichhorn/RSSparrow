'use strict'
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const { chromium } = require('playwright-core')

// Standalone responsive check. No signed-in session or HTTP server is needed.
async function test(){
 const file=name=>path.join(__dirname,'../internal/web/static',name)
 const browser=await chromium.launch(process.env.TEST_CHROME?{executablePath:process.env.TEST_CHROME}:{channel:'chrome'})
 try{
  const page=await browser.newPage({offline:true})
  const errors=[]
  page.on('pageerror',err=>errors.push(err.message))
  page.setDefaultTimeout(4500)
  await page.setContent('<!DOCTYPE html><html data-theme="light"><body><dialog class="settings"><h2>Settings</h2>'+
   '<div class="settingsGrid"><div class="settingsNav"></div><div class="settingsContent">'+
   '<h2>Reading</h2><section id="instapaper" tabindex="-1"></section></div></div></dialog></body></html>')
  for(const name of ['style','live','add-feed','settings-refresh'])await page.addStyleTag({path:file(name+'.css')})
  const reader=fs.readFileSync(file('reader.js'),'utf8')
  await page.addScriptTag({content:reader.slice(0,reader.indexOf('function draw('))})
  await page.addScriptTag({content:`
   const me={},state={lang:'en',zone:'Europe/Berlin'},english={},epoch=1,selection=1,calls=[]
   const tr816=(de,en)=>state.lang==='en'?en:de,canAdmin=()=>true
   const esc=s=>String(s).replaceAll('<','&lt;'),note=s=>'<p class="caption">'+esc(s)+'</p>'
   let running=false
   async function request(name,method,body){
    if(name==='instapaper/sync'&&method==='POST'){
     calls.push(body)
     running=true
     return {ok:true}
    }
    if(name!=='instapaper'||method)throw Error('Unexpected request')
    return {admin:true,configured:true,connected:true,storage:true,username:'reader@example.org',connections:1,
     callback:'https://reader.example.org/demo/api/v1/instapaper/callback',
     sync:{running,lastSuccess:'2026-07-12T08:03:00Z',lastIssue:'',linked:315,pending:4,skipped:2}}
   }
   dialog.showModal()
  `})
  for(const name of ['regional','instapaper'])await page.addScriptTag({path:file(name+'.js')})
  for(const lang of ['en','de']){
   await page.evaluate(async lang=>{state.lang=lang;await loadInstapaper(document.getElementById('instapaper'))},lang)
   for(const width of [1380,730,390,320]){
    await page.setViewportSize({width,height:760})
    const issue=await page.locator('#instapaper').evaluate(container=>{
     const checkbox=container.querySelector('#ipIncludeLocal')
     const button=container.querySelector('#ipSync')
     const details=container.querySelectorAll('details')
     details.forEach(item=>item.open=true)
     const overflow=[container.closest('.settingsContent'),container,button,...container.querySelectorAll('.ipSyncPanel,.ipSyncRow,.ipTitle,.ipInclude')]
      .some(el=>el.scrollWidth>el.clientWidth+1)
     const rect=checkbox.getBoundingClientRect()
     const clipped=rect.width<16||rect.height<16||button.getBoundingClientRect().height<30
     details.forEach(item=>item.open=false)
     return {overflow,clipped}
    })
    assert.deepEqual(issue,{overflow:false,clipped:false},lang+' at '+width)
   }
  }
  assert.equal(await page.isChecked('#ipIncludeLocal'),false)
  await page.check('#ipIncludeLocal')
  await page.click('#ipSync')
  await page.waitForSelector('#ipSync:disabled')
  await page.evaluate(()=>running=false)
  await page.waitForSelector('#ipSync:enabled')
  assert.equal(await page.isChecked('#ipIncludeLocal'),false)
  await page.click('#ipSync')
  assert.deepEqual(await page.evaluate(()=>calls),[{includeLocal:true},{}])
  assert.deepEqual(errors,[])
  console.log('Instapaper desktop and mobile layout, manual sync and one-time opt-in passed')
 }finally{await browser.close()}
}
test().catch(err=>{console.error(err);process.exitCode=1})
