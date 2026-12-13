@echo off
setlocal
cd /d "%~dp0"
rem The installation is explicit and per-user; no elevation, no policy bypass.
where py >nul 2>nul
if not errorlevel 1 (
  py -3 -c "import sys,tkinter;sys.exit(0 if sys.version_info >= (3,11) else 1)" >nul 2>nul
  if not errorlevel 1 (
    py -3 "%~dp0setup_windows.py"
    if errorlevel 1 goto failed
    goto finished
  )
)
where python >nul 2>nul
if not errorlevel 1 (
  python -c "import sys,tkinter;sys.exit(0 if sys.version_info >= (3,11) else 1)" >nul 2>nul
  if not errorlevel 1 (
    python "%~dp0setup_windows.py"
    if errorlevel 1 goto failed
    goto finished
  )
)
echo Python 3.11+ with Tk is required. Install official Python 3.13 for this user?
choice /C YN /M "Install Python via Windows Package Manager"
if errorlevel 2 goto missing
where winget >nul 2>nul
if errorlevel 1 goto missing
winget install --id Python.Python.3.13 --exact --scope user --source winget --interactive
if errorlevel 1 goto missing
echo Python setup finished. Close this window and run SETUP_WINDOWS.cmd again.
pause
exit /b 0
:missing
echo Install Python with Tcl/Tk from https://www.python.org/downloads/windows/ then run setup again.
pause
exit /b 1
:failed
echo Setup failed. See the message above; previous installations are unchanged.
pause
exit /b 1
:finished
pause
exit /b 0
