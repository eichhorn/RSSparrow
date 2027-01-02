'use strict'
const assert=require('node:assert/strict')

// Exercise the real account preferences, including refresh and background alerts.
module.exports=async function sidebarViews(page){
 const views=[
  ['hideStarred','nav [data-filter="Favoriten"]'],
  ['hideReadLater','nav [data-filter="snoozed"]'],
  ['hideArchive','nav [data-filter="archive"]'],
  ['hideNotifications','nav #ruleInbox']
 ]
 const all='nav [data-filter="Alle Artikel"].selected'
 const choose=async([key,selector],hide)=>{
  const toggle=page.locator('[data-opt="'+key+'"]')
  assert.equal(await toggle.isChecked(),hide)
  const stored=page.waitForResponse(r=>r.request().method()==='PATCH'&&r.url().endsWith('/me')&&
   r.request().postDataJSON()[key]===hide)
  await toggle.click()
  assert.ok((await stored).ok())
  await page.waitForSelector(selector,{state:hide?'detached':'attached'})
 }
 await page.click('dialog h2 [data-do=dismiss]')
 for(const [,selector] of views)assert.equal(await page.locator(selector).count(),1)
 await page.click(views[0][1])
 await page.waitForSelector(views[0][1]+'.selected')
 const settings=async()=>{
  await page.click('footer [data-do=profile]')
  await page.click('[data-tab=reading]')
 }
 await settings()
 await choose(views[0],true)
 await page.waitForSelector(all,{state:'attached'})
 for(const view of views.slice(1))await choose(view,true)
 await page.reload()
 await page.waitForSelector(all)
 await page.evaluate(()=>checkAlerts17())
 for(const [,selector] of views)assert.equal(await page.locator(selector).count(),0)
 assert.ok(await page.isVisible('nav [data-filter="Ungelesen"]'))
 await settings()
 for(const view of views)await choose(view,false)
}
