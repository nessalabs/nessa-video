// Host owns simulation. One guest returns controls over a WebRTC data channel.
// Static sites use PeerJS signaling. A configured /api/room also supports
// first-party signaling with expiring, single-write offer and answer slots.
const endpoint='/api/room'
const noop=()=>{}
const randomID=()=>Array.from(crypto.getRandomValues(new Uint8Array(16)),n=>n.toString(16).padStart(2,'0')).join('')
const ice=[{urls:'stun:stun.l.google.com:19302'}]

async function peerLibrary(){
 if(window.Peer)return window.Peer
 const script=document.createElement('script')
 script.src='https://cdn.jsdelivr.net/npm/peerjs@1.5.5/dist/peerjs.min.js'
 script.integrity='sha384-x0YgkOr/3UOZP2CRDxGW9e0Q+2Qjyr3uJrm4xU32Y7ZCNAo7Cc7bjhrZMi/dwczu'
 script.crossOrigin='anonymous'
 await new Promise((resolve,reject)=>{
  script.onload=resolve;script.onerror=reject
  document.head.append(script)
 })
 return window.Peer
}

export function connect({onStatus=noop,onInput=noop,onState=noop,onInvite=noop}={}){
 const join=new URLSearchParams(location.hash.slice(1)).get('join')||''
 const guest=/^[plr][0-9a-f]{32}$/.test(join)
 let active
 function close(){
  const s=active
  if(!s)return
  active=null
  clearInterval(s.interval)
  clearTimeout(s.deadline)
  s.controller.abort()
  s.peer?.destroy()
  s.pc?.close()
 }
 function start(){
  if(active)return
  const s=active={controller:new AbortController()}
  const signal=s.controller.signal
  const status=text=>{if(!signal.aborted)onStatus(text,!!s.send)}
  function fail(text){
   if(signal.aborted)return
   close()
   onStatus(text,false)
  }
  const failed=()=>fail(s.send?'Player disconnected':'Connection failed. Try a new invite.')
  s.deadline=setTimeout(()=>fail('Invite expired. Start a new room.'),guest?30000:120000)
  status(guest?'Joining room…':'Creating room…')
  const id=guest?join.slice(1):randomID()
  function invite(mode){
   if(signal.aborted)return
   const url=new URL(location.href)
   url.hash='join='+mode+id
   status('Waiting for player')
   onInvite(url.href)
  }
  function ready(send){
   if(signal.aborted)return
   clearTimeout(s.deadline)
   s.send=send
   s.interval=setInterval(()=>{
    if(s.next===undefined)return
    try{
     const data=JSON.stringify(s.next)
     s.next=undefined
     if(data.length<=60000)send(data)
    }catch{failed()}
   },1000/(guest?20:15))
   status('Connected')
  }
  function receive(data){
   if(signal.aborted||typeof data!=='string'||data.length>60000)return
   let value
   try{value=JSON.parse(data)}catch{return}
   if(!value||typeof value!=='object'||Array.isArray(value))return
   if(guest)onState(value)
   else onInput(value)
  }
  async function peerJS(){
   const Peer=await peerLibrary()
   if(signal.aborted)return
   const name='expedition-'+id
   const peer=s.peer=new Peer(guest?'expedition-'+randomID():name,{secure:true,config:{iceServers:ice}})
   function attach(c){
    if(s.link){c.close();return}
    s.link=c
    c.on('open',()=>ready(data=>{if(c.dataChannel.bufferedAmount<65536)c.send(data)}))
    c.on('data',receive)
    c.on('close',failed)
    c.on('error',failed)
   }
   peer.on('error',failed)
   peer.on('connection',c=>{if(guest)c.close();else attach(c)})
   peer.on('open',()=>guest?attach(peer.connect(name,{serialization:'raw',reliable:true})):invite('p'))
  }
  async function direct(mode){
   const pc=s.pc=new RTCPeerConnection({iceServers:mode==='l'?[]:ice})
   function attach(c){
    c.onmessage=e=>receive(e.data)
    c.onopen=()=>ready(data=>{if(c.bufferedAmount<65536)c.send(data)})
    c.onclose=c.onerror=failed
   }
   pc.onconnectionstatechange=()=>{if(pc.connectionState==='failed')failed()}
   async function slot(type,sdp){
    const r=await fetch(endpoint,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({id,type,sdp}),signal})
    if(!r.ok)throw Error()
    return (await r.json()).sdp
   }
   async function read(type){
    while(!signal.aborted){
     const sdp=await slot(type)
     if(sdp)return pc.setRemoteDescription({type,sdp})
     await new Promise(r=>setTimeout(r,750))
    }
   }
   if(guest){
    pc.ondatachannel=e=>attach(e.channel)
    await read('offer')
   }else attach(pc.createDataChannel('play'))
   await pc.setLocalDescription(guest?await pc.createAnswer():await pc.createOffer())
   // One complete SDP per side, including candidates, avoids trickle polling.
   const until=Date.now()+5000
   while(pc.iceGatheringState!=='complete'&&Date.now()<until&&!signal.aborted)await new Promise(r=>setTimeout(r,50))
   await slot(pc.localDescription.type,pc.localDescription.sdp)
   if(!guest){invite(mode);await read('answer')}
  }
  async function setup(){
   let mode=join[0]
   if(!guest){
    let storage
    try{
     const r=await fetch(endpoint,{signal,cache:'no-store'})
     if(r.ok)storage=(await r.json()).mode
    }catch{}
    mode=storage==='local'?'l':storage==='redis'?'r':'p'
   }
   if(signal.aborted)return
   return mode==='p'?peerJS():direct(mode)
  }
  setup().catch(failed)
 }
 if(guest)queueMicrotask(start)
 return {guest,host(){if(!guest)start()},close,
  sendInput(obj){if(guest&&active)active.next=obj},
  sendState(obj){if(!guest&&active)active.next=obj}}
}
