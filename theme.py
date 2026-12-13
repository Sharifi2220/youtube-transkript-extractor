"""TranscriptFlow: Sand & Graphite tokens from ErbFlow WORK 0.15."""
from tkinter import ttk
from tkinter import font
from pathlib import Path
import tkinter as tk

PAPER='#F7F3EC'; WHITE='#FFFCF7'; INK='#1E2328'; GREY='#4F5962'; LINE='#C8C1B5'; FOCUS='#245A91'; WARM='#EFE8DC'


def apply(root):
    root.configure(background=PAPER)
    style=ttk.Style(root)
    style.theme_use('clam')
    for name in ('TkDefaultFont','TkTextFont','TkMenuFont','TkHeadingFont'):
        f=font.nametofont(name); f.configure(size=11)
    style.configure('.',background=PAPER,foreground=INK,font='TkDefaultFont')
    style.configure('TFrame',background=PAPER)
    style.configure('TLabel',background=PAPER,foreground=INK)
    style.configure('Muted.TLabel',foreground=GREY)
    style.configure('Card.TFrame',background=WHITE,borderwidth=1,relief='solid')
    style.configure('Card.TLabel',background=WHITE,foreground=INK)
    style.configure('TButton',padding=(12,8),background=WHITE,bordercolor=GREY,foreground=INK)
    style.map('TButton',background=[('disabled',WARM),('active',WARM)],foreground=[('disabled',GREY)],bordercolor=[('focus',FOCUS)])
    style.configure('Primary.TButton',padding=(15,10),background=INK,foreground=WHITE)
    style.map('Primary.TButton',background=[('disabled',WARM),('active','#3A4147')],foreground=[('disabled',GREY),('!disabled',WHITE)],bordercolor=[('focus',FOCUS)])
    style.configure('TEntry',fieldbackground=WHITE,padding=9,bordercolor=GREY)
    style.map('TEntry',bordercolor=[('focus',FOCUS)])
    style.configure('TCombobox',padding=5,fieldbackground=WHITE)
    style.configure('TLabelframe',background=PAPER,bordercolor=LINE)
    style.configure('TLabelframe.Label',background=PAPER,foreground=INK)
    try:
        root._tf_icon=tk.PhotoImage(file=str(Path(__file__).with_name('transcriptflow.png')))
        root.iconphoto(True,root._tf_icon)
    except (tk.TclError,OSError):
        pass
    return style
