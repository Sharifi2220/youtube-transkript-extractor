; Build candidate, NOT tested on Windows or approved for release.
[Setup]
AppId=TranscriptFlow-020-test
AppName=TranscriptFlow
AppVersion=0.2.0-dev
DefaultDirName={localappdata}\Programs\TranscriptFlow\0.2.0-exe
DefaultGroupName=TranscriptFlow 0.2.0
PrivilegesRequired=lowest
MinVersion=10.0
OutputDir=..\installer-output
OutputBaseFilename=TranscriptFlow-0.2.0-dev-Setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
SetupIconFile=..\transcriptflow.ico
UninstallDisplayIcon={app}\YouTubeTranskriptExtractor.exe
LicenseFile=..\LICENSE
[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "german"; MessagesFile: "compiler:Languages\German.isl"
[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; Flags: unchecked
[Files]
Source: "..\dist\YouTubeTranskriptExtractor\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "..\LICENSE"; DestDir: "{app}"
Source: "..\THIRD_PARTY_NOTICES.md"; DestDir: "{app}"
Source: "..\WINDOWS_SETUP.md"; DestDir: "{app}"
[Icons]
Name: "{group}\TranscriptFlow 0.2.0"; Filename: "{app}\YouTubeTranskriptExtractor.exe"; WorkingDir: "{app}"
Name: "{userdesktop}\TranscriptFlow 0.2.0"; Filename: "{app}\YouTubeTranskriptExtractor.exe"; WorkingDir: "{app}"; Tasks: desktopicon
