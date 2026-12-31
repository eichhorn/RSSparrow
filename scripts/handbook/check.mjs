import {readFileSync,readdirSync} from 'node:fs'
import {strict as assert} from 'node:assert'
import {marked} from 'marked'

const dir = process.argv[2]
let count=0
for(const file of readdirSync(dir).filter(name=>name.endsWith('.html'))){
  const source = file==='index.html'?'install.md':file.replace('.html','.md')
  const expected = []
  marked.walkTokens(marked.lexer(readFileSync('docs/'+source,'utf8')), token=>{
    if(token.type==='code') expected.push(token.text+'\n')
  })
  const html = readFileSync(dir+'/'+file,'utf8')
  const blocks = [...html.matchAll(/<pre><code>([\s\S]*?)<\/code><\/pre>/g)]
  const actual = blocks.map(([,text])=>text.replace(/<[^>]+>/g,'').replaceAll('&lt;','<').replaceAll('&gt;','>').replaceAll('&amp;','&'))
  assert.deepEqual(actual,expected,file)
  assert.equal(html.split('class="toolbar"').length-1,expected.length)
  count+=blocks.length
}
assert.ok(count>0)
console.log('Verified '+count+' code blocks against their Markdown sources.')
