const assert = require('node:assert/strict')

// Measure the rendered rows. Fitting the outer panel alone missed flex
// shrinking each field and wrapping its label into a single-letter column.
module.exports = async function checkLayout(page) {
 const initial = page.viewportSize()
 const feeds = Array.from({length: 8}, (_,i) => ({
  id: i+1, priority: 'auto', volume: 8+i, muted: false,
  name: i===2 ? 'VeryLongFeedName'.repeat(6) : 'Publisher '+(i+1)
 }))
 const priorities = '**/api/v1/priorities'
 const insights = '**/api/v1/insights*'
 await page.route(priorities,r=>r.fulfill({json:{items:feeds}}))
 await page.route(insights,r=>r.fulfill({json:{
  today:'2026-03-16', days:[{d:'2026-03-16',reads:1,posts:5,seconds:60}],
  sources:feeds.map(f=>({label:f.name,n:1,seconds:60})),
  publishedSources:[{label:'Publisher 2',n:4},{label:'Publisher 1',n:1}]
 }}))
 for(const width of [1380,730,390,320]) {
  const desktop=width>720
  await page.setViewportSize({width,height:700})
  for(const [tab,field] of Object.entries({backup:'#every30',devices:'#device24',insights:'.sources11 progress',noise:'#priority22-7'})){
   if(desktop) await page.click('[data-tab='+tab+']')
   else await page.selectOption('.mobileSettings',tab)
   await page.waitForSelector(field)
   const errors=await page.locator('.settingsContent').evaluate((panel,tab)=>{
    const issues=[]
    const rect=node=>node.getBoundingClientRect()
    if(panel.scrollWidth>panel.clientWidth+1) issues.push('horizontal overflow')
    const rows=[...panel.querySelectorAll('.settingRow,.balance36')].filter(n=>n.offsetWidth)
    if(rows.length<2)issues.push('missing rows')
    const first=rect(panel.firstElementChild)
    if(first.top<rect(panel).top || first.bottom>rect(rows[0]).top+1) issues.push('header')
    if(first.bottom>rect(panel.firstElementChild.nextElementSibling).top+1) issues.push('covered introduction')
    rows.forEach((row,i)=>{
     if(i&&rect(rows[i-1]).bottom>rect(row).top+1) issues.push('overlap '+i)
     if(row.offsetWidth<panel.clientWidth-90)issues.push('narrow row '+i)
    })
    for(const field of panel.querySelectorAll('select,input:not([type=checkbox])')){
     if(field.offsetWidth && field.offsetWidth<(field.type==='number'?70:118)) issues.push('narrow '+field.id)
    }
    for(const button of panel.querySelectorAll('button')){
     if(button.offsetWidth && button.scrollWidth>button.clientWidth+1)issues.push('button overflow')
    }
    if(tab==='insights'&&panel.querySelector('progress').offsetWidth<95) issues.push('chart')
    panel.scrollTop=panel.scrollHeight
    if(rect(panel.firstElementChild).top<rect(panel).top-1) issues.push('scrolled heading')
    return issues
   },tab)
   assert.deepEqual(errors,[],tab+' at '+width+': '+errors.join(', '))
   if(tab==='insights'){
    await page.locator('.settingsContent').evaluate(panel=>{panel.scrollTop=0})
    const bar=page.locator('.sources11 progress').first()
    const value=()=>bar.evaluate(b=>[b.value,b.max])
    const currentDay=page.locator('.calendar11 button').last()
    assert.deepEqual(await value(),[60,480])
    assert.match(await currentDay.getAttribute('aria-label'),/ · 1$/)
    await page.click('[data-series=posts]')
    assert.equal(await page.locator('.balance36').count(),2)
    assert.deepEqual(await value(),[4,5])
    assert.match(await currentDay.getAttribute('aria-label'),/ · 5$/)
    assert.equal(await page.locator('.times11 strong').first().textContent(),'5')
    assert.doesNotMatch(await page.locator('.sources11').textContent(),/ min/)
    await page.click('[data-series=reads]')
    assert.deepEqual(await value(),[60,480])
   }
  }
  await page.fill('#lookup22','absent')
  assert.equal(await page.locator('#sources22 label:visible').count(),0)
  assert.equal(await page.locator('#noSources22').evaluate(n=>getComputedStyle(n).position),'static')
  await page.fill('#lookup22','Publisher 1')
  assert.equal(await page.locator('#sources22 label:visible').count(),1)
 }
 await page.unroute(priorities)
 await page.unroute(insights)
 await page.setViewportSize(initial)
}
