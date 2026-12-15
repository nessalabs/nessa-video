// Compact scripted playtest using the same public controls as a player.
import assert from 'node:assert/strict'
export function play(script){
 return async (page,see)=>{
  const input=a=>page.evaluate(a=>reelGame.act(a),a)
  for(const token of script.trim().split(/\s+/)){
   const [verb,name]=token.split(':')
   if(verb==='locked'){
    assert.equal(await input('open:'+name),false,token)
    assert.equal((await see()).active,'world')
   }else if(verb==='at'){
    await page.waitForFunction(n=>reelGame.observe().rules.active===n,name)
   }else if(verb==='win'){
    await page.waitForFunction(()=>reelGame.observe().rules.won)
   }else if(verb==='use'){
    await page.evaluate(()=>reelGame.control('use'))
   }else if(['jump','glide','takeoff','land','dash'].includes(verb)){
    assert.equal((await see()).active,'world',token)
    const prev=await see()
    const key='world.'+verb
    const count=s=>s.events.filter(x=>x===key).length
    const before=count(prev)
    if(verb==='land'){
     await input({rise:1})
     await page.waitForTimeout(300)
    }
    await input(({takeoff:{toggle:true},land:{toggle:true},jump:{jump:true},
      glide:{jump:true,glide:true},dash:{z:-1,dash:true}})[verb])
    await page.waitForFunction(([k,n])=>reelGame.observe().rules.events.filter(e=>e===k).length>n,[key,before])
    await input({})
    await page.waitForTimeout(120)
   }else{
    assert.match(token,/^(left|right|up|down|[0-9]+|(?:do|open):[a-z0-9-]+)$/)
    assert.equal(await input(/^\d+$/.test(token)?Number(token):token),true,token)
   }
  }
 }
}
