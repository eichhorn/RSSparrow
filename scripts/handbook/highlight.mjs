import {createHighlighter} from 'shiki'
import {marked} from 'marked'
import {copyFileSync} from 'node:fs'
import assert from 'node:assert/strict'

const languages = {sh:'bash',shell:'bash',bash:'bash',ini:'ini',yaml:'yaml',yml:'yaml',json:'json'}
const escape = text => text.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
const dockerWords = new Set('compose version config run up ps pull logs down build stop start restart exec'.split(' '))

export async function handbook(out) {
  const fonts = new URL('./node_modules/@fontsource/jetbrains-mono/', import.meta.url)
  copyFileSync(new URL('files/jetbrains-mono-latin-400-normal.woff2',fonts),out+'/jetbrains-mono.woff2')
  copyFileSync(new URL('LICENSE',fonts),out+'/jetbrains-mono-license.txt')
  const theme = {
    name:'sparrow', type:'dark', colors:{'editor.background':'#122c46','editor.foreground':'#e3f5ff'},
    tokenColors:[
      {scope:['entity.name','support.function','support.type','keyword.other.definition.ini'],settings:{foreground:'#89d9ff'}},
      {scope:['keyword.control','keyword.operator','storage'],settings:{foreground:'#cebbff'}},
      {scope:['variable','constant.numeric','constant.language'],settings:{foreground:'#ffe291'}},
      {scope:['string'],settings:{foreground:'#98edcc'}},
      {scope:['string.unquoted.argument.shell'],settings:{foreground:'#e3f5ff'}},
      {scope:['constant.other.option'],settings:{foreground:'#ffbd8e'}},
      {scope:['comment'],settings:{foreground:'#a4bbcf'}}
    ]
  }
  const highlighter = await createHighlighter({themes:[theme],langs:[...new Set(Object.values(languages))]})
  function code({text,lang}) {
    const syntax = Object.hasOwn(languages,lang) ? languages[lang] : 'text'
    const {tokens} = highlighter.codeToTokens(text,{lang:syntax,theme:'sparrow',includeExplanation:true})
    const html = tokens.map(line=>{
      const docker = line.find(t=>t.content.trim())?.content === 'docker'
      return line.map(({content,color,explanation})=>{
        const scope = explanation?.[0]?.scopes.at(-1)?.scopeName
        if (syntax==='bash' && scope==='string.unquoted.argument.shell') {
          if (docker && dockerWords.has(content)) color='#cebbff'
          else if (content.includes('/') || content.endsWith('.yaml')) color='#98edcc'
          else if (content==='cat') color='#89d9ff'
        }
        if (syntax==='ini' && content.startsWith('=')) return '=<span style="color:#98edcc">'+escape(content.slice(1))+'</span>'
        return color && content.trim() ? '<span style="color:'+color+'">'+escape(content)+'</span>' : escape(content)
      }).join('')
    }).join('\n')
    assert.equal(tokens.map(row=>row.map(t=>t.content).join('')).join('\n'),text)
    return '<div class="snippet"><div class="toolbar"><span>'+syntax.toUpperCase()+'</span></div><pre><code>'+html+'\n</code></pre></div>\n'
  }
  marked.use({renderer:{code}})
  return marked
}
