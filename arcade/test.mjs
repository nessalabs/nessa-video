import {chromium} from 'playwright'
import {readFileSync} from 'node:fs'
import {auto} from './auto.mjs'
import assert from 'node:assert/strict'

const root=new URL('../',import.meta.url)
const names=process.argv.slice(2)
if(!names.length){
  for(const [,name] of readFileSync(new URL('index.html',import.meta.url),'utf8').matchAll(/href="(trial-world[a-z]+)\.html"/g))names.push(name)
}
const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']})
try{
  for(const name of names){
    assert(/^[a-z-]+$/.test(name))
    const source=readFileSync(new URL('examples/'+name+'.reel',root),'utf8')
    const page=await browser.newPage({viewport:{width:840,height:640}})
    const errors=[]
    page.on('pageerror',e=>errors.push(e.message))
    page.setDefaultTimeout(15000)
    await page.goto(new URL('out/arcade/'+name+'.html',root).href)
    await page.waitForFunction(()=>window.reelGame)
    const see=()=>page.evaluate(()=>reelGame.observe().rules)
    assert(!(await see()).won)
    await auto(source)(page,see)
    assert((await see()).won,name)
    await page.evaluate(()=>reelGame.reset())
    const state=await see()
    assert(!state.won&&!state.failed&&state.active==='world',name)
    assert.deepEqual(errors,[])
    await page.close()
    console.log(name,'won and reset')
  }
}finally{await browser.close()}
