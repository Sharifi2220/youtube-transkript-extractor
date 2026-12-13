"""Synthetic Windows-style GUI context menu verification (no internet, no real media)."""
import sys
import tempfile
from pathlib import Path
from unittest.mock import patch
import tkinter as tk

import app
from transcript_core import Cue

root = tk.Tk()
ui = app.ExtractorApp(root)
root.update()
checks = []

def check(label, condition):
    checks.append(bool(condition))
    print(("PASS " if condition else "FAIL ") + label)

try:
    check("new version", "v0.2.0" in root.title())
    check("url context menu", [ui.link_context.menu.entrycget(i, "label") for i in (0,1,2,4)]
          == ["Ausschneiden", "Kopieren", "Einfügen", "Alles markieren"])
    check("preview context menu", [ui.preview_context.menu.entrycget(i, "label") for i in (0,2,3)]
          == ["Kopieren", "Alles markieren", "Gesamten Text kopieren"])
    ui.url.set("alpha beta")
    ui.url_entry.selection_range(0, 5)
    ui.link_context.copy()
    check("selected link copy", root.clipboard_get() == "alpha")
    ui.link_context.cut()
    check("selected link cut", ui.url.get() == " beta" and root.clipboard_get() == "alpha")
    ui.url_entry.icursor(0)
    ui.link_context.paste()
    check("link paste", ui.url.get() == "alpha beta")
    ui.link_context.select_all()
    check("link select all", ui.url_entry.selection_present() and ui.link_context._selected() == "alpha beta")
    ui.link_context._set_states()
    check("entry menu enables copy cut paste", all(ui.link_context.menu.entrycget(s, "state") == "normal" for s in (0,1,2)))
    ui.url_entry.selection_clear()
    ui.link_context._set_states()
    check("entry menu disables empty selection cut copy", ui.link_context.menu.entrycget(0,"state") == "disabled" and ui.link_context.menu.entrycget(1,"state") == "disabled")
    root.clipboard_clear()
    ui.link_context.paste()
    check("empty clipboard handled", ui.url.get() == "alpha beta")
    # Ensure native shortcut bindings exist for keyboard users.
    bind = ui.url_entry.bind_class(ui.url_entry.bindtags()[0], "<KeyPress>") or ""
    check("Ctrl+V is bound", bool(bind))
    check("Shift+F10 bound", bool(ui.url_entry.bind_class(ui.url_entry.bindtags()[0], "<Shift-F10>")))
    ui.cues = [Cue(0,1000,"Hallo Grüße سلام")]
    ui.text = "Hallo Grüße سلام\nzweite Zeile"
    ui._show_preview(ui.text)
    ui._set_busy(False)
    root.update()
    check("preview stays readonly", str(ui.preview.cget("state")) == "disabled")
    ui.preview_context.select_all()
    check("readonly select all", bool(ui.preview.tag_ranges("sel")))
    ui.preview_context.copy()
    check("readonly selected copy", root.clipboard_get() == ui.text)
    ui.preview.tag_remove("sel", "1.0", "end")
    ui.preview_context._set_states()
    check("readonly disables selection copy", ui.preview_context.menu.entrycget("Kopieren", "state") == "disabled")
    ui.preview_context.copy_all()
    check("readonly copy all", root.clipboard_get() == ui.text)
    check("no edit commands on preview", [ui.preview_context.menu.entrycget(i, "label") for i in (0, 2, 3)] == ["Kopieren", "Alles markieren", "Gesamten Text kopieren"] and ui.preview_context.menu.index("end") == 3)
    check("copy button visible above preview", ui.copy_button.winfo_manager() == "pack" and ui.copy_button.winfo_y() < ui.preview.winfo_y() + ui.preview.master.winfo_y())
    check("Markdown button enabled", str(ui.markdown_button.cget("state")) == "normal")
    with tempfile.TemporaryDirectory() as d:
        file = Path(d) / "notes.md"
        with patch.object(app.filedialog, "asksaveasfilename", return_value=str(file)):
            ui.save_markdown()
        check("Markdown with Unicode", file.exists() and file.read_text(encoding="utf-8").startswith("# Transkript\n\nHallo Grüße سلام"))
        with patch.object(app.filedialog, "asksaveasfilename", return_value=str(file)),patch.object(app.messagebox,"askyesno",return_value=False):
            ui.save_markdown()
        check("Markdown no-overwrite respected", file.read_text(encoding="utf-8").startswith("# Transkript\n\nHallo"))
    ui.preview_context.cut()
    ui.preview_context.paste()
    check("readonly remains unmodified", ui.preview.get("1.0", "end-1c") == ui.text)
finally:
    root.destroy()
print(f"{sum(checks)}/{len(checks)} context/UI smoke checks")
sys.exit(0 if all(checks) else 1)
