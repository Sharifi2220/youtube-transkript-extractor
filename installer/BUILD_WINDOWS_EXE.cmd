@echo off
setlocal
cd /d "%~dp0.."
echo Developer build only. Requires an isolated Windows build environment with Python, PyInstaller, yt-dlp and Inno Setup 6 installed.
echo Do not distribute binaries until all bundled dependency licenses and clean Windows tests have been checked.
if not exist ".build-venv\Scripts\python.exe" (
  echo Create .build-venv and install requirements.txt and a reviewed PyInstaller version first.
  exit /b 1
)
if exist "dist\YouTubeTranskriptExtractor" (
  echo Existing build directory preserved. Move it before building again.
  exit /b 1
)
".build-venv\Scripts\python.exe" -m unittest discover -s tests -v
if errorlevel 1 exit /b 1
".build-venv\Scripts\python.exe" -m PyInstaller --noconfirm --onedir --windowed --icon transcriptflow.ico --add-data "transcriptflow.png:." --name YouTubeTranskriptExtractor --collect-all yt_dlp --collect-all yt_dlp_ejs --copy-metadata yt-dlp --add-data "local_asr.py:." --add-data "transcript_core.py:." app.py
if errorlevel 1 exit /b 1
if not defined ISCC set "ISCC=%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe"
if not exist "%ISCC%" (
  echo Set ISCC to the installed Inno Setup compiler path and compile installer\YouTubeTranskriptExtractor.iss.
  exit /b 1
)
"%ISCC%" "installer\YouTubeTranskriptExtractor.iss"
if errorlevel 1 exit /b 1
echo Build created in installer-output. NOT signed or approved for distribution.
