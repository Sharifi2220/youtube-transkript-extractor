; TranscriptFlow installer. Per user, offline, no administrator rights. Build with builder/build.py
Unicode true
!include MUI2.nsh
!include x64.nsh
!include WinVer.nsh
!include FileFunc.nsh
Name "TranscriptFlow"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\TranscriptFlow"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 64
ManifestDPIAware true
BrandingText "Grätzl Haustechnik Wien · graetzl-haustechnik.at"
VIProductVersion "${VERSION4}"
VIAddVersionKey "ProductName" "TranscriptFlow"
VIAddVersionKey "CompanyName" "Grätzl Haustechnik"
VIAddVersionKey "FileDescription" "TranscriptFlow Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Grätzl Haustechnik Wien"
!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\TranscriptFlow"
!define MUI_ICON "${STAGE}/transcriptflow.ico"
!define MUI_UNICON "${STAGE}/transcriptflow.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "${ART}/welcome.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "${ART}/welcome.bmp"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "TranscriptFlow ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "$(WelcomeText)"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION Launch
!define MUI_FINISHPAGE_LINK "graetzl-haustechnik.at"
!define MUI_FINISHPAGE_LINK_LOCATION "https://graetzl-haustechnik.at/"
!define MUI_COMPONENTSPAGE_NODESC
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "German"
!insertmacro MUI_LANGUAGE "Farsi"
!insertmacro MUI_LANGUAGE "Arabic"
!insertmacro MUI_LANGUAGE "Turkish"
!macro T NAME EN DE FA AR TR
  LangString ${NAME} ${LANG_ENGLISH} "${EN}"
  LangString ${NAME} ${LANG_GERMAN} "${DE}"
  LangString ${NAME} ${LANG_FARSI} "${FA}"
  LangString ${NAME} ${LANG_ARABIC} "${AR}"
  LangString ${NAME} ${LANG_TURKISH} "${TR}"
!macroend
!insertmacro T WelcomeText "A free tool by Grätzl Haustechnik, Vienna.$\r$\n$\r$\nTurn speech into text, captions and chapters. The installation needs no internet, no administrator rights and no account." "Ein kostenloses Werkzeug von Grätzl Haustechnik Wien.$\r$\n$\r$\nAus Sprache werden Text, Untertitel und Kapitel. Die Installation braucht kein Internet, keine Administratorrechte und kein Konto." "ابزاری رایگان از Grätzl Haustechnik وین.$\r$\n$\r$\nگفتار به متن، زیرنویس و فصل تبدیل می‌شود. نصب به اینترنت، دسترسی مدیر یا حساب کاربری نیاز ندارد." "أداة مجانية من Grätzl Haustechnik فيينا.$\r$\n$\r$\nتحويل الكلام إلى نص وترجمات وفصول. لا يحتاج التثبيت إلى إنترنت أو صلاحيات مسؤول أو حساب." "Grätzl Haustechnik Viyana'dan ücretsiz bir araç.$\r$\n$\r$\nKonuşmayı metne, altyazıya ve bölümlere dönüştür. Kurulum internet, yönetici hakkı veya hesap gerektirmez."
!insertmacro T DesktopName "Desktop shortcut" "Desktop-Verknüpfung" "میان‌بر دسکتاپ" "اختصار سطح المكتب" "Masaüstü kısayolu"
!insertmacro T NeedWindows "TranscriptFlow needs 64-bit Windows 10 or 11." "TranscriptFlow benötigt Windows 10 oder 11 mit 64 Bit." "TranscriptFlow به ویندوز ۱۰ یا ۱۱ شصت‌وچهار بیتی نیاز دارد." "يتطلب TranscriptFlow نظام Windows 10 أو 11 بإصدار 64 بت." "TranscriptFlow, 64 bit Windows 10 veya 11 gerektirir."
!insertmacro T AlreadyRuns "The setup is already running." "Das Setup läuft bereits." "برنامهٔ نصب در حال اجراست." "برنامج التثبيت يعمل بالفعل." "Kurulum zaten çalışıyor."
!insertmacro T CloseApp "TranscriptFlow is still open. Close its window, wait two minutes and choose Retry." "TranscriptFlow ist noch geöffnet. Schließe das Fenster, warte zwei Minuten und wähle Wiederholen." "TranscriptFlow هنوز باز است. پنجره‌اش را ببندید، دو دقیقه صبر کنید و دوباره امتحان کنید." "لا يزال TranscriptFlow مفتوحًا. أغلق نافذته وانتظر دقيقتين ثم أعد المحاولة." "TranscriptFlow hâlâ açık. Penceresini kapat, iki dakika bekle ve yeniden dene."
!insertmacro T Testing "Checking the installation …" "Installation wird geprüft …" "نصب بررسی می‌شود …" "جارٍ فحص التثبيت …" "Kurulum denetleniyor …"
!insertmacro T TestFailed "The check failed. Nothing was changed; an existing version stays usable. Details:" "Die Prüfung ist fehlgeschlagen. Es wurde nichts geändert; eine vorhandene Version bleibt nutzbar. Details:" "بررسی ناموفق بود. چیزی تغییر نکرد و نسخهٔ قبلی قابل استفاده است. جزئیات:" "فشل الفحص. لم يتغير شيء ويبقى الإصدار السابق صالحًا. التفاصيل:" "Denetim başarısız. Hiçbir şey değişmedi; mevcut sürüm kullanılabilir. Ayrıntılar:"
!insertmacro T RemoveData "Also delete downloaded speech models and settings?" "Auch geladene Sprachmodelle und Einstellungen löschen?" "مدل‌های زبانی دانلودشده و تنظیمات هم حذف شوند؟" "هل تريد أيضًا حذف نماذج اللغة والإعدادات؟" "İndirilen dil modelleri ve ayarlar da silinsin mi?"
Var Log
Var KeepOpen

