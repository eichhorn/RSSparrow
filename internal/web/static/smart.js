// Explicit grammar: unknown words remain part of the topic. No network calls.
function interpret41(text){
 const raw=text.trim(),filters=[]
 if(/(?:^|\s)(?:\w[\w-]*:|NOT |AND |OR )/.test(raw))return {topic:raw,filter:''}
 const numbers='ein(?:e[rmn]?)?|one|zwei|two|drei|three|vier|four|fünf|five|sechs|six|sieben|seven|acht|eight|neun|nine|zehn|ten'
 const count=s=>/^\d+$/.test(s)?Number(s):1+Math.floor(numbers.split('|').indexOf(s.toLowerCase())/2)||1
 let topic=raw.replace(/^(?:zeige? mir|finde|suche nach|show me|find)\s+/i,'').replace(/[?.!]$/,'')
 const extract=(pattern,fn)=>{topic=topic.replace(pattern,(match,...groups)=>{
  const token=fn(...groups)
  if(!token)return match
  filters.push(token);return ' '
 })}
 extract(new RegExp('\\b(?:(?:aus|in|von|within|from|over|during)\\s+)?(?:(?:den|der|dem|the)\\s+)?(?:letzte[nrms]?|vergangene[nrms]?|past|last)\\s+(?:(\\d{1,4}|'+numbers+')\\s+)?(stunden?|hours?|tage[nrs]?|days?|wochen?|weeks?|monate[nrs]?|months?)\\b','gi'),(n,unit)=>{
  const num=n?count(n):1
  const days=/^m/i.test(unit)?num*30:num
  return days>0&&days<=10000?'after:now-'+days+(/^(st|h)/i.test(unit)?'h':/^w/i.test(unit)?'w':'d'):''
 })
 extract(/\b(?:unter|under|less than|maximal|at most)\s+([1-9]\d{0,2})\s+min(?:uten|utes)?\b(?:\s+(?:Lesezeit|read))?/gi,(n,offset,s)=>'reading-time:' + (/^(maximal|at most)/i.test(s.slice(offset))?'<=':'<')+n)
 extract(/\b(?:nur\s+|only\s+)?(ungelesen\w*|unread|gelesen\w*|read|markierte[nrms]?|starred|favoriten)\b/gi,x=>'is:'+(/^(un)/i.test(x)?'unread':/^(ge|read)/i.test(x)?'read':'starred'))
 extract(/\b(?:mit (?:Bild|Bildern)|with images?)\b/gi,()=> 'has:image')
 extract(/\b(?:aus (?:dem )?|from (?:the )?|in (?:the |dem )?)?(Feed|Ordner|folder|label)\s+["„]([^"“”\\]+)["“”]/gi,(field,name)=>(field.toLowerCase()==='ordner'?'folder':field.toLowerCase())+':'+JSON.stringify(name))
 extract(/(?:,\s*)?\b(?:(?:aber|but)\s+)?(?:ohne|kein(?:e|en)?|without|excluding|exclude|not)\s+(?:"([^"\\]+)"|([\p{L}\d._-]+))/giu,(phrase,word,offset,s)=>{
  if(offset>0&&s[offset]!==","&&!/[\s,]/.test(s[offset-1]))return ''
  const term=phrase||word
  return /^beta(?:-?(?:version(?:en|s)?|releases?))?$/i.test(term)?'NOT (beta OR betaversion OR betaversionen)':'NOT '+JSON.stringify(term)
 })
 topic=topic.trim().replace(/^(?:alle |all )?(?:artikel|beiträge|articles|stories|posts)\b(?:\s+(?:über|zu|zum thema|on|about)\b)?/i,'').replace(/[, ]+$/,'').replace(/\s+/g,' ').trim()
 return {topic:topic||(!filters.length?raw:''),filter:[...new Set(filters)].join(' ')}
}
