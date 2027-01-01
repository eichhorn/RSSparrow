const theme=document.querySelector('.theme')
const root=document.documentElement
const systemTheme=matchMedia('(prefers-color-scheme: dark)')
function updateTheme(){
 const dark=root.dataset.theme?root.dataset.theme==='dark':systemTheme.matches
 theme.setAttribute('aria-pressed',String(dark))
 theme.title=dark?'Switch to light mode':'Switch to dark mode'
}
theme.onclick=()=>{
 root.dataset.theme=theme.getAttribute('aria-pressed')==='true'?'light':'dark'
 try{localStorage.setItem('rssparrow.docs.theme',root.dataset.theme)}catch{}
 updateTheme()
}
updateTheme()
systemTheme.addEventListener('change',updateTheme)
const field=document.querySelector('nav input')
field.oninput=()=>{
 for(const group of document.querySelectorAll('nav section')){
  for(const link of group.querySelectorAll('a'))link.hidden=!link.textContent.toLowerCase().includes(field.value.trim().toLowerCase())
  group.hidden=!group.querySelector('a:not([hidden])')
 }
}
for(const block of document.querySelectorAll('.snippet')){
 const button=document.createElement('button')
 const code=block.querySelector('code')
 button.type='button'
 button.setAttribute('aria-live','polite')
 const icon='<svg aria-hidden="true" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><rect x="8" y="8" width="13" height="13" rx="3"/><path d="M5 16H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v1"/></svg>'
 const reset=()=>{button.innerHTML=icon+'Copy'}
 let timer
 reset()
 button.onclick=async()=>{
  clearTimeout(timer)
  try{
   await navigator.clipboard.writeText(code.textContent)
   button.textContent='✓ Copied'
  }catch{
   const range=document.createRange()
   range.selectNodeContents(code)
   const selection=window.getSelection()
   selection.removeAllRanges()
   selection.addRange(range)
   button.textContent='Copy manually'
  }
  timer=setTimeout(reset,2000)
 }
 block.querySelector('.toolbar').append(button)
}
