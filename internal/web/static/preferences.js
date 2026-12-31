Object.assign(english,{'Mailversand':'Mail delivery','Server und Absender':'Server and sender','Akzentfarbe':'Accent color','Auto':'Auto'})
const systemTheme=matchMedia('(prefers-color-scheme: dark)')
const activeTheme=()=>state.theme==='auto'?(systemTheme.matches?'dark':'light'):state.theme
const accents={blue:['Blau','Blue'],orange:['Orange','Orange'],green:['Grün','Green'],purple:['Violett','Purple'],red:['Rot','Red'],graphite:['Graphit','Graphite']}
function accentField(){return '<label class="settingRow">'+t('Akzentfarbe')+'<select id="accent">'+Object.entries(accents).map(([v,n])=>'<option value="'+v+'" '+(state.accent===v?'selected':'')+'>'+tr816(...n)+'</option>').join('')+'</select></label>'}
function publicTheme308(){
 document.documentElement.dataset.theme=systemTheme.matches?'dark':'light'
 delete document.documentElement.dataset.accent
}
publicTheme308()
systemTheme.addEventListener('change',()=>{if(!me)publicTheme308();else if(state.theme==='auto'){root.dataset.theme=activeTheme();applyBrand()}})
function switches(){dialog.querySelectorAll('label input[type=checkbox]:not(.manager input)').forEach(el=>el.setAttribute('role','switch'))}
