"""Widget-local clipboard handling, including Windows non-Latin key layouts."""
from __future__ import annotations
import tkinter as tk
from tkinter import ttk


def shortcut_action(keysym, keycode, state, windows=False):
    # AltGr is commonly reported as Ctrl+Alt; never consume it.
    if not state & 0x4 or state & (0x8 | 0x20000):
        return None
    if keysym.lower() in {'a','c','x','v'}:
        return keysym.lower()
    if windows:
        return {65:'a',67:'c',88:'x',86:'v'}.get(keycode)
    return None


class ContextMenu:
    def __init__(self, widget, *, readonly=False, single_line=False):
        if not isinstance(widget, (tk.Entry, ttk.Entry, tk.Text)):
            raise TypeError('Unsupported widget')
        self.widget, self.readonly, self.single_line = widget, readonly, single_line
        self.windows = widget.tk.call('tk','windowingsystem') == 'win32'
        self.menu = tk.Menu(widget, tearoff=False)
        widget.configure(exportselection=False)
        if not readonly:
            self.menu.add_command(label='Ausschneiden', accelerator='Ctrl+X', command=self.cut)
        self.menu.add_command(label='Kopieren', accelerator='Ctrl+C', command=self.copy)
        if not readonly:
            self.menu.add_command(label='Einfügen', accelerator='Ctrl+V', command=self.paste)
        self.menu.add_separator()
        self.menu.add_command(label='Alles markieren', accelerator='Ctrl+A', command=self.select_all)
        if readonly:
            self.menu.add_command(label='Gesamten Text kopieren', command=self.copy_all)
        # A dedicated binding tag runs before Tk's class defaults, for both
        # native key events and virtual clipboard commands (no global hooks).
        tag = 'YTXClipboard:' + str(widget)
        widget.bindtags((tag, *widget.bindtags()))
        for pattern, callback in {'<KeyPress>':self.keypress,
            '<<Copy>>':self.wrap(self.copy), '<<Cut>>':self.wrap(self.cut),
            '<<Paste>>':self.wrap(self.paste), '<<SelectAll>>':self.wrap(self.select_all),
            '<Control-Insert>':self.wrap(self.copy), '<Shift-Insert>':self.wrap(self.paste),
            '<Shift-Delete>':self.wrap(self.cut), '<Button-3>':self.popup,
            '<Shift-F10>':self.keyboard_popup, '<Menu>':self.keyboard_popup}.items():
            widget.bind_class(tag, pattern, callback)

    @staticmethod
    def wrap(fn):
        def callback(event):
            fn(); return 'break'
        return callback

    def keypress(self,event):
        action=shortcut_action(event.keysym,event.keycode,event.state,self.windows)
        if action:
            {'a':self.select_all,'c':self.copy,'x':self.cut,'v':self.paste}[action]()
            return 'break'

    def _text(self): return isinstance(self.widget,tk.Text)
    def _selected(self):
        w=self.widget
        try:
            if self._text(): return w.get('sel.first','sel.last')
            if w.selection_present():
                # Tcl indices (not Python codepoint indices) also handle non-BMP text.
                return str(w.tk.call('string','range',w.get(),w.index('sel.first'),w.index('sel.last')-1))
        except tk.TclError: pass
        return ''

    def _writable(self):
        if self.readonly: return False
        if isinstance(self.widget,ttk.Entry): return self.widget.instate(('!disabled','!readonly'))
        return str(self.widget.cget('state'))=='normal'

    def _clipboard(self,value):
        try:
            self.widget.clipboard_clear(); self.widget.clipboard_append(value)
            self.widget.update_idletasks(); return True
        except tk.TclError: return False

    def copy(self):
        value=self._selected()
        if value: self._clipboard(value)

    def copy_all(self):
        value=self.widget.get('1.0','end-1c') if self._text() else self.widget.get()
        if value: self._clipboard(value)

    def cut(self):
        if self._writable() and (value:=self._selected()) and self._clipboard(value):
            self.widget.delete('sel.first','sel.last')

    def paste(self):
        if not self._writable(): return
        w=self.widget
        try: value=w.clipboard_get()
        except tk.TclError: return
        if self.single_line:
            value=value.strip()
            if any(c in value for c in '\r\n\t'): return
        if not value: return
        if self._text():
            if self._selected():
                pos=w.index('sel.first'); w.delete('sel.first','sel.last'); w.mark_set('insert',pos)
            w.insert('insert',value)
        else:
            if w.selection_present():
                pos=w.index('sel.first'); w.delete('sel.first','sel.last'); w.icursor(pos)
            w.insert('insert',value)
        w.focus_set()

    def select_all(self):
        w=self.widget
        if self._text():
            w.tag_add('sel','1.0','end-1c'); w.mark_set('insert','1.0')
        else: w.selection_range(0,'end'); w.icursor('end')
        w.focus_set()

    def _set_states(self):
        selected=bool(self._selected())
        self.menu.entryconfigure('Kopieren',state='normal' if selected else 'disabled')
        if not self.readonly:
            self.menu.entryconfigure('Ausschneiden',state='normal' if self._writable() and selected else 'disabled')
            try: can_paste=bool(self.widget.clipboard_get())
            except tk.TclError: can_paste=False
            self.menu.entryconfigure('Einfügen',state='normal' if self._writable() and can_paste else 'disabled')
        else:
            self.menu.entryconfigure('Gesamten Text kopieren',state='normal' if self.widget.get('1.0','end-1c') else 'disabled')

    _update_menu=_set_states

    def _popup_at(self,x,y):
        self.widget.focus_set(); self._set_states()
        try: self.menu.tk_popup(x,y)
        finally: self.menu.grab_release()
        return 'break'

    def popup(self,event): return self._popup_at(event.x_root,event.y_root)
    def keyboard_popup(self,event): return self._popup_at(self.widget.winfo_rootx()+18,self.widget.winfo_rooty()+18)