Function Launch
  SetOutPath "$INSTDIR\App"
  Exec '"$INSTDIR\App\runtime\pythonw.exe" "$INSTDIR\App\modern_app.py"'
FunctionEnd

Function .onInit
  ${IfNot} ${RunningX64}
  ${OrIfNot} ${AtLeastWin10}
    MessageBox MB_ICONSTOP "$(NeedWindows)" /SD IDOK
    SetErrorLevel 3
    Quit
  ${EndIf}
  System::Call 'kernel32::CreateMutexW(p 0, i 0, w "Local\TranscriptFlowSetup") p .r1 ?e'
  Pop $0
  ${If} $0 = 183
    MessageBox MB_ICONEXCLAMATION "$(AlreadyRuns)" /SD IDOK
    SetErrorLevel 4
    Quit
  ${EndIf}
FunctionEnd

Section "TranscriptFlow" SecMain
  SectionIn RO
  StrCpy $Log "$LOCALAPPDATA\TranscriptFlow\install.log"
  CreateDirectory "$LOCALAPPDATA\TranscriptFlow"
  ; An interrupted earlier run may have left the reserve only.
  ${IfNot} ${FileExists} "$INSTDIR\App\modern_app.py"
  ${AndIf} ${FileExists} "$INSTDIR\App.old\modern_app.py"
    Rename "$INSTDIR\App.old" "$INSTDIR\App"
  ${EndIf}
  RMDir /r "$INSTDIR\App.new"
  SetOutPath "$INSTDIR\App.new"
  ClearErrors
  File /r "${STAGE}/*"
  ${If} ${Errors}
    SetOutPath "$INSTDIR"
    RMDir /r "$INSTDIR\App.new"
    SetErrorLevel 5
    Abort
  ${EndIf}
  WriteUninstaller "$INSTDIR\App.new\Uninstall.exe"
  DetailPrint "$(Testing)"
  nsExec::ExecToStack '"$INSTDIR\App.new\runtime\python.exe" -I -X utf8 "$INSTDIR\App.new\modern_app.py" --self-test --bundle'
  Pop $0
  Pop $1
  FileOpen $2 "$Log" w
  FileWriteUTF16LE /BOM $2 "TranscriptFlow ${VERSION}$\r$\nself-test exit $0$\r$\n$1$\r$\n"
  FileClose $2
  SetOutPath "$INSTDIR"
  ${If} $0 != "0"
    RMDir /r "$INSTDIR\App.new"
    DetailPrint "$1"
    MessageBox MB_ICONSTOP "$(TestFailed)$\r$\n$Log" /SD IDOK
    SetErrorLevel 6
    Abort
  ${EndIf}
  ; Switch by renaming: either the old or the new version is complete at any time.
  RMDir /r "$INSTDIR\App.old"
  StrCpy $KeepOpen 0
  ${If} ${FileExists} "$INSTDIR\App\*.*"
    again:
    ClearErrors
    Rename "$INSTDIR\App" "$INSTDIR\App.old"
    ${If} ${Errors}
      MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(CloseApp)" /SD IDCANCEL IDRETRY again
      RMDir /r "$INSTDIR\App.new"
      SetErrorLevel 7
      Abort
    ${EndIf}
  ${EndIf}
  ClearErrors
  Rename "$INSTDIR\App.new" "$INSTDIR\App"
  ${If} ${Errors}
    Rename "$INSTDIR\App.old" "$INSTDIR\App"
    SetErrorLevel 8
    Abort
  ${EndIf}
  RMDir /r "$INSTDIR\App.old"
  SetOutPath "$INSTDIR\App"
  CreateShortCut "$SMPROGRAMS\TranscriptFlow.lnk" "$INSTDIR\App\runtime\pythonw.exe" '"$INSTDIR\App\modern_app.py"' "$INSTDIR\App\transcriptflow.ico" 0 SW_SHOWNORMAL "" "TranscriptFlow"
  WriteRegStr HKCU "${UNKEY}" "DisplayName" "TranscriptFlow"
  WriteRegStr HKCU "${UNKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNKEY}" "Publisher" "Grätzl Haustechnik"
  WriteRegStr HKCU "${UNKEY}" "URLInfoAbout" "https://graetzl-haustechnik.at/"
  WriteRegStr HKCU "${UNKEY}" "DisplayIcon" "$INSTDIR\App\transcriptflow.ico"
  WriteRegStr HKCU "${UNKEY}" "InstallLocation" "$INSTDIR\App"
  WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\App\Uninstall.exe"'
  WriteRegStr HKCU "${UNKEY}" "QuietUninstallString" '"$INSTDIR\App\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNKEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR\App" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0
  WriteRegDWORD HKCU "${UNKEY}" "EstimatedSize" "$0"
