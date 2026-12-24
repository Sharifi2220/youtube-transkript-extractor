"""Render the setup side image from the original logo."""
import base64
from pathlib import Path
from playwright.sync_api import sync_playwright
from PIL import Image
H=Path(__file__).parent; svg=base64.b64encode((H.parent.parent/'app/graetzl-logo.svg').read_bytes()).decode()
html=f'''<style>body{{margin:0;width:164px;height:314px;background:#1e2328;font-family:Barlow,"Segoe UI",sans-serif;color:#fafaf8;position:relative}}img{{width:120px;position:absolute;left:22px;top:26px}}b{{position:absolute;left:22px;top:196px;font-size:21px;line-height:1.15;width:125px}}span{{position:absolute;left:22px;bottom:22px;font-size:11px;color:#d8d2c7}}i{{position:absolute;left:0;bottom:0;height:6px;width:100%;background:linear-gradient(90deg,#d8412a 50%,#2166b1 50%)}}</style><img src="data:image/svg+xml;base64,{svg}"><b>Technik,<br>die hält.</b><span>Grätzl Smart Tools</span><i></i>'''
with sync_playwright() as p:
    b=p.chromium.launch(executable_path='/usr/bin/google-chrome',args=['--no-sandbox']);g=b.new_page(viewport={'width':164,'height':314},device_scale_factor=2);g.set_content(html);g.screenshot(path='/tmp/w.png');b.close()
Image.open('/tmp/w.png').convert('RGB').save(H/'welcome.bmp')
