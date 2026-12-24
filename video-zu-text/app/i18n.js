/* TranscriptFlow interface localization. Never translates user content. */
'use strict';
const TF = (() => {
  const names = {de:'Deutsch',en:'English',fa:'فارسی',ar:'العربية',tr:'Türkçe',es:'Español',fr:'Français',it:'Italiano',pt:'Português',pl:'Polski',uk:'Українська',hi:'हिन्दी',zh:'简体中文',ru:'Русский',id:'Bahasa Indonesia'};
  const dynamicIds = new Set(['theme-label','get-label','status-text','source-note','result-title','meta','count','translation-count','copy-label','copy-translation-label','export-hint','print-translation-title','print-meta','print-translation-meta','original-language','translation-meta','diag-text','last-error','file-name','stat-duration','stat-wpm','stat-fillers','stat-pause','stat-reading','page-info','preset-hint','tags-hint','prompt-hint','chapter-notice','creator-status','website']);
  const textNodes=[], attributes=[], dynamic=new Map();
  const walker=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);
  while(walker.nextNode()) {
    const n=walker.currentNode, parent=n.parentElement;
    if(parent && !parent.closest('script,style,textarea,#cue-list,#chapter-list,#clip-list,#caption-preview') && !dynamicIds.has(parent.id) && n.nodeValue.trim())textNodes.push([n,n.nodeValue]);
  }
  for(const el of document.querySelectorAll('[aria-label],[placeholder],[title]'))for(const attr of ['aria-label','placeholder','title'])if(el.hasAttribute(attr))attributes.push([el,attr,el.getAttribute(attr)]);
  let locale='de', catalog=Object.create(null), ready=false;
  const has=(o,k)=>Object.prototype.hasOwnProperty.call(o,k);
  const valid=code=>typeof code==='string'&&has(names,code);
  const browserLocale=()=>{for(const tag of (navigator.languages||[navigator.language])){const code=String(tag).toLowerCase().split('-')[0];if(valid(code))return code;}return 'en';};
  function t(key){if(typeof key!=='string'||locale==='de'||!has(catalog,key))return key;const row=catalog[key];return row[locale]||row.en||key;}
  // Only application-owned messages are translated. Raw technical diagnostics remain intact.
  const suffixes=['Der bisherige Text bleibt erhalten.','Bisherige Übersetzung bleibt erhalten.','Das Original bleibt verfügbar.'];
  function message(value){if(typeof value!=='string')return value;if(has(catalog,value))return t(value);for(const suffix of suffixes)if(value.endsWith(' '+suffix))return t(value.slice(0,-suffix.length-1))+' '+t(suffix);const percent=value.match(/^(.*…) (\d{1,3} %)$/);if(percent)return t(percent[1])+' '+percent[2];return value;}
  function set(el,key){if(!el)return;dynamic.set(el,key);el.textContent=message(key);}
  function apply(code){if(!valid(code))code='en';locale=code;const root=document.documentElement;root.lang=locale;root.dir=['fa','ar'].includes(locale)?'rtl':'ltr';
    for(const [n,original] of textNodes){const key=original.trim();if(has(catalog,key))n.nodeValue=original.replace(key,t(key));}
    for(const [el,attr,key] of attributes){if(has(catalog,key))el.setAttribute(attr,t(key));}
    for(const [el,key] of dynamic)el.textContent=message(key);
    const menu=document.getElementById('ui-language');if(menu){menu.value=locale;menu.setAttribute('aria-label',t('Oberflächensprache'));menu.title=t('Oberflächensprache');}
    document.dispatchEvent(new CustomEvent('tf-locale-changed',{detail:locale}));
  }
  async function init(api){const menu=document.getElementById('ui-language');for(const [code,name] of Object.entries(names)){const o=new Option(name,code);o.lang=code;o.dir=['fa','ar'].includes(code)?'rtl':'ltr';menu.add(o);}menu.value='de';
    try{const response=await fetch('/locales.json');if(!response.ok)throw Error('catalog');const loaded=await response.json();if(!loaded||!has(loaded,'Text abrufen')||!has(loaded,'Oberflächensprache'))throw Error('catalog');catalog=loaded;ready=true;}catch(e){menu.disabled=true;return;}
    let chosen=browserLocale();try{const p=await api('ui-language');if(valid(p.language))chosen=p.language;}catch(e){}apply(chosen);menu.disabled=false;
    // Serialize writes so rapid switches cannot persist an earlier language last.
    let pending=Promise.resolve();menu.addEventListener('change',()=>{const chosen=menu.value;if(!valid(chosen))return;apply(chosen);pending=pending.then(()=>api('ui-language',{language:chosen})).catch(()=>{set(document.getElementById('result-status'),'Spracheinstellung konnte nicht gespeichert werden.');});});
  }
  return {t,message,set,init,apply,get locale(){return locale;},get ready(){return ready;},names};
})();