SectionEnd

Section "$(DesktopName)" SecDesktop
  CreateShortCut "$DESKTOP\TranscriptFlow.lnk" "$INSTDIR\App\runtime\pythonw.exe" '"$INSTDIR\App\modern_app.py"' "$INSTDIR\App\transcriptflow.ico" 0 SW_SHOWNORMAL "" "TranscriptFlow"
SectionEnd

Section "Uninstall"
  ; $INSTDIR is the App folder. Refuse any other place.
  ${IfNot} ${FileExists} "$INSTDIR\modern_app.py"
    Abort
  ${EndIf}
  again:
  ClearErrors
  Delete "$INSTDIR\runtime\python314.dll"
  ${If} ${Errors}
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(CloseApp)" /SD IDCANCEL IDRETRY again
    SetErrorLevel 7
    Abort
  ${EndIf}
  SetOutPath "$TEMP"
  RMDir /r "$INSTDIR"
  RMDir "$INSTDIR\.."
  Delete "$SMPROGRAMS\TranscriptFlow.lnk"
  Delete "$DESKTOP\TranscriptFlow.lnk"
  DeleteRegKey HKCU "${UNKEY}"
  MessageBox MB_YESNO|MB_DEFBUTTON2|MB_ICONQUESTION "$(RemoveData)" /SD IDNO IDNO keep
  RMDir /r "$LOCALAPPDATA\TranscriptFlow"
  keep:
SectionEnd
