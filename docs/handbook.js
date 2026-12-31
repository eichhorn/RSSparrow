const field=document.querySelector('nav input')
field.oninput=()=>document.querySelectorAll('nav a').forEach(x=>x.hidden=!x.textContent.toLowerCase().includes(field.value.trim().toLowerCase()))
for(const pre of document.querySelectorAll('pre')){
 const button=document.createElement('button')
 button.textContent='Copy'
 button.onclick=async()=>{try{await navigator.clipboard.writeText(pre.querySelector('code').textContent);button.textContent='Copied'}catch{button.textContent='Select manually'}setTimeout(()=>button.textContent='Copy',2000)}
 pre.prepend(button)
}
