'use strict'
const {readFileSync}=require('node:fs')
function parse(version) {
 // Historical 0.3.0.N builds were previews. Never promote them as stable.
 const match=/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:\.([1-9]\d*)|-(dev|beta)\.([1-9]\d*))?$/.exec(version)
 if(!match||version.startsWith('0.3.0.')) return null
 const [,major,minor,patch,update,channel,sequence]=match
 return {channel:channel||'stable',parts:[major,minor,patch,update||sequence||'0'].map(BigInt)}
}

// Compare within one channel. A base stable release has update number zero.
function assertNewer(version,tags) {
 const next=parse(version)
 if(!next) throw Error('Invalid release version')
 for(const tag of tags){
  if(!tag.startsWith('v')) continue
  const previous=parse(tag.slice(1))
  if(!previous||previous.channel!==next.channel) continue
  const i=next.parts.findIndex((value,i)=>value!==previous.parts[i])
  if(i<0||next.parts[i]<previous.parts[i]) throw Error('Release must be newer than '+tag)
 }
}

function plan(version, requested) {
 const parsed=parse(version)
 if(!parsed) throw Error('Expected X.Y.Z, X.Y.Z.N, X.Y.Z-beta.N or X.Y.Z-dev.N. Historical 0.3.0.N previews are reserved.')
 const source=parsed.channel
 const channel=requested||source
 if(channel==='demo' && source==='dev') version=version.replace('-dev.','-demo.')
 else if(channel!==source) throw Error('Channel does not match VERSION')
 const publish=['stable','beta'].includes(channel)
 const image=publish?'ghcr.io/eichhorn/rssparrow':'rssparrow'
 const aliases=channel==='stable'?['stable','latest']:[channel]
 return {version,channel,image,aliases,publish}
}
module.exports=plan
module.exports.assertNewer=assertNewer
if(require.main===module){
 const p=plan(readFileSync('VERSION','utf8').trim(),process.argv[2])
 if(process.argv[3]==='publish'){
  if(!p.publish) throw Error('Local build only')
  assertNewer(p.version,readFileSync(0,'utf8').split(/\r?\n/))
 }
 console.log(p.version)
}
