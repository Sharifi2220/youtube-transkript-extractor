"""Synthetic event-dispatch tests; run in a real Tk session or Xvfb.
Not physical Windows input, native clipboard across apps, or live YouTube testing.
"""
import tkinter as tk
from app import ExtractorApp
from transcript_core import Cue

root=tk.Tk(); ui=ExtractorApp(root);root.update(); checks=[]
def check(name,condition):
    checks.append(bool(condition));print(('PASS ' if condition else 'FAIL ')+name)
def press(w,pattern):
    w.focus_force();root.update();w.event_generate(pattern,when='now');root.update()
def clip(text):
    root.clipboard_clear();root.clipboard_append(text);root.update()
try:
    w=ui.url_entry; ui.url.set('before SELECT after');w.selection_range(7,13);w.icursor('end');clip('NEW')
    press(w,'<Control-v>');check('Ctrl+V replaces selected range, not insertion cursor',ui.url.get()=='before NEW after')
    press(w,'<Control-a>');check('Ctrl+A selects full URL',ui.url_context._selected()==ui.url.get())
    press(w,'<Control-c>');check('Ctrl+C copies selected URL',root.clipboard_get()==ui.url.get())
    press(w,'<Control-x>');check('Ctrl+X cuts selected URL',ui.url.get()=='')
    press(w,'<Control-v>');check('Ctrl+V restores URL',ui.url.get()=='before NEW after')
    press(w,'<Control-Insert>');press(w,'<Control-a>');clip(' https://youtu.be/e_4YEmG9KyU\r\n')
    press(w,'<<Paste>>');check('virtual paste trims outside whitespace',ui.url.get()=='https://youtu.be/e_4YEmG9KyU')
    clip('bad\nlink');press(w,'<Control-a>');press(w,'<Control-v>');check('multiline URL paste rejected without deletion',ui.url.get()=='https://youtu.be/e_4YEmG9KyU')
    clip('https://www.youtube.com/watch?v=e_4YEmG9KyU');ui.paste_link();check('visible Paste action replaces URL',ui.url.get()==root.clipboard_get())
    press(w,'<Control-a>');w.event_generate('<Button-3>',x=8,y=8,rootx=w.winfo_rootx()+8,rooty=w.winfo_rooty()+8);root.update()
    menu=ui.url_context.menu;check('right-click posts context menu',bool(menu.winfo_ismapped()));check('right-click retains selection',ui.url_context._selected()==ui.url.get());menu.invoke(1);check('menu Copy actually invokes clipboard',root.clipboard_get()==ui.url.get());menu.unpost();root.update()
    press(w,'<Shift-F10>');check('keyboard context menu posts',bool(menu.winfo_ismapped()));menu.unpost();root.update()
    ui.url.set('a🙂ب');press(w,'<Control-a>');press(w,'<Control-c>');check('entry Unicode non-BMP copy',root.clipboard_get()=='a🙂ب')
    text='سلام دنیا\n你好世界\nПривет мир\nनमस्ते दुनिया\n🙂';ui.cues=[Cue(0,1000,text)];ui.text=text;ui._show_preview(text);ui._set_busy(False)
    t=ui.preview;press(t,'<Control-a>');press(t,'<Control-c>');check('readonly preview Ctrl+A/C Unicode',root.clipboard_get()==text)
    clip('should not be inserted');press(t,'<Control-v>');press(t,'<Control-x>');press(t,'<<Paste>>');check('readonly preview resists keyboard and virtual mutation',t.get('1.0','end-1c')==text)
finally:
    root.destroy()
print(f'{sum(checks)}/{len(checks)} dispatched event checks');raise SystemExit(0 if all(checks) else 1)
