const assert=require('node:assert/strict')
const fs=require('node:fs')
const vm=require('node:vm')
const context={english:{}}
vm.runInNewContext(fs.readFileSync('internal/web/static/versions.js','utf8'),context)
const pairs=[['','a'],['a',''],['abc','abc'],['a\nb','a b'],['Stadt Köln.','Stadt Berlin!'],['🦉 123','🐧 456'],['a '.repeat(4000),'b '.repeat(4000)]]
for(const [before,after] of pairs){
 const runs=context.editionDiff(before,after)
 for(const [skip,expected] of [['ins',before],['del',after]])
  assert.equal(runs.filter(r=>r.kind!==skip).map(r=>r.text).join(''),expected)
}
assert.equal(context.editionDiff('one two three','one four three').map(r=>r.kind).join(','),',del,ins,')
