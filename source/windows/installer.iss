#ifndef ExePath
  #define ExePath "itzStats.exe"
#endif
#ifndef BuildVersion
  #define BuildVersion "0.6.17"
#endif
[Setup]
AppId={{11E64044-84B8-4D05-A59D-C2534986A2F0}
AppName=itzStats
AppVersion={#BuildVersion}
AppPublisher=itzdruckt
DefaultDirName={localappdata}\Programs\itzStats
DefaultGroupName=itzStats
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
OutputBaseFilename=itzStats-{#BuildVersion}-Setup-x64
SetupIconFile=app.ico
UninstallDisplayIcon={app}\itzStats.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
AppMutex=Local\itzStats01
CloseApplications=yes
RestartApplications=no
[Languages]
Name: "german"; MessagesFile: "compiler:Languages\German.isl"
[Tasks]
Name: "desktopicon"; Description: "Desktop-Verknüpfung erstellen"; Flags: unchecked
[Files]
Source: "{#ExePath}"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\THIRD-PARTY-LICENSES.txt"; DestDir: "{app}"; DestName: "Lizenzen.txt"; Flags: ignoreversion
[Icons]
Name: "{group}\itzStats"; Filename: "{app}\itzStats.exe"
Name: "{autodesktop}\itzStats"; Filename: "{app}\itzStats.exe"; Tasks: desktopicon
[Run]
Filename: "{app}\itzStats.exe"; Description: "itzStats starten"; Flags: nowait postinstall skipifsilent
[Code]
const RunKey = 'Software\Microsoft\Windows\CurrentVersion\Run';
procedure CurStepChanged(CurStep: TSetupStep);
var OldPath: String;
begin
  if CurStep = ssPostInstall then
    if RegQueryStringValue(HKCU, RunKey, 'itzStats', OldPath) and (OldPath <> '') then
      RegWriteStringValue(HKCU, RunKey, 'itzStats', '"' + ExpandConstant('{app}\itzStats.exe') + '" --tray');
end;
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var OldPath: String;
begin
  if CurUninstallStep = usUninstall then
    if RegQueryStringValue(HKCU, RunKey, 'itzStats', OldPath) then
      if CompareText(OldPath, '"' + ExpandConstant('{app}\itzStats.exe') + '" --tray') = 0 then
        RegDeleteValue(HKCU, RunKey, 'itzStats');
end;
