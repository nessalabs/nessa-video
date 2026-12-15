import {tuneDrive,tuningFields} from './drive.js'

const presets={
 Relaxed:{acceleration:6,brake:14,coast:2.8,maxSteer:.46,response:6,lateralGrip:11},
 Balanced:{},
 Sport:{acceleration:12,brake:21,coast:1.4,maxSteer:.64,response:13,lateralGrip:17}
}
export function handlingPanel(parent,onChange,sound){
 const storage='reel.handling.v1'
 const button=document.createElement('button')
 button.textContent='Handling'
 parent.append(button)
 const panel=document.createElement('section')
 panel.id='handling'
 panel.hidden=true
 panel.innerHTML=`<style>
 #handling{position:fixed;z-index:8;right:14px;top:76px;width:min(308px,94vw);max-height:calc(100dvh - 100px);overflow:auto;background:#131c2df5;border:1px solid #fff3;box-shadow:0 12px 32px #0003;color:white;padding:15px;border-radius:16px;font:600 13px system-ui}
 #handling div,#handling label{display:flex;align-items:center;justify-content:space-between}
 #handling label{margin-top:10px}#handling output{all:unset;color:#ffda82;font-variant-numeric:tabular-nums}
 #handling input{display:block;width:100%;margin:4px 0;accent-color:#ffca68;cursor:pointer}
 #handling button{margin:0 0 6px;padding:0 10px;height:32px;min-width:0;border-radius:9px;background:#ffffff15;color:white;font-size:13px}
 #handling button[aria-pressed=true]{background:#ffca68;color:#131c2d}
 </style><div><strong>Driving feel</strong><button type="button">Done</button></div><div></div>`
 document.body.append(panel)
 button.setAttribute('aria-controls',panel.id)
 function toggle(open){panel.hidden=!open;button.setAttribute('aria-expanded',String(open))}
 toggle(false)
 button.onclick=()=>toggle(panel.hidden)
 panel.querySelector('button').onclick=()=>toggle(false)
 panel.onkeydown=e=>{
  if(e.key==='Escape')toggle(false)
  if(e.key.startsWith('Arrow')||e.key===' ')e.stopPropagation()
 }
 let saved
 try{saved=JSON.parse(localStorage.getItem(storage))}catch{}
 const profile=tuneDrive(saved)
 const refresh=[]
 function update(values,persist=true){
  Object.assign(profile,tuneDrive(values))
  for(const paint of refresh)paint()
  if(persist)try{localStorage.setItem(storage,JSON.stringify(profile))}catch{}
  onChange(profile)
 }
 for(const [name,values] of Object.entries(presets)){
  const preset=document.createElement('button')
  preset.textContent=name
  preset.onclick=()=>update(values)
  const defaults=tuneDrive(values)
  refresh.push(()=>preset.setAttribute('aria-pressed',String(tuningFields.every(([k])=>profile[k]===defaults[k]))))
  panel.querySelector('div:last-of-type').append(preset)
 }
 for(const [key,label,min,max,step,unit] of tuningFields){
  const input=document.createElement('input'),title=document.createElement('label'),value=document.createElement('output')
  Object.assign(input,{id:'drive-'+key,type:'range',min,max,step})
  title.htmlFor=input.id;title.textContent=label;title.append(value)
  input.oninput=()=>update({...profile,[key]:input.valueAsNumber})
  refresh.push(()=>{input.value=profile[key];value.textContent=profile[key]+' '+unit})
  panel.append(title,input)
 }
 if(sound){
  const audio=document.createElement('details')
  audio.innerHTML='<summary>Sound settings</summary>'
  panel.append(audio)
  let prefs={}
  try{prefs=JSON.parse(localStorage.getItem('reel.sound.v1'))||{}}catch{}
  const settings=sound.tune(prefs)
  for(const [key,name,min] of [['engine','Engine volume',0],['impacts','Impact volume',0],['cues','Action volume',0],['pitch','Impact pitch',.5],['decay','Ring time',.5]]){
   const line=document.createElement('label'),slider=document.createElement('input')
   line.htmlFor='sound-'+key
   Object.assign(slider,{id:line.htmlFor,type:'range',min,max:2,step:.05,value:settings[key]})
   function display(){line.textContent=name+' · '+Math.round(settings[key]*100)+'%'}
   slider.oninput=()=>{
    settings[key]=slider.valueAsNumber;sound.tune(settings);display()
    try{localStorage.setItem('reel.sound.v1',JSON.stringify(settings))}catch{}
   }
   display();audio.append(line,slider)
  }
 }
 update(profile,false)
}
