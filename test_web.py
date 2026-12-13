from pathlib import Path
from playwright.sync_api import sync_playwright
from tempfile import TemporaryDirectory
html=Path(__file__).with_name('TranscriptFlow_WEB_WORK.html').read_text()
checks=0
def check(x):
 global checks
 assert x
 checks+=1
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox'])
 context=browser.new_context(viewport={'width':1280,'height':900},accept_downloads=True)
 page=context.new_page(); errors=[]; requests=[];page.on('pageerror',lambda e:errors.append(str(e)));page.on('request',lambda r:requests.append(r.url))
 page.set_content(html)
 check(page.locator('#copy').is_disabled())
 for lang in ['de','en','fa','ar']:
  page.locator('#lang').select_option(lang)
  check(page.locator('html').get_attribute('lang')==lang)
  check(page.locator('html').get_attribute('dir')==('rtl' if lang in ['fa','ar'] else 'ltr'))
  for w in [320,390,1280]:
   page.set_viewport_size({'width':w,'height':850})
   check(page.evaluate('document.documentElement.scrollWidth <= innerWidth'))
 page.locator('#lang').select_option('de');page.set_viewport_size({'width':1280,'height':900})
 for url,valid in [('https://youtu.be/e_4YEmG9KyU',True),('https://www.youtube.com/watch?v=e_4YEmG9KyU',True),('https://www.youtube.com/shorts/e_4YEmG9KyU',True),('https://youtube.com.evil.example/watch?v=e_4YEmG9KyU',False),('file:///etc/passwd',False),('https://youtube.com/watch?v=e_4YEmG9KyU&v=aaaaaaaaaaa',False)]:
  page.locator('#url').fill(url);page.locator('#url').press('Enter');check(page.locator('#openVideo').is_visible()==valid)
 check(page.locator('#result').input_value()=='')
 page.locator('#demo').click();check('سلام دنیا' in page.locator('#result').input_value());check('Fiktives' in page.locator('#source').inner_text());check(page.locator('#result').get_attribute('readonly') is not None)
 page.evaluate("Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText:async t=>{window.copiedText=t},readText:async()=> 'https://youtu.be/e_4YEmG9KyU'}})")
 page.locator('#copy').click();check(page.evaluate('window.copiedText')==page.locator('#result').input_value())
 page.locator('#paste').click();check(page.locator('#url').input_value()=='https://youtu.be/e_4YEmG9KyU')
 page.locator('#format').select_option('vtt');
 with page.expect_download() as dl:page.locator('#save').click()
 check(dl.value.suggested_filename=='transcript.vtt');check(Path(dl.value.path()).read_text().startswith('WEBVTT'))
 page.locator('#file').set_input_files({'name':'test.srt','mimeType':'text/plain','buffer':'1\n00:00:00,000 --> 00:00:02,000\nسلام <b>دنیا</b>\n\n2\n00:00:03,000 --> 00:00:04,000\nこんにちは'.encode()});page.wait_for_function("document.getElementById('result').value.includes('こんにちは')")
 check(page.locator('#result').input_value()=='سلام دنیا\n\nこんにちは');check(page.locator('#format option[value=srt]').is_enabled());check(page.locator('#format option[value=vtt]').is_disabled())
 page.locator('#file').set_input_files({'name':'bad.srt','mimeType':'text/plain','buffer':b'no cues'});page.wait_for_function("document.getElementById('resultStatus').classList.contains('error')");check(page.locator('#result').input_value()=='سلام دنیا\n\nこんにちは');
 page.locator('#size').click();check(page.locator('#size').get_attribute('aria-pressed')=='true');page.set_viewport_size({'width':320,'height':850});check(page.evaluate('document.documentElement.scrollWidth <= innerWidth'));page.locator('#size').click()
 page.locator('#reset').click();check(page.locator('#result').input_value()=='');check(page.locator('#copy').is_disabled());check(page.locator('#url').evaluate('(e)=>document.activeElement===e'))
 page.set_viewport_size({'width':1280,'height':900});page.locator('#demo').click();page.screenshot(path='transcriptflow_web_preview.png',full_page=True)
 page.set_viewport_size({'width':390,'height':844});page.locator('#lang').select_option('fa');page.screenshot(path='transcriptflow_mobile_preview.png',full_page=True)
 check(not errors);check(not requests);browser.close()
print(f'{checks} browser checks PASS; no network requests or JS errors')
