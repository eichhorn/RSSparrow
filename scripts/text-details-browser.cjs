'use strict'
const assert=require('node:assert/strict')

// Continue with the mobile full-text fixture from browser.cjs.
module.exports=async function textDetails(page,articleFixture){
 const details=page.getByRole('menuitem',{name:'Full-text details…'})
 const panel=page.getByRole('dialog',{name:'Full-text details'})
 const open=async()=>{
  assert.equal(await page.locator('#reader .fetchState,#reader [data-cleanup],#reader [data-fresh]').count(),0)
  await page.click('#articleMenu')
  await details.click()
  await panel.waitFor()
  assert.ok(await panel.evaluate(el=>el.scrollWidth<=el.clientWidth+1))
 }
 await open()
 assert.match(await panel.textContent(),/Page elements filtered · 2/)
 assert.equal(await panel.locator('[data-fresh]').count(),0)

 // Keep the menu open while the replacement article arrives.
 let release
 const pending=new Promise(resolve=>{release=resolve})
 await page.route('**/api/v1/articles/812/fulltext?cleanup=off',async r=>{
  await pending
  await r.fulfill({json:{cleanup:'labels',removed:0,html:'<p>Advertisement</p>'}})
 })
 await panel.locator('[data-cleanup]').click()
 await page.waitForSelector('#reader .copy[aria-busy]')
 await page.click('#articleMenu')
 assert.equal(await details.isVisible(),false)
 release()
 await page.waitForSelector('.fullArticle p:text("Advertisement")')
 await details.waitFor()
 assert.ok(await page.locator('#readerPopup button:first-child').evaluate(button=>button===document.activeElement))
 await details.click()
 assert.match(await panel.textContent(),/Cleanup off/)

 const cached=Math.floor(Date.now()/1000)-60
 await page.route('**/api/v1/articles/812/fulltext',r=>r.fulfill({json:{...articleFixture,cached}}),{times:1})
 await panel.locator('[data-cleanup]').click()
 await page.waitForSelector('.fullArticle figcaption')
 await open()
 assert.ok((await panel.textContent()).includes('Preloaded · '+await page.evaluate(ts=>absoluteStamp(ts,false),cached)))
 await panel.locator('[data-fresh]').click()
 await page.waitForSelector('.fullArticle figcaption')
 await open()
 assert.equal(await panel.locator('[data-fresh]').count(),0)
 await page.keyboard.press('Escape')
 await page.click('main header [data-do=content]')
 await page.click('#articleMenu')
 assert.equal(await details.isVisible(),false)
 await page.keyboard.press('Escape')
}
