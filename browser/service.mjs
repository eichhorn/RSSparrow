import { chromium } from 'playwright-core'
import { createServer } from 'node:http'
import { rmSync, chmodSync } from 'node:fs'
import { setTimeout as delay } from 'node:timers/promises'

const socket = '/ipc/browser.sock'
const sessions = new Map()
async function dispose(s) {
  clearTimeout(s.timer)
  if(sessions.get(s.key)===s)sessions.delete(s.key)
  await s.browser?.close().catch(()=>{})
}
async function start(s) {
  s.browser = await chromium.launch({executablePath:'/usr/bin/chromium', timeout:12000,
    proxy:{server:'http://gateway:3128'}, args:['--disable-quic','--disable-background-networking','--disable-extensions','--disable-sync','--disable-gpu','--proxy-bypass-list=<-loopback>']})
  // Cancel may arrive before launch resolves. The caller disposes the new
  // browser without contacting the publisher or touching a newer session.
  if(sessions.get(s.key)!==s)throw Error()
  const context = await s.browser.newContext({viewport:{width:960,height:720}, serviceWorkers:'block',acceptDownloads:false,permissions:[]})
  const page = s.page = await context.newPage()
  page.setDefaultTimeout(5000)
  context.on('page', p=>{ if(p!==page)p.close().catch(()=>{}) })
  await context.route('**/*',route=>{
    const r=route.request(), u=new URL(r.url())
    if(u.protocol!=='https:' || u.port || u.username || u.password || ['media','websocket'].includes(r.resourceType()))return route.abort()
    if(r.isNavigationRequest() && r.frame()===page.mainFrame() && u.origin!==s.origin)return route.abort()
    return route.continue()
  })
  await context.routeWebSocket('**/*', ws=>ws.close())
  await page.goto(s.url,{waitUntil:'domcontentloaded',timeout:14500})
  await delay(1200)
}
async function action({key,url,op,x,y}) {
  let s=sessions.get(key)
  if(op==='open'){
    if(s || sessions.size>=1)return {status:'busy'}
    s={key,url,origin:new URL(url).origin,steps:0}
    sessions.set(key,s)
    s.timer=setTimeout(()=>dispose(s),180000)
  }
  if(!s || s.url!==url)return {status:'expired'}
  if(op==='close'){await dispose(s);return {status:'closed'}}
  if(s.busy)return {status:'busy'}
  s.busy=true
  try {
    if(++s.steps>75)throw Error()
    if(op==='open')await start(s)
    const page=s.page
    if(op==='click')await page.mouse.click(x,y)
    if(op==='down'||op==='up'){await page.mouse.move(480,360);await page.mouse.wheel(0,op==='up'?-420:420)}
    if(op!=='open')await delay(850)
    if(new URL(page.url()).origin!==s.origin)throw Error()
    if(op==='collect'){
      const cookies=await page.context().cookies([url])
      return {status:'collected',cookies:cookies.filter(c=>!c.partitionKey && !c.httpOnly && /consent|privacy|cookie[-_]?(choice|notice|policy|yes|settings|prefs|banner|accepted)|^(cmp|cmplz|optanon|didomi|euconsent|tcf)|[_-]c[0-9]+date$/i.test(c.name) && !/session|auth|login|password|csrf|jwt|bearer|access|refresh|account|credential|secret|userid|identity|tracking|analytics/i.test(c.name)).map(({name,value,expires})=>({name,value,expires}))}
    }
    const jpeg=await page.screenshot({type:'jpeg',quality:80,timeout:5000})
    if(new URL(page.url()).origin!==s.origin)throw Error()
    return {status:'ready',image:jpeg.toString('base64')}
  } catch {await dispose(s);return {status:'unavailable'}}
  finally {s.busy=false}
}
rmSync(socket,{force:true})
createServer({requestTimeout:5000}, async(req,res)=>{
  try {
    if(req.method!=='POST'||req.url!=='/')throw Error()
    let body=''
    for await(const chunk of req){body+=chunk;if(body.length>8192)throw Error()}
    const result=await action(JSON.parse(body))
    res.end(JSON.stringify(result))
  }catch{res.writeHead(400);res.end()}
}).listen(socket,()=>chmodSync(socket,0o600))
