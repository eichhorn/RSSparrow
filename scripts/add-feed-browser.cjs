'use strict'
const assert = require('node:assert/strict')

// Exercise both entry points on the empty disposable reader account.
// Neither picking a recommendation nor selecting a repository subscribes it.
module.exports = async function checkFeedPicker(page) {
 const initial = page.viewportSize()
 const searches = []
 const match = '**/api/v1/releases/search'
 const mock = async route => {
  const request = route.request()
  searches.push([request.method(), request.postDataJSON()])
  await route.fulfill({ json: [{ path: 'example/RSSparrow', stars: 14 }] })
 }
 await page.route(match, mock)
 try {
  await page.click('footer [data-do=add]')
  assert.ok(await page.isVisible('#editFeed'))
  await page.click('[data-feed-source=discover]')
  assert.ok(await page.isHidden('#editFeed'))
  assert.ok(await page.locator('.feedTopics').evaluate(group => {
    const [first, second] = group.querySelectorAll('button')
    return first.offsetTop === second.offsetTop && first.offsetWidth < group.clientWidth / 2
  }), 'Interest buttons should wrap as compact chips')
  await page.click('[data-topic=security]')
  const first = page.locator('#sites48 [data-domain]').first()
  assert.equal(await first.getAttribute('data-domain'), 'krebsonsecurity.com')
  await page.click('[data-topic=security]')
  await page.fill('#query48', 'krebsonsecurity')
  await page.click('#sites48 button[aria-label]')
  assert.equal(await page.locator('#sites48 button').count(), 0)
  await page.click('#reset59')
  await page.click('#sites48 [data-domain="krebsonsecurity.com"]')
  assert.equal(await page.inputValue('#url'), 'https://krebsonsecurity.com/feed/')
  assert.equal(await page.inputValue('#feedName'), 'Krebs on Security')
  await page.click('[data-feed-source=releases]')
  assert.equal(await page.inputValue('#releaseProvider'), 'github')
  await page.fill('#releaseQuery', 'RSSparrow')
  assert.equal(searches.length, 0)
  await page.click('#releaseSearch button[type=submit]')
  await page.waitForSelector('[data-repository]')
  assert.deepEqual(searches, [['POST', {provider:'github',query:'RSSparrow'}]])
  for (const width of [390,320]) {
   await page.setViewportSize({width,height:700})
   for (const mode of ['discover','releases']) {
    await page.click('[data-feed-source='+mode+']')
    assert.ok(await page.locator('.manager').evaluate(el=>el.scrollWidth<=el.clientWidth+1), 'source picker overflows at '+width)
   }
  }
  await page.setViewportSize(initial)
  await page.click('[data-repository]')
  assert.equal(await page.inputValue('#url'), 'https://github.com/example/RSSparrow/releases.atom')
  assert.equal(await page.inputValue('#feedName'), 'example/RSSparrow')
  assert.ok(await page.isVisible('#artFile'))
  await page.fill('#feedName', 'My releases')
  await page.fill('#newGroup','Projects')
  await page.click('[data-feed-source=releases]')
  await page.selectOption('#releaseProvider','gitlab')
  await page.fill('#releaseQuery', 'org/team/product')
  await page.press('#releaseQuery','Enter')
  assert.equal(await page.inputValue('#url'), 'https://gitlab.com/org/team/product/-/tags?format=atom')
  assert.equal(await page.inputValue('#feedName'), 'My releases')
  assert.equal(await page.inputValue('#newGroup'), 'Projects')
  assert.equal(searches.length,1)
  await page.click('#editFeed [data-action=cancel]')
  assert.equal(await page.locator('dialog[open]').count(),0)
  assert.equal(await page.locator('nav .children button').count(),0)
 } finally {
  await page.setViewportSize(initial)
  await page.unroute(match,mock)
 }
}
