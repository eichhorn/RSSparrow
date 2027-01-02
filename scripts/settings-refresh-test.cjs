const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')

// Run the model checks without Chromium or a live database.
function checkModel(){
 const read = file=>fs.readFileSync(path.join(__dirname,'../internal/web/static',file),'utf8')
 const scope = vm.createContext({t:label=>label,english:{},me:{role:'Admin'}})
 vm.runInContext(read('reader.js').split('const $=')[0]+read('settings.js'),scope)
 const evaluate = expression=>vm.runInContext(expression,scope)
 const summary = role=>{
  scope.me.role=role
  const model=evaluate('settingsModel37()')
  const ids=model.groups.flatMap(g=>Array.from(g[2]))
  const shapes=Array.from(model.owner.keys(),id=>model.pages.get(id)[3])
  assert.equal(new Set(ids).size,ids.length)
  assert.equal(new Set(shapes).size,shapes.length)
  for(const name of shapes) assert.ok(evaluate('settingsPaths37.'+name+'||paths.'+name),name)
  assert.equal(ids.at(-1),'about')
  for(const id of ['discover48','releases','brief39','tokens','radar','integrations','sharing'])assert.ok(!model.pages.has(id),id)
  assert.ok(!model.pages.has('filing'))
  assert.deepEqual(Array.from(model.children.get('reading')),['reading'])
  assert.equal(model.owner.get('sessions'),'security')
  return model
 }
 const admin=summary('Admin')
 assert.equal(evaluate('defaultSparrow'),'singing-color')
 assert.deepEqual(JSON.parse(evaluate('JSON.stringify(sparrowPresets)')),[
  ['singing','Classic Sparrow'],['pane','Pane Sparrow'],['rss','Feed Sparrow'],['classic','Retro Sparrow']
 ])
 assert.equal(read('sparrow.svg'),read('singing-color.svg'))
 assert.equal(admin.owner.size,admin.pages.size)
 assert.equal(admin.owner.get('brand'),'prefs')
 for(const id of ['access43','policy','oidc'])assert.equal(admin.owner.get(id),'policy')
 const regular=summary('User')
 for(const id of evaluate('adminTabs')){
  assert.ok(!regular.owner.has(id))
  assert.ok(!regular.terms.has(id))
  assert.throws(()=>scope.navigate60(id),/Berechtigung/)
 }
 assert.deepEqual(Array.from(regular.children.get('prefs')),['prefs'])
 assert.match(regular.terms.get('about'),/release notes versionshinweise/)
 const version=read('../../../VERSION').trim()
 const channel=require('./channel.cjs')
 scope.esc=String
 for(const lang of ['en','de']){
  scope.state={lang}
  scope.tr816=(de,en)=>lang==='en'?en:de
  const notes=scope.releaseNotes()
  if(channel(version).channel==='stable')assert.equal(notes[0].version,version,'Add the current stable release to About')
  for(const [index,note] of notes.entries()){
   if(index){
    channel.assertNewer(notes[index-1].version,['v'+note.version])
    assert.equal(new Date(note.date).toISOString().slice(0,10),note.date)
   }
   assert.ok(note.title&&[note.new,note.improved,note.fixed].some(group=>group?.length))
  }
  const markup=scope.releaseNotesHTML(notes[0].version)
  assert.ok(markup.startsWith('<details class="releaseNotes"><summary>'+(lang==='en'?'Release notes':'Versionshinweise')+'</summary>'))
  assert.equal((markup.match(/<details open>/g)||[]).length,1)
  assert.ok(markup.includes('<details open><summary>v'+notes[0].version+' · '))
  for(const label of lang==='en'?['New','Improved','Fixed']:['Neu','Verbessert','Behoben'])assert.ok(markup.includes('<h3>'+label+'</h3>'))
 }
}

