# Windows setup — v0.2.0-dev test candidate

## Install on Windows 10/11
1. Extract the entire ZIP into a folder; do not start inside the ZIP preview.
2. Double-click `SETUP_WINDOWS.cmd`. With Python 3.11+ and Tk installed, accept the prompt. If Python is missing, the script can offer an interactive Python 3.13 installation through Windows Package Manager; rerun setup afterward. No administrator rights or execution-policy change is requested. Internet is required for Python (if needed) and the existing pinned yt-dlp package and its dependencies.
3. Launch **TranscriptFlow 0.2.0-dev** from the desktop or Start menu. This version installs into `%LOCALAPPDATA%\Programs\TranscriptFlow\0.2.0-dev`; your previous app and desktop shortcut remain intact. Check the version in the title bar.
4. If YouTube reports JavaScript/runtime issues, use the official [Deno installation instructions](https://docs.deno.com/runtime/getting_started/installation/) and [yt-dlp EJS guide](https://github.com/yt-dlp/yt-dlp/wiki/EJS). Deno is not bundled. Setup offers an optional interactive Winget installation if Deno is missing. A compatible user-supplied `deno.exe` next to installed `app.py` is also supported. No remote EJS components are enabled by this application.
5. Local audio/video transcription still requires a separately installed Whisper/PyTorch environment, FFmpeg and cached multilingual `base.pt`; use the Whisper-Python selector. No automatic model or media downloads.

This is a source-based guided setup, **not a compiled/signed Setup.exe**. Windows execution and a clean-machine test remain outstanding. If blocked by a managed-device policy, do not bypass it. The original source-mode `INSTALL_WINDOWS.bat` / `START_WINDOWS.bat` are retained as alternatives.

### Remove this version
After closing the program, delete only its versioned installation folder and its two version-specific shortcuts if desired. First preserve any local transcript output within that folder. Nothing in older versions is changed by the installer. No registry or system PATH edits are made by our Python installer; optional upstream Python installation is separate.

### Language support
Available YouTube subtitle tracks in any language are listed, not restricted to German/English. UTF-8/UTF-16/UTF-32 text, RTL characters and CJK data are preserved in exports. For old SRT files choose the explicit encoding before opening (e.g. cp1256 Arabic/Persian legacy, cp1251 Cyrillic, gb18030 Chinese, shift_jis Japanese, cp949 Korean). A fallback is marked; it does not detect every legacy encoding. The interface itself is still German with German Paste label. Right-to-left visual shaping and non-Latin physical Windows keyboard behavior must be checked on Windows. Local Whisper accuracy and online availability vary by language, video, and model.

### Windows acceptance checklist
- Install in a fresh non-admin Windows account with no project Python; verify the optional Python route, dependency installation, shortcuts, version, previous-installation preservation and failed-install recovery.
- Physical mouse right-click and keyboard Ctrl+A/C/V/X on German, English and Persian layouts; Ctrl+Insert/Shift+Insert and Shift+F10. Test cross-application clipboard with Notepad and browser, selecting/replacing partial text, no duplicate paste, and AltGr typing. Confirm read-only preview stays read-only.
- Run all unit and GUI smoke scripts in a graphical desktop session. Check 100% and 150% display scaling, Persian/Arabic mixed RTL text, Chinese/Japanese and supplementary Unicode glyphs.
- Test accessible YouTube captions in multiple languages, manually selected track, no-caption error, and optional separately authorized Whisper local input. No media download fallback.
- Only then consider a signed standalone installer, with dependency/license review, clean-machine tests, versioned artifacts, and explicit release approval.

### Future standalone Setup.exe (developer recipe)
The `installer/` directory contains an experimental Windows-only PyInstaller + Inno Setup recipe. It is not a built installer. Developers may create an isolated `.build-venv`, install the pinned app dependency and a reviewed compatible PyInstaller version, install Inno Setup 6, and run `installer/BUILD_WINDOWS_EXE.cmd`. The frozen GUI does not require user Python for caption retrieval, but Deno remains separate and local ASR still needs a user-selected external Whisper Python. Review the exact dependency license inventory, reproducibility, antivirus/signing and clean-machine tests before distributing the EXE. The recipe has not been run or compiled here.
