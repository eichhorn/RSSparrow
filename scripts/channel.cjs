'use strict'
const {readFileSync}=require('node:fs')
function plan(version, requested) {
 const match=/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-(dev|beta)\.([1-9]\d*))?$/.exec(version)
 if(!match) throw Error('Expected X.Y.Z, X.Y.Z-beta.N or X.Y.Z-dev.N')
 const source=match[4]||'stable'
 const channel=requested||source
 if(channel==='demo' && source==='dev') version=version.replace('-dev.','-demo.')
 else if(channel!==source) throw Error('Channel does not match VERSION')
 const publish=['stable','beta'].includes(channel)
 const image=publish?'ghcr.io/eichhorn/rssparrow':'rssparrow'
 const aliases=channel==='stable'?['stable','latest']:[channel]
 return {version,channel,image,aliases,publish}
}
module.exports=plan
if(require.main===module){
 const p=plan(readFileSync('VERSION','utf8').trim(),process.argv[2])
 if(process.argv[3]==='publish'&&!p.publish) throw Error('Local build only')
 console.log(p.version)
}
