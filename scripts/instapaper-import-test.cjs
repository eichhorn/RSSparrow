'use strict'
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')

// Exercise the real projections. The virtual source must survive the page
// join without becoming an editable, draggable subscription or favicon URL.
const nodes = new Map()
const noop = () => {}
function element(name) {
 if (!nodes.has(name)) nodes.set(name, {dataset:{},style:{setProperty:noop},classList:{toggle:noop},setAttribute:noop,querySelector:element})
 return nodes.get(name)
}
const scope = vm.createContext({
 URL, structuredClone, window:{}, defaults:{closed:[]},
 document:{querySelector:element,querySelectorAll:()=>[],addEventListener:noop,documentElement:element('html')},
 tr816:(_,en)=>en, esc:s=>s, healthNotifications:noop, copyOrder:noop,
 styleReader:noop, layout:noop, activeTheme:()=> 'light', drawSearches:noop, drawAlerts17:noop,
 highlightResults:noop, excerpt:()=>true, refresh70:noop, watchPreviews:noop,
 positionIndicator:()=>'', stampHTML:()=>'', accessBadge:()=>'', priorityBadge22:()=>'', quick70:()=>'', copyBar:()=>'', copyMore:()=>''
})
const run = code => vm.runInContext(code,scope)
for (const name of ['interface','catalog','organize','app','reader']) {
 const source = fs.readFileSync(path.join(__dirname,'../internal/web/static',name+'.js'),'utf8')
 run(name==='reader' ? source.slice(0,source.indexOf('function modal(')) : source)
}
run(`
 me={instance:{title:'RSSparrow'}}
 state.lang='en'
 filter='snoozed'
 prepare({groups:[],revision:1,snoozed:1,items:[{id:7,name:'Instapaper',url:'',groups:[],is_virtual:true,paused:true,unread:0,stars:0}]})
 appendPage({items:[{id:88,feed:7,title:'Saved story',summary:'Preview',later:true}]})
 visible=[0]
 draw()
`)
assert.equal(run('active().length'),0)
assert.equal(run('member(book.items[0],loose)'),false)
assert.match(element('nav').innerHTML,/Read later/)
assert.doesNotMatch(element('nav').innerHTML,/Instapaper|data-filter="f7"/)
assert.match(element('#rows').innerHTML,/Instapaper.*Saved story/)
assert.doesNotMatch(element('#rows').innerHTML,/favicon|\.invalid/)
console.log('Instapaper projection and subscription separation passed')
