// Stable positions preserve references in the reader's local article history.
const loose='Ohne Ordner'
const escapeText=value=>String(value).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&apos;'}[c]))
const clean=value=>String(value??'').replace(/[\x00-\x1f]/g,' ').trim()
function address(value){
 try{
  if(!/^https?:\/\//i.test(value.trim()))return ''
  const u=new URL(value.trim())
  if(u.username||u.password||!u.hostname)return ''
  u.hash=''
  return u.href
 }catch{return ''}
}
const active=()=>book.items.filter(r=>!r.removed&&!r.is_virtual)
const member=(item,id)=>!item.removed&&!item.is_virtual&&(id===loose?!item.groups.length:item.groups.includes(id))
const groupLabel=g=>g.localized?t(g.name):g.name
function orderedFolderIDs(hasLoose=book.items.some(f=>member(f,loose))){
 const ids=book.groups.slice().sort((a,b)=>groupLabel(a).localeCompare(groupLabel(b),state.lang)).map(g=>g.id)
 if(hasLoose)ids.push(loose)
 if(!state.folderOrder?.length)return ids
 // Preserve the saved positions, then append newly created folders in name order.
 const remaining=new Set(ids)
 return state.folderOrder.filter(id=>remaining.delete(id)).concat([...remaining])
}
function display(id){
 const group=book.groups.find(g=>g.id===id)
 return group?groupLabel(group):book.items.find(r=>r.id===id)?.name??t(id)
}
function ensureGroup(name){
 name=clean(name)
 if(!name)throw Error(t('Name fehlt'))
 let group=book.groups.find(g=>g.name===name)
 if(!group){
  group={id:'#'+(++book.serial),name}
  book.groups.push(group)
 }
 return group.id
}
function changeGroup(id,name){
 const old=book.groups.find(g=>g.id===id)
 if(!old)throw Error(t('Ordner fehlt'))
 const target=name===null?null:book.groups.find(g=>g.name===name&&g!==old)
 if(name!==null&&!target){
  old.name=name;old.localized=false
  return id
 }
 for(const r of book.items){
  r.groups=[...new Set(r.groups.map(x=>x===id?target?.id:x).filter(Boolean))]
 }
 book.groups=book.groups.filter(g=>g!==old)
 state.closed=state.closed.filter(k=>k!==id)
 return target?.id||'Alle Artikel'
}
function upsert(data,index=-1){
 const url=address(data.url)
 if(!url)throw Error(t('Bitte eine gültige Feed-URL eingeben.'))
 if(book.items.some((r,i)=>!r.removed&&r.url===url&&index!==i))throw Error(t('Diese Feed-URL ist schon abonniert.'))
 const item=index<0?{id:'@'+book.items.length}:book.items[index]
 if(item.url!==url){item.site=address(data.site)}
 Object.assign(item,{name:clean(data.name)||new URL(url).hostname,url,groups:[...new Set(data.groups)],muted:!!data.muted})
 if(index<0)book.items.push(item)
 return item
}
function updateMany(indices,action,group){
 for(const i of indices){
  const r=book.items[i]
  if(action==='unsubscribe')book.items[i]={id:r.id,key:r.key,removed:true,groups:[],name:''}
  if(action==='mute'||action==='unmute')r.muted=action==='mute'
  if(action==='move')r.groups=group?[group]:[]
 }
}
function parseOPML(xml){
 if(/<!DOCTYPE|<!ENTITY/i.test(xml))throw Error(t('Ungültige OPML-Datei.'))
 const doc=new DOMParser().parseFromString(xml,'application/xml')
 const rootNode=doc.documentElement
 const bodyNode=Array.from(rootNode.children).find(el=>el.localName==='body')
 if(rootNode.localName!=='opml'||!bodyNode||doc.getElementsByTagName('parsererror').length)throw Error(t('Ungültige OPML-Datei.'))
 const rows=new Map(),groups=new Set()
 let skipped=0,repeated=0,total=0
 function visit(parent,path,depth=0){
  if(depth>32)throw Error(t('Datei zu groß.'))
  for(const node of parent.children){
   if(node.localName!=='outline')continue
   if(++total>5000||path.length>32)throw Error(t('Datei zu groß.'))
   const attr=k=>clean(node.getAttribute(k))
   const name=attr('title')||attr('text')
   const source=attr('xmlUrl')||attr('xmlurl')||attr('xmlURL')
   if(source||/^(rss|atom|feed)$/i.test(attr('type'))){
    const url=address(source)
    if(!url){skipped++;continue}
    if(rows.has(url))repeated++
    const row=rows.get(url)||{name:name||new URL(url).hostname,url,site:address(attr('htmlUrl')),groups:[]}
    if(path.length&&!row.groups.includes(path.join(' / ')))row.groups.push(path.join(' / '))
    rows.set(url,row)
   }else if(name&&!attr('url')&&!attr('type').match(/^(link|include)$/i)){
    const nested=[...path,name]
    groups.add(nested.join(' / '))
    visit(node,nested,depth+1)
   }else if(node.children.length)visit(node,path,depth+1)
   else skipped++
  }
 }
 visit(bodyNode,[])
 if(!rows.size&&!groups.size)throw Error(t('Keine Abonnements gefunden.'))
 const known=new Set(active().map(r=>r.url))
 return {rows:[...rows.values()],groups:[...groups],skipped,repeated,existing:[...rows.keys()].filter(k=>known.has(k)).length}
}
function applyOPML(plan){
 const ids=new Map(plan.groups.map(name=>[name,ensureGroup(name)]))
 const current=new Map(active().map(r=>[r.url,r]))
 for(const row of plan.rows){
  const groups=row.groups.map(name=>ids.get(name))
  const existing=current.get(row.url)
  if(existing)existing.groups=[...new Set([...existing.groups,...groups])]
  else upsert({...row,groups})
 }
}
