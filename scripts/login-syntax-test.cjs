'use strict'
const fs = require('node:fs')
const { Script } = require('node:vm')
const assert = require('node:assert/strict')
const root = 'internal/web/static/'
const html = fs.readFileSync(root+'index.html','utf8')
const files = [...html.matchAll(/<script src="([^"]+\.js)"/g)].map(m=>m[1])
assert.ok(files.includes('security.js'))
for (const filename of files) {
  const script = fs.readFileSync(root+filename,'utf8')
  new Script(script,{filename})
  if (filename==='security.js') {
    for (const name of ['loginForm25','mailLogin43']) {
      assert.equal(new Script(script+'\ntypeof '+name).runInNewContext({english:{}}), 'function')
    }
  }
}
console.log('Parsed '+files.length+' reader scripts and verified login entry points')