// Run from the signed-in Chromium suite with the settings dialog open.
async function checkRendered(page){
 checkModel()
 const initial=page.viewportSize()
 const url='**/api/v1/admin/access'
 const events=Array.from({length:35},(_,i)=>({
  success:i%3!==0,event:i===1?'POST /api/v1/admin/users/{id}':'reader.create',
  actor:i===1?'x'.repeat(90)+'<img>':'Reader '+i,target:i,at:'2026-01-03T13:05:29Z'
 }))
 await page.route(url,r=>r.fulfill({json:{events,pending:[],days:90,local:true,invites:false,verify:false}}))
 try{
  for(const width of [1380,730,390,320]){
   await page.setViewportSize({width,height:730})
   const choose=id=>width>720?page.click('[data-tab='+id+']'):page.selectOption('.mobileSettings',id)
   await choose('about')
   const aligned=await page.locator('.settingsContent').evaluate(host=>{
    const left=selector=>host.querySelector(selector).getBoundingClientRect().left
    const edge=left('h2')
    const aligned=['.projectTitle strong','.projectInfo p','.projectInfo dt','.projectLinks a','.releaseNotes','.credits']
    const version=host.querySelector('.projectTitle span').getBoundingClientRect()
    const title=host.querySelector('.projectTitle strong').getBoundingClientRect()
    return host.scrollWidth<=host.clientWidth+1&&aligned.every(s=>Math.abs(left(s)-edge)<1)&&
     (version.top<title.bottom||Math.abs(version.left-edge)<1)
   })
   assert.ok(aligned,'About left alignment at '+width)
   const notes=page.locator('.releaseNotes')
   assert.equal(await notes.evaluate(el=>el.open),false)
   await notes.locator(':scope > summary').press('Enter')
   const releases=notes.locator('details')
   if(await page.textContent('.projectTitle .releaseBadge')==='stable'){
    assert.ok(await releases.first().locator('li').first().isVisible())
    assert.ok((await releases.first().locator('summary').textContent()).startsWith(await page.textContent('.projectTitle span')))
   }
   await releases.nth(1).locator('summary').click()
   assert.ok(await releases.nth(1).locator('li').first().isVisible())
   assert.ok(await page.locator('.settingsContent').evaluate(host=>host.scrollWidth<=host.clientWidth+1),'Release notes at '+width)
   await notes.locator(':scope > summary').press('Space')
   assert.equal(await notes.evaluate(el=>el.open),false)
   await choose('personal')
   const ends=await page.locator('#myProfile div.settingRow span:last-child').evaluateAll(nodes=>nodes.map(n=>n.getBoundingClientRect().right))
   assert.ok(ends.length>=3&&Math.max(...ends)-Math.min(...ends)<1,'profile alignment at '+width)
   await choose('blocker73')
   await page.click('[data-level="2"]')
   const problems=await page.locator('#ad74').evaluate(host=>{
    const issues=[]
    const slider=host.querySelector('input[type=range]').getBoundingClientRect()
    for(const [index,button] of [...host.querySelectorAll('[data-level]')].entries()){
     const box=button.getBoundingClientRect()
     const text=document.createRange()
     text.selectNodeContents(button)
     if(text.getClientRects().length!==1||button.scrollWidth>button.clientWidth+1)issues.push('wrapping label '+index)
     if(box.top<slider.bottom-1)issues.push('label beside slider')
     const thumb=slider.left+13+index*(slider.width-26)/3
     if(Math.abs(box.left+box.width/2-thumb)>1)issues.push('misaligned label '+index)
    }
    return issues
   })
   assert.deepEqual(problems,[],'slider at '+width+'px: '+problems)
   if(width>720){
    await page.fill('#filter37','audit')
    await page.press('#filter37','Enter')
   }else{
    await choose('policy')
    await page.click('[data-subpage=access43]')
   }
   await page.waitForSelector('#events43 li')
   assert.equal(await page.locator('#events43 li').count(),events.length)
   const audit=await page.locator('#events43').evaluate(list=>{
    const rects=[...list.children].map(el=>el.getBoundingClientRect())
    return !list.querySelector('img')&&list.scrollWidth<=list.clientWidth+1&&rects.every((box,i)=>box.width>190&&(!i||box.top>=rects[i-1].bottom-1))
   })
   assert.ok(audit,'stacked audit rows at '+width+'px')
   await page.fill('#filter43','admin/users')
   assert.equal(await page.locator('#events43 li').count(),1)
   await page.fill('#filter43','no-matching-event')
   assert.ok(await page.locator('#empty43').isVisible())
  }
 }finally{
  await page.unroute(url)
  await page.setViewportSize(initial)
 }
}
module.exports=checkRendered
if(require.main===module){
 checkModel()
 console.log('Settings navigation, unique icons, role checks, nested pages and release notes passed')
}
