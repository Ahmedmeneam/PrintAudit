const vm=require('vm'), fs=require('fs'), assert=require('assert/strict');
const source=fs.readFileSync('web/app.js','utf8');
function run(lang='ar',saved={}) {
 class Elem { constructor(tag){this.tagName=tag.toUpperCase();this.children=[];this.attrs={};this.style={setProperty(){}};this.classList={toggle(){},remove(){},add(){}};this.dataset={};this.hidden=false;} append(...x){this.children.push(...x)} replaceChildren(...x){this.children=x} setAttribute(k,v){this.attrs[k]=String(v)} }
 const ids={};for(const id of ['brand','logo','logoPh','theme','lang','out','bell','bellIc','badge','pop','pageTitle','roPill','dash','devices','security','settings','help','soundToggle','msg','logoBox','file'])ids[id]=new Elem('div');ids.pop.hidden=true;
 const doc={cookie:'',getElementById:id=>ids[id]||null,createElement:t=>new Elem(t),querySelectorAll:()=>[],querySelector:()=>null,addEventListener(){},documentElement:new Elem('html'),head:new Elem('head')};
 const store=new Map(Object.entries({'pa-lang':lang,...saved})); const ls={getItem:k=>store.get(k)??null,setItem:(k,v)=>store.set(k,String(v))};
 let starts=0,stops=0,pauses=0,audioPlays=0;
 class AudioContext{constructor(){this.currentTime=0;this.destination={}}resume(){return Promise.resolve()}createOscillator(){return {frequency:{},connect(){},start(){starts++},stop(at){if(at===undefined)stops++}}}createGain(){return {gain:{},connect(){}}}}
 class Audio{play(){audioPlays++;return Promise.resolve()}pause(){pauses++}}
 const context={document:doc,localStorage:ls,sessionStorage:{getItem:()=> '1'},navigator:{language:lang},location:{},window:{},fetch:()=>new Promise(()=>{}),setInterval(){},setTimeout(){},clearTimeout(){},AudioContext,Audio,URLSearchParams,Intl,console};
 vm.createContext(context);vm.runInContext(source,context);const evaluate=s=>vm.runInContext(s,context);
 // Expose closures inside main block by instrumenting the same source (before initialization exits).
 return {ids,store,evaluate,get stats(){return {starts,stops,pauses,audioPlays}}};
}
// Full script initializes without reference errors in both languages.
for(const lang of ['ar','en']){
 const a=run(lang);assert.equal(a.ids.soundToggle.attrs['aria-pressed'],'true');
 a.evaluate('play()');assert.equal(a.stats.starts,1);
 a.ids.soundToggle.onclick({stopPropagation(){}});assert.equal(a.store.get('pa-sound'),'off');assert.equal(a.ids.soundToggle.attrs['aria-pressed'],'false');assert.equal(a.stats.stops,1);
 a.evaluate('play()');assert.equal(a.stats.starts,1);
 a.ids.soundToggle.onclick({stopPropagation(){}});assert.equal(a.ids.soundToggle.attrs['aria-pressed'],'true');
 a.store.set('pa-tone','file');a.store.set('pa-file','data:audio/wav;base64,AAA');a.evaluate('play()');assert.equal(a.stats.audioPlays,1);a.ids.soundToggle.onclick({stopPropagation(){}});assert.equal(a.stats.pauses,1);
 const b=run(lang,{'pa-sound':'off'});assert.equal(b.ids.soundToggle.attrs['aria-pressed'],'false');b.evaluate('play()');assert.equal(b.stats.starts,0);
}
const pop=source.slice(source.indexOf('function renderPop()'),source.indexOf('$("bell").onclick'));
assert(!/picker\(|testNotify|createElement\("input"|type: "checkbox"|footer/.test(pop));assert(pop.includes('p.replaceChildren(head, list)'));
assert(source.includes('el("p", t("sndLine"), { class: "muted" }), picker(), test)'));
console.log('UI script initialization, sound toggle, persisted state, generated and uploaded audio mute, notification-only panel, settings picker: PASS');
