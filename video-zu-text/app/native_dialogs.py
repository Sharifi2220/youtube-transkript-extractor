"""Native Windows dialogs through ctypes. No Tcl/Tk needed, sharp on high-DPI screens."""
from __future__ import annotations
import os

MEDIA = '*.mp3;*.wav;*.mp4;*.m4a;*.webm;*.flac;*.ogg;*.opus;*.aac;*.wma;*.mkv;*.mov'


def _owner(user32):
    """Invisible topmost owner, so a dialog never opens behind the program window.

    The browser window is deliberately not used as owner: if this process were ended
    while a dialog is open, that window would stay disabled.
    """
    from ctypes import wintypes
    user32.CreateWindowExW.restype = wintypes.HWND
    user32.CreateWindowExW.argtypes = [wintypes.DWORD, wintypes.LPCWSTR, wintypes.LPCWSTR, wintypes.DWORD] + [wintypes.INT] * 4 + [wintypes.HWND, wintypes.HMENU, wintypes.HINSTANCE, wintypes.LPVOID]
    hwnd = user32.CreateWindowExW(0x8 | 0x80, 'STATIC', 'TranscriptFlow', 0x80000000, 200, 200, 0, 0, None, None, None, None)
    if hwnd:
        user32.SetForegroundWindow.argtypes = [wintypes.HWND]
        user32.SetForegroundWindow(hwnd)
    return hwnd


def _sharp(user32):
    import ctypes
    try:
        user32.SetProcessDpiAwarenessContext(ctypes.c_void_p(-4))
    except (AttributeError, OSError):
        pass


def open_media_file(title):
    if os.name != 'nt':
        raise RuntimeError('Dateiauswahl benötigt Windows.')
    import ctypes
    from ctypes import wintypes
    user32 = ctypes.WinDLL('user32', use_last_error=True)
    comdlg = ctypes.WinDLL('comdlg32', use_last_error=True)
    _sharp(user32)

    class OpenFileName(ctypes.Structure):
        _fields_ = [('lStructSize', wintypes.DWORD), ('hwndOwner', wintypes.HWND), ('hInstance', wintypes.HINSTANCE),
                    ('lpstrFilter', wintypes.LPCWSTR), ('lpstrCustomFilter', wintypes.LPWSTR), ('nMaxCustFilter', wintypes.DWORD),
                    ('nFilterIndex', wintypes.DWORD), ('lpstrFile', wintypes.LPWSTR), ('nMaxFile', wintypes.DWORD),
                    ('lpstrFileTitle', wintypes.LPWSTR), ('nMaxFileTitle', wintypes.DWORD), ('lpstrInitialDir', wintypes.LPCWSTR),
                    ('lpstrTitle', wintypes.LPCWSTR), ('Flags', wintypes.DWORD), ('nFileOffset', wintypes.WORD),
                    ('nFileExtension', wintypes.WORD), ('lpstrDefExt', wintypes.LPCWSTR), ('lCustData', wintypes.LPARAM),
                    ('lpfnHook', ctypes.c_void_p), ('lpTemplateName', wintypes.LPCWSTR), ('pvReserved', ctypes.c_void_p),
                    ('dwReserved', wintypes.DWORD), ('FlagsEx', wintypes.DWORD)]
    path = ctypes.create_unicode_buffer(32768)
    pattern = ctypes.create_unicode_buffer('Audio / Video\0' + MEDIA + '\0\0')
    o = OpenFileName()
    o.lStructSize = ctypes.sizeof(o)
    o.hwndOwner = _owner(user32)
    o.lpstrFilter = ctypes.cast(pattern, wintypes.LPCWSTR)
    o.nFilterIndex = 1
    o.lpstrFile = ctypes.cast(path, wintypes.LPWSTR)
    o.nMaxFile = len(path)
    o.lpstrTitle = title
    o.Flags = 0x80000 | 0x1000 | 0x800 | 0x8 | 0x4  # explorer, file/path must exist, keep cwd, no read-only box
    comdlg.GetOpenFileNameW.argtypes = [ctypes.POINTER(OpenFileName)]
    comdlg.GetOpenFileNameW.restype = wintypes.BOOL
    if comdlg.GetOpenFileNameW(ctypes.byref(o)):
        return path.value
    code = comdlg.CommDlgExtendedError()
    if code:
        raise RuntimeError(f'Dateiauswahl nicht verfügbar (Windows-Code {code:#x}).')
    return ''


def ask_yes_no(title, text):
    if os.name != 'nt':
        raise RuntimeError('Bestätigung benötigt Windows.')
    import ctypes
    user32 = ctypes.WinDLL('user32')
    _sharp(user32)
    # Yes/No, question icon, topmost, foreground.
    return user32.MessageBoxW(None, ctypes.c_wchar_p(text), ctypes.c_wchar_p(title), 0x4 | 0x20 | 0x40000 | 0x10000) == 6
