[Setup]
AppId={{A3B5E922-60B4-4F52-A8B1-D402DF791510}
AppName=RunnerForge
AppVersion=0.2.43
AppVerName=RunnerForge 0.2.43 development
AppPublisher=NightLife
SetupIconFile=..\go\cmd\nsrcgii\assets\runnerforge.ico
DefaultDirName={localappdata}\Programs\RunnerForge
DefaultGroupName=RunnerForge
PrivilegesRequired=lowest
UsePreviousTasks=no
MinVersion=10.0
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir=..\dist
OutputBaseFilename=RunnerForge-Setup-0.2.43
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
UninstallDisplayIcon={app}\RunnerForge.exe
DisableProgramGroupPage=yes

[Files]
Source: "..\go\RunnerForge.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\DEVELOPMENT_STATUS.txt"; DestDir: "{app}"; Flags: ignoreversion

Source: "..\race-packs\*"; DestDir: "{app}\race-packs"; Flags: ignoreversion

[Tasks]
Name: desktopicon; Description: "Create a desktop shortcut"

[Icons]
Name: "{group}\RunnerForge"; Filename: "{app}\RunnerForge.exe"
Name: "{autodesktop}\RunnerForge"; Filename: "{app}\RunnerForge.exe"; Tasks: desktopicon
