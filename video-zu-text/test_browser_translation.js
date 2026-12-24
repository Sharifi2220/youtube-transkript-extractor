const fs=require('node:fs');const assert=require('node:assert/strict');const vm=require('node:vm');
const source=fs.readFileSync(__dirname+'/app/ui.js','utf8');
const begin=source.indexOf('function cancellationCheck()');const end=source.indexOf('async function browserTranslation',begin);
const ctx=vm.createContext({translationCancelled:false,DOMException});vm.runInContext(source.slice(begin,end),ctx);
(async()=>{
const translator={inputQuota:8,measureInputUsage:async t=>Array.from(t).length};
const text='سلام جهان 🌍 این یک آزمایش طولانی است';
const chunks=await ctx.withinQuota(translator,text);assert.equal(chunks.join(''),text);assert(chunks.every(p=>Array.from(p).length<=8));
assert.equal((await ctx.withinQuota({},text)).join(''),text);
ctx.translationCancelled=true;await assert.rejects(ctx.withinQuota(translator,text),{name:'AbortError'});ctx.translationCancelled=false;
await assert.rejects(ctx.withinQuota({inputQuota:0,measureInputUsage:async()=>1},'x'),/Eingabelimit/);
console.log('PASS: 4 quota/cancel regression checks');
})().catch(e=>{console.error(e);process.exitCode=1;});
