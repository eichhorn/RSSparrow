'use strict'
const assert = require('node:assert/strict')

// Exercise both entry points on the empty disposable reader account.
// Neither picking a recommendation nor selecting a repository subscribes it.
module.exports = async function checkFeedPicker(page) {
 const initial = page.viewportSize()
 const searches = []
 const submissions = []
 const catalog = '**/api/v1/catalog'
 const mockCatalog = async route => {
  const request = route.request()
  if(request.method()!=='PATCH')return route.continue()
  submissions.push(request.postDataJSON().items.map(item=>item.url))
  return route.fulfill({status:422,json:{error:'choose_feed',choices:[
   {url:'https://example.org/feed',title:'News',count:10},
   {url:'https://example.org/atom',title:'Atom',count:4}
  ]}})
 }
 const match = '**/api/v1/releases/search'
 const mock = async route => {
  const request = route.request()
  searches.push([request.method(), request.postDataJSON()])
  await route.fulfill({ json: [{ path: 'example/RSSparrow', stars: 14 }] })
 }
 await page.route(match, mock)
 await page.route(catalog, mockCatalog)
 try {
  await page.click('footer [data-do=add]')
  assert.ok(await page.isVisible('#editFeed'))
  await page.fill('#url','golem.de')
  assert.equal(submissions.length,0)
  await page.press('#url','Enter')
  await page.waitForSelector('#feedChoices button')
  assert.deepEqual(submissions,[['https://golem.de/']])
  await page.fill('#url','www.golem.de/news')
  assert.equal(await page.locator('#feedChoices button').count(),0)
  await page.click('#editFeed [type=submit]')
  await page.waitForSelector('#feedChoices button')
  assert.deepEqual(submissions,[['https://golem.de/'],['https://www.golem.de/news']])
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
  for(const [input,title,expected] of [
   ['tagesschau.de','tagesschau','https://www.tagesschau.de/xml/rss2/'],
   ['spiegel.de','DER SPIEGEL · Schlagzeilen','https://www.spiegel.de/schlagzeilen/index.rss'],
   ['https://golem.de','Golem.de','https://rss.golem.de/rss.php?feed=RSS2.0'],
   ['http://heise.de','heise online','https://www.heise.de/rss/heise-atom.xml']
  ]){
   await page.fill('#query48',input)
   await page.locator('#sites48 [data-domain]').filter({hasText:title}).click()
   assert.equal(await page.inputValue('#url'),expected)
   assert.equal(await page.inputValue('#feedName'),title)
   assert.equal(submissions.length,2)
   await page.click('[data-feed-source=discover]')
  }
  await page.fill('#query48', 'https://www.golem.de/news/article.html')
  assert.ok(await page.isVisible('#sites48 [data-domain="rss.golem.de"]'))
  assert.equal(submissions.length,2)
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
  await page.unroute(catalog,mockCatalog)
 }
}
