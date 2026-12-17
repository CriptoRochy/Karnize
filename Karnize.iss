; From the project root in PowerShell, build the executable before compiling:
; $env:CGO_ENABLED = "0"
; go build -trimpath -ldflags "-H windowsgui" -o .\build\Karnize-dev.exe ./cmd/karnize

#define MyAppName "Karnize"
#ifndef MyAppVersion
  #define MyAppVersion "1.0.0"
#endif
#define MyAppExeName "Karnize-dev.exe"
#ifndef KarnizeExe
  #define KarnizeExe SourcePath + "build\Karnize-dev.exe"
#endif
#ifndef KarnizeIcon
  #define KarnizeIcon SourcePath + "Karnize.ico"
#endif

[Setup]
AppId={{894E0C41-CF5F-4EB5-9AFD-F13A8C0630DA}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher=CriptoRochy
AppPublisherURL=https://github.com/CriptoRochy/Karnize
DefaultDirName={localappdata}\Programs\{#MyAppName}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
LicenseFile=LICENSE
SetupIconFile={#KarnizeIcon}
OutputDir=dist
OutputBaseFilename=Karnize-{#MyAppVersion}-Setup-x64
UninstallDisplayIcon={app}\Karnize.ico
WizardStyle=modern dynamic

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "regional\launcher.mjs"; DestDir: "{app}\regional"; Flags: ignoreversion
Source: "regional\package.json"; DestDir: "{app}\regional"; Flags: ignoreversion
Source: "dist\regional\node_modules\*"; DestDir: "{app}\regional\node_modules"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "regional\package-lock.json"; DestDir: "{app}\regional"; Flags: ignoreversion
Source: "docs\LICENSE-tailscale-wf"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#KarnizeIcon}"; DestDir: "{app}"; DestName: "Karnize.ico"; Flags: ignoreversion
Source: "{#KarnizeExe}"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\Karnize.ico"; Parameters: "--open-panel"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\Karnize.ico"; Parameters: "--open-panel"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Parameters: "--open-panel"; Description: "{cm:LaunchProgram,{#MyAppName}}"; Flags: postinstall nowait skipifsilent

[Code]
function InitializeUninstall(): Boolean;
var
  QueryResult, RecoveryResult: Integer;
  Recovery: String;
begin
  Result := False;
  if not Exec(ExpandConstant('{sys}\sc.exe'), 'query KarnizeDeviceRouter',
    '', SW_HIDE, ewWaitUntilTerminated, QueryResult) then
    Exit;
  if QueryResult = 1060 then
  begin
    Result := True;
    Exit;
  end;
  if QueryResult <> 0 then
    Exit;

  if SuppressibleMsgBox('Remove Karnize system routing and restore ordinary network routes?',
    mbConfirmation, MB_YESNO, IDNO) <> IDYES then
    Exit;

  Recovery := ExpandConstant('{commonpf64}\Karnize System Router\Karnize-Recover.exe');
  if FileExists(Recovery) and
    ShellExec('runas', Recovery, '--remove-system-router', '',
      SW_SHOWNORMAL, ewWaitUntilTerminated, RecoveryResult) and (RecoveryResult = 0) then
    Result := True
  else
    SuppressibleMsgBox('Run system-router.ps1 -Disable in an administrator terminal before uninstalling.',
      mbError, MB_OK, IDOK);
end;
