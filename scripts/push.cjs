const assert = require('node:assert/strict')
const vm = require('node:vm')
const fs = require('node:fs')
const handlers = {}
let shown, opened, closed=false
const self = {
 navigator:{language:'de'},
 addEventListener:(name,fn)=>{handlers[name]=fn},
 registration:{showNotification:(name,opts)=>{shown={name,opts}}},
 clients:{matchAll:async()=>[],openWindow:url=>{opened=url}}
}
vm.runInNewContext(fs.readFileSync('internal/web/static/sw.js','utf8'),{self,URL})
async function run(){
 let done
 const waitUntil=p=>{done=p}
 handlers.push({waitUntil,data:'private title'})
 await done
 assert.equal(shown.name,'RSSparrow')
 assert.equal(shown.opts.body,'Neue Mitteilungen öffnen')
 handlers.notificationclick({waitUntil,notification:{close:()=>{closed=true}}})
 await done
 assert.ok(closed)
 assert.equal(opened,'/#notifications')
 console.log('Notification display and local destination passed')
}
run().catch(e=>{console.error(e);process.exitCode=1})
