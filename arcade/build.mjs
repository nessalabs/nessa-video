import {execFileSync} from 'node:child_process'
import {copyFileSync, mkdirSync, readFileSync} from 'node:fs'
import {fileURLToPath} from 'node:url'

process.chdir(fileURLToPath(new URL('../',import.meta.url)))
const html=readFileSync('arcade/index.html','utf8')
mkdirSync('out/arcade',{recursive:true})
for(const [,game] of html.matchAll(/href="([a-z-]+)\.html"/g)){
  execFileSync('bin/reel',['export','--web','-o','out/arcade/'+game+'.html','examples/'+game+'.reel'],{stdio:'inherit'})
}
for(const [,file] of html.matchAll(/src="([a-z-]+\.jpg)"/g)){
  copyFileSync('arcade/thumbs/'+file,'out/arcade/'+file)
}
copyFileSync('arcade/index.html','out/arcade/index.html')
