; From the project root in PowerShell, build the executable before compiling:
; $env:CGO_ENABLED = "0"
; go build -trimpath -ldflags "-H windowsgui" -o .\build\Karnize-dev.exe ./cmd/karnize

#define MyAppName "Karnize"
#define MyAppVersion "1.0.0"
#define MyAppExeName "Karnize-dev.exe"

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
SetupIconFile=Karnize.ico
OutputDir=dist
OutputBaseFilename=Karnize-Setup-x64
UninstallDisplayIcon={app}\Karnize.ico
WizardStyle=modern dynamic

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "Karnize.ico"; DestDir: "{app}"; Flags: ignoreversion
Source: "build\{#MyAppExeName}"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\Karnize.ico"; Parameters: "--open-panel"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\Karnize.ico"; Parameters: "--open-panel"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Parameters: "--open-panel"; Description: "{cm:LaunchProgram,{#MyAppName}}"; Flags: postinstall nowait skipifsilent
