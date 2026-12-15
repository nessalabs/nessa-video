// Additional public inputs for the reviewed games. Keep the benchmark helper frozen.
import {play} from './play.mjs'
export function route(script){
 return async(page,see)=>{
  for(const token of script.split(/\s+/)){
   const [verb,a,b]=token.split(':')
   if(verb==='go') await page.evaluate(p=>reelGame.intent(0,'goTo',p),{x:+a,z:+b})
   else if(verb==='wait') await page.waitForFunction(([k,n])=>reelGame.observe().rules.counters[k]>=n,[a,+b])
   else if(verb==='walk'){
    await page.evaluate(()=>reelGame.act({z:-1}))
    try{await page.waitForFunction(z=>reelGame.observe().player.z<=z,+a)}
    finally{await page.evaluate(()=>reelGame.act({}))}
   }else if(verb==='parcel') await page.evaluate(()=>reelGame.control('parcel'))
   else await play(token)(page,see)
  }
 }
}
