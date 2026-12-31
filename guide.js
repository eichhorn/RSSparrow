const field=document.querySelector('nav input')
field.oninput=()=>document.querySelectorAll('nav a').forEach(x=>x.hidden=!x.textContent.toLowerCase().includes(field.value.trim().toLowerCase()))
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
