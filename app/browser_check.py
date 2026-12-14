"""Actual app HTML/CSS/JS in Chromium; in-process loopback HTTP bridge because direct browser loopback is blocked. Provider/model/clipboard/share mocked; real subtitle worker and PDF rendering."""
from pathlib import Path
import json,threading,urllib.request,urllib.error,base64
from modern_app import Server
from playwright.sync_api import sync_playwright
root=Path(__file__).parent;out=root.parent/'qa';out.mkdir(exist_ok=True)
s=Server();t=threading.Thread(target=s.serve_forever,daemon=True);t.start()
checks=[];calls=[]
def check(cond,label):
 assert cond,label
 checks.append(label);print('PASS:',label,flush=True)
try:
 with sync_playwright() as p:
  b=p.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);ctx=b.new_context(viewport={'width':1366,'height':1000},accept_downloads=True,locale='de-DE');page=ctx.new_page();errors=[];page.on('pageerror',lambda e: errors.append(str(e)));page.on('dialog',lambda dialog:dialog.accept())
  # Only provider APIs / clipboard / native sharing are simulated. Static files and local import served by real app.
  mock_setup='''()=>{let clipboard='';window.mockNative=false;window.mockNativeError=false;window.mockNativeCancel=false;window.print=()=>window.printed=true;Object.defineProperty(navigator,'clipboard',{value:{readText:async()=>clipboard,writeText:async t=>{clipboard=t}},configurable:true});Object.defineProperty(navigator,'canShare',{value:()=>true,configurable:true});Object.defineProperty(navigator,'share',{value:async({files})=>{window.shared=await files[0].text();},configurable:true});window.Translator={availability:async()=>window.mockNative?'available':'unavailable',create:async()=>({translate:async(v,options)=>{if(window.mockNativeCancel){await new Promise(r=>setTimeout(r,500));if(options.signal.aborted)throw new DOMException('Aborted','AbortError');}if(window.mockNativeError)throw Error('Engine failure');return 'ENGLISH '+v;},destroy(){}})};}'''
  def bridge(path,body):
   req=json.loads(body);kind=req.get('kind');calls.append(req)
   if path!='/api/run':
    request=urllib.request.Request(s.origin+path,data=body.encode(),headers={'Content-Type':'application/json','Origin':s.origin,'X-Session':s.token})
    try:
     with urllib.request.urlopen(request,timeout=10) as f:return {'ok':True,'data':json.load(f)}
    except urllib.error.HTTPError as e:return {'ok':False,'data':json.load(e)}
   if kind=='youtube':
    url=req['url'];vid=url.split('v=')[-1] if 'v=' in url else url.rsplit('/',1)[-1];track=req.get('track');tracks=[{'language':'de-orig','kind':'auto','translated':False},{'language':'fa','kind':'auto','translated':True},{'language':'en','kind':'auto','translated':True},{'language':'ar','kind':'auto','translated':True},{'language':'de','kind':'manual','translated':False}]
    if vid=='failvideo00':d={'error':'Keine Untertitel verfügbar.'}
    elif vid=='ratelimit00' or track==['en','auto']:d={'error':'YouTube begrenzt den Abruf. Bitte später erneut versuchen.','error_code':'rate_limit','retry_after':90,'detail':'HTTP Error 429'}
    else:
     title={'abcdefghijk':'Erstes Video','zyxwvutsrqp':'Zweites Video','thirdvideo0':'Drittes Video'}.get(vid,'Video '+vid);txt='سلام دنیا' if track==['fa','auto'] else 'Hallo Welt – '+title;d={'title':title,'source':'Untertitel','text':'TRANSKRIPT\nTitel: '+title+'\n\n'+txt,'content':txt,'srt':'1\n00:00:00,000 --> 00:00:03,000\n'+txt+'\n','vtt':'WEBVTT\n\n00:00:00.000 --> 00:00:03.000\n'+txt,'tracks':tracks,'selected':1 if track else 0,'language':'fa' if track else 'de-orig','video_id':vid}
    return {'ok':True,'data':d}
   elif kind=='media':
    return {'ok':True,'data':{'cancelled':True} if sum(x.get('kind')=='media' for x in calls)==1 else {'text':'Testaufnahme · Hallo Welt','content':'Hallo Welt','srt':'1\n00:00:00,000 --> 00:00:01,000\nHallo Welt\n','vtt':'WEBVTT\n\n00:00:00.000 --> 00:00:01.000\nHallo Welt\n','title':'Aufnahme.wav','source':'Spracherkennung · lokal','tracks':[],'selected':0,'language':'de','engine':'Faster-Whisper · lokal'}}
   elif kind=='repair_shortcuts':
    return {'ok':True,'data':{'ok':True,'message':'Desktop-Verknüpfung aktualisiert.','detail':'Test: gleiche Startziele'}}
   elif kind=='translate':
    # Model installation is deliberately not run; verify the opt-in request and both states.
    if req['target_language']=='ar':d={'error':'Lokale Übersetzung nicht möglich.'}
    elif req['target_language']=='fa' and not req.get('allow_download'):d={'error_code':'translation_setup','error':'Einrichtung nötig.'}
    else:d={'text':'سلام دنیا' if req['target_language']=='fa' else 'Translated text','language':req['target_language'],'engine':'Argos · lokal'}
    return {'ok':True,'data':d}
   else:
    request=urllib.request.Request(s.origin+path,data=body.encode(),headers={'Content-Type':'application/json','Origin':s.origin,'X-Session':s.token})
    try:
     with urllib.request.urlopen(request,timeout=10) as f:return {'ok':True,'data':json.load(f)}
    except urllib.error.HTTPError as e:return {'ok':False,'data':json.load(e)}
  page.expose_function('testBridge',bridge)
  html=(root/'index.html').read_text().replace('<link href="/style.css" rel="stylesheet"/>','<style>'+(root/'style.css').read_text()+'</style>').replace('<script defer="" src="/ui.js"></script>','')
  # Replace external test assets regardless of attribute serialization.
  import re
  html=re.sub(r'<link[^>]*href="/style.css"[^>]*>',lambda m:'<style>'+(root/'style.css').read_text()+'</style>',html)
  html=re.sub(r'<script[^>]*src="/(?:ui|i18n).js"[^>]*></script>','',html)
  for n in ('graetzl-logo.svg','graetzl-signet.svg','graetzl-logo-print.svg'):html=html.replace('/'+n,'data:image/svg+xml;base64,'+base64.b64encode((root/n).read_bytes()).decode())
  page.set_content(html);page.evaluate(mock_setup);page.evaluate('''catalog=>{window.fetch=async(path,opt)=>{if(path==='/locales.json')return {ok:true,json:async()=>catalog};const r=await window.testBridge(path,opt.body);return {ok:r.ok,json:async()=>r.data};};}''',json.loads((root/'locales.json').read_text()));page.add_script_tag(content=(root/'i18n.js').read_text());page.add_script_tag(content=(root/'ui.js').read_text().replace('let token=location.hash.slice(1)','let token='+json.dumps(s.token)))
  page.wait_for_function("!document.querySelector('#ui-language').disabled")
  def ready():page.wait_for_function("!document.querySelector('#get').disabled && document.querySelector('#cancel').hidden && document.querySelector('#cancel-translation').hidden")
  def original():return page.locator('#output').input_value()
  def translated():return page.locator('#translation-output').input_value()
  def get(url):page.locator('#url').fill(url);page.locator('#get').click();ready()
  def target(lang):page.select_option('#target-language',lang)
  def translate(lang):target(lang);page.locator('#translate').click();ready()
  def export(scope,fmt):
   page.select_option('#scope',scope);page.select_option('#format',fmt)
   with page.expect_download() as dl:page.locator('#save').click()
   return dl.value.suggested_filename,Path(dl.value.path()).read_text(encoding='utf-8')
  check(page.locator('#url-panel button').count()==1,'one retrieval button; no separate new-link action');check(page.locator('#translation-pane').is_hidden(),'translation optional at launch');check(page.locator('#get').inner_text()=='Text abrufen','stable single action label');page.locator('#get').click();ready();check('einfügen' in page.locator('#status-text').inner_text(),'empty input and clipboard handled')
  page.evaluate("navigator.clipboard.writeText('https://youtu.be/abcdefghijk')");page.locator('#get').click();ready();check('Erstes Video' in original(),'clipboard one-click fetch');check(page.locator('#source-note').is_hidden(),'source identity matches');first=original();n=len(calls);page.locator('#get').click();ready();check(len(calls)==n and 'bereits geladen' in page.locator('#status-text').inner_text(),'same source no duplicate request')
  page.locator('#copy').click();page.wait_for_function("document.querySelector('#original-copy-status').textContent.includes('Kopiert')");check(page.evaluate('navigator.clipboard.readText()')==first,'original copy uses exact original');check(page.locator('#copy').evaluate("e=>!!e.closest('.editorbar')"),'copy on editor toolbar');
  page.evaluate("navigator.clipboard.writeText('https://youtu.be/zyxwvutsrqp')");page.locator('#get').click();ready();check('Zweites Video' in original(),'new clipboard link same button');get('https://youtu.be/thirdvideo0');check('Drittes Video' in original(),'edited input wins over stale clipboard');n=len(calls);page.locator('#get').click();ready();check(len(calls)==n and 'Drittes Video' in original(),'stale clipboard does not replace explicit link');
  get('https://youtu.be/abcdefghijk');first=original();page.locator('#show-translation').click();check(page.locator('#translation-pane').is_visible() and page.locator('#translation-toolbar').is_visible(),'optional split workspace opens');check('فارسی' in page.locator('#target-language option[value=fa]').inner_text(),'Persian native and German display name');check(page.locator('#target-language option[value=de]').count()==0,'source language excluded from target');
  page.evaluate('window.mockNative=true');translate('en');check('ENGLISH Hallo Welt' in translated() and original()==first,'browser translation independent, original unchanged');check('Browser · lokal' in page.locator('#translation-meta').inner_text(),'actual provider identified');check(page.locator('#scope').input_value()=='both','combined export default after translation');page.locator('#copy-translation').click();page.wait_for_function("document.querySelector('#translation-copy-status').textContent.includes('Kopiert')");check(page.evaluate('navigator.clipboard.readText()')==translated(),'translation copy independent');check(original()==first,'translation copy does not alter original');
  name,combined=export('both','txt');check(name=='TranscriptFlow-both.txt' and combined.index(first)<combined.index('ÜBERSETZUNG') and 'ENGLISH' in combined,'combined TXT original first');name,txt=export('original','srt');check('00:00:00,000' in txt and 'Hallo Welt' in txt,'original SRT valid');page.select_option('#scope','translation');check(page.locator('#format option[value=srt]').is_disabled() and page.locator('#format').input_value()=='txt','local translation has no fabricated timecodes');name,txt=export('translation','md');check('ENGLISH' in txt and 'ÜBERSETZUNG' in txt,'translation Markdown provenance');page.select_option('#scope','both');page.select_option('#format','txt');page.locator('#share').click();page.wait_for_function("typeof window.shared==='string'");check('ORIGINAL' in page.evaluate('window.shared') and 'ÜBERSETZUNG' in page.evaluate('window.shared'),'native share uses selected combined file');
  page.evaluate('window.mockNative=false');translate('fa');check(translated()=='سلام دنیا' and original()==first,'local Persian translation path with explicit opt-in (mocked engine)');requests=[x for x in calls if x.get('kind')=='translate' and x.get('target_language')=='fa'];check([x['allow_download'] for x in requests]==[False,True],'no model downloads before consent');check(page.locator('#translation-output').get_attribute('dir')=='auto','RTL translation direction automatic');
  page.screenshot(path=str(out/'TranscriptFlow-0.4.6-light.png'),full_page=True);page.locator('#theme').click();page.locator('#theme').click();page.screenshot(path=str(out/'TranscriptFlow-0.4.6-dark.png'),full_page=True);page.locator('#theme').click();
  page.select_option('#scope','both');page.select_option('#format','pdf');page.locator('#save').click();check(page.evaluate('window.printed===true'),'PDF selected in same export group opens print');check(page.locator('#share').is_hidden(),'no misleading direct PDF sharing when no PDF file');page.emulate_media(media='print');check(page.locator('#print-original-section').is_visible() and page.locator('#print-translation-section').is_visible() and not page.locator('main').is_visible(),'combined branded print content only');page.pdf(path=str(out/'TranscriptFlow-bilingual-test.pdf'),format='A4');page.emulate_media(media='screen');
  prior=translated();translate('ar');check(translated()==prior and original()==first and page.locator('#translation-status').evaluate("e=>e.classList.contains('error')"),'failed local translation keeps original and prior translation');check(page.locator('#get').is_enabled(),'translation failure does not disable retrieval');page.locator('#translation-options summary').click();page.select_option('#track','2');page.locator('#get-track').click();ready();check('YouTube begrenzt' in page.locator('#translation-status').inner_text() and original()==first and translated()==prior,'YouTube 429 affects only alternate translation');check(page.locator('#get').is_enabled() and page.locator('#translate').is_enabled(),'no frontend cooldown after 429');check('Pause' not in page.locator('#get').inner_text(),'no timer shown');
  page.evaluate('window.mockNative=true;window.mockNativeCancel=true');target('en');page.locator('#translate').click();page.wait_for_function("!document.querySelector('#cancel-translation').hidden");page.locator('#cancel-translation').click();ready();check('abgebrochen' in page.locator('#translation-status').inner_text() and original()==first and translated()==prior,'cancel translation preserves both');page.evaluate('window.mockNativeCancel=false');
  get('https://youtu.be/ratelimit00');check(page.locator('#get').is_enabled() and original()==first and translated()==prior,'original 429 keeps both and allows manual input');get('https://youtu.be/failvideo00');check(original()==first and translated()==prior,'failed new link keeps both');get('https://youtu.be/zyxwvutsrqp');check('Zweites Video' in original() and not translated(),'successful new link resets associated translation');page.locator('#restore').click();check(original()==first and translated()==prior,'restores previous source and matching translation together');
  page.locator('#hide-translation').click();check(page.locator('#translation-pane').is_hidden() and page.locator('#show-translation').is_visible(),'collapse hides optional panel');page.locator('#tab-file').click();
  with page.expect_file_chooser() as chooser:page.locator('#import').click()
  chooser.value.set_files({'name':'test.vtt','mimeType':'text/vtt','buffer':'WEBVTT\n\n00:00:00.000 --> 00:00:03.000\nسلام دنیا\n'.encode()});page.wait_for_function("document.querySelector('#output').value.includes('سلام دنیا')");ready();check('سلام دنیا' in original() and not translated(),'real local subtitle import clears stale translation');page.locator('#show-translation').click();check(page.locator('#from-wrap').is_visible(),'unknown original language requires explicit choice');page.select_option('#from-language','fa');target('de');page.evaluate('window.mockNative=true');page.locator('#translate').click();ready();check('ENGLISH سلام دنیا' in translated(),'local-file translation workflow (mocked model)');
  # Document path uses the genuine local worker. Media model and shell repair are simulated.
  page.locator('#tab-file').click()
  with page.expect_file_chooser() as chooser:page.locator('#import').click()
  chooser.value.set_files({'name':'test.txt','mimeType':'text/plain','buffer':'Lokales Dokument. سلام دنیا'.encode()});page.wait_for_function("document.querySelector('#output').value.includes('Lokales Dokument')");ready();check(page.locator('#result-title').inner_text()=='Dein Text' and original()=='Lokales Dokument. سلام دنیا','real local text document import and text heading');check(page.locator('#format option[value=srt]').is_disabled(),'documents cannot export fabricated timecodes');doc=original()
  page.locator('#tab-media').click();page.locator('#media').click();ready();check(original()==doc and 'abgebrochen' in page.locator('#status-text').inner_text(),'media selection/setup cancelled keeps document');page.locator('#media').click();ready();check('Testaufnahme' in original() and page.locator('#result-title').inner_text()=='Dein Transkript','audio result replaces document (engine mocked)');check(page.locator('#format option[value=srt]').is_enabled(),'media real-segment export path enabled (fixture)')
  page.locator('#diagnostics').click();page.locator('#repair-links').click();ready();check('aktualisiert' in page.locator('#status-text').inner_text() and 'Testaufnahme' in original(),'explicit shortcut repair keeps result (Windows shell mocked)')
  page.locator('#diagnostics').click()
  # Locale switches must leave loaded original/translation and export selection intact.
  page.locator('#show-translation').click() if page.locator('#show-translation').is_visible() else None
  page.evaluate('window.mockNative=true');translate('en');saved_original=original();saved_translation=translated();page.select_option('#scope','both');page.select_option('#format','md')
  expected={'de':'Text abrufen','en':'Get text','fa':'دریافت متن','ar':'جلب النص','tr':'Metni al','es':'Obtener texto','fr':'Obtenir le texte','it':'Ottieni testo','pt':'Obter texto','pl':'Pobierz tekst','uk':'Отримати текст','hi':'पाठ प्राप्त करें'}
  for lang,label in expected.items():
   page.select_option('#ui-language',lang);check(page.locator('#get-label').inner_text()==label and page.locator('html').get_attribute('lang')==lang,f'{lang}: translated main action and document language')
   check(page.locator('html').get_attribute('dir')==('rtl' if lang in ('fa','ar') else 'ltr'),f'{lang}: correct direction')
   check(original()==saved_original and translated()==saved_translation and page.locator('#scope').input_value()=='both' and page.locator('#format').input_value()=='md' and page.locator('#target-language').input_value()=='en',f'{lang}: texts, selection and export preserved')
   for width in (320,768,1366):
    page.set_viewport_size({'width':width,'height':844});check(page.evaluate('document.documentElement.scrollWidth <= innerWidth'),f'{lang}: no horizontal overflow at {width}px')
  page.select_option('#ui-language','fa');page.screenshot(path=str(out/'TranscriptFlow-0.4.6-fa.png'),full_page=True)
  page.select_option('#ui-language','en');page.screenshot(path=str(out/'TranscriptFlow-0.4.6-en.png'),full_page=True)
  page.select_option('#ui-language','de');page.wait_for_function("document.documentElement.lang==='de'")
  for width in (320,390,768,1024,1366):
   page.set_viewport_size({'width':width,'height':844});check(page.evaluate('document.documentElement.scrollWidth <= innerWidth'),f'no horizontal overflow at {width}px')
  page.set_viewport_size({'width':390,'height':844});page.screenshot(path=str(out/'TranscriptFlow-0.4.6-mobile.png'),full_page=True);check(not errors,'no JS exceptions: '+str(errors));page.locator('#clear').click();check(not original() and not translated() and page.locator('#copy').is_disabled() and page.locator('#translation-pane').is_hidden(),'clear removes both with confirmation');print(f'{len(checks)} Chromium checks PASS (YouTube/translation/clipboard/share mocked; real local HTTP/import and browser PDF)',flush=True);b.close()
finally:s.shutdown();s.server_close();t.join()
