const shell='rssparrow-shell-63',assets=['/library.js','/offline.html','/offline.js','/offline.css']
self.addEventListener('install',event=>event.waitUntil(caches.open(shell).then(c=>c.addAll(assets)).then(()=>self.skipWaiting())))
self.addEventListener('activate',event=>event.waitUntil(Promise.all([caches.delete('rssparrow-shell-62'),caches.delete("rssparrow-shell-56"),caches.delete('rssparrow-shell-55'),caches.delete('rssparrow-shell-54'),caches.delete('rssparrow-shell-53'),caches.delete('rssparrow-shell-34'),caches.delete('rssparrow-shell-49'),self.clients.claim()])))
self.addEventListener('fetch',event=>{
 const req=event.request,u=new URL(req.url)
 if(req.method!=='GET'||u.origin!==location.origin)return
 if(assets.includes(u.pathname))event.respondWith(caches.open(shell).then(async c=>await c.match(u.pathname)||fetch(req)))
 else if(req.mode==='navigate'&&u.pathname==='/'&&!u.search)event.respondWith(fetch(req).catch(()=>caches.open(shell).then(c=>c.match('/offline.html'))))
})

// No publisher, headline, account identifier or external URL in push messages.
self.addEventListener('push',event=>{
 const de=self.navigator.language?.startsWith('de')
 event.waitUntil(self.registration.showNotification('RSSparrow',{
  body:de?'Neue Mitteilungen öffnen':'Open new notifications',
  tag:'rssparrow-notifications',icon:'/api/v1/icon/app'
 }))
})
self.addEventListener('notificationclick',event=>{
 event.notification.close()
 event.waitUntil((async()=>{
  const windows=await self.clients.matchAll({type:'window',includeUncontrolled:true})
  const reader=windows.find(c=>new URL(c.url).pathname==='/'&&!new URL(c.url).hash)
  if(reader){
   reader.postMessage('notifications55')
   return reader.focus()
  }
  return self.clients.openWindow('/#notifications')
 })())
})
