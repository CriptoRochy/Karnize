#define AppName "Karnize"
#define AppVersion "1.0.0"
#define AppPublisher "CriptoRochy"
#define AppURL "https://github.com/CriptoRochy/Karnize"

; Override these paths if the compiled executables are elsewhere.
; #define X64Exe "C:\build\karnize.exe"
; #define Arm64Exe "C:\build\karnize-windows-arm64.exe"

#ifndef X64Exe
  #if FileExists(SourcePath + "dist\karnize-windows-amd64.exe")
    #define X64Exe SourcePath + "dist\karnize-windows-amd64.exe"
  #elif FileExists(SourcePath + "karnize-windows-amd64.exe")
    #define X64Exe SourcePath + "karnize-windows-amd64.exe"
  #elif FileExists(SourcePath + "karnize.exe")
    #define X64Exe SourcePath + "karnize.exe"
  #elif FileExists(SourcePath + "dist\karnize.exe")
    #define X64Exe SourcePath + "dist\karnize.exe"
  #endif
#endif

#ifndef Arm64Exe
  #if FileExists(SourcePath + "dist\karnize-windows-arm64.exe")
    #define Arm64Exe SourcePath + "dist\karnize-windows-arm64.exe"
  #elif FileExists(SourcePath + "karnize-windows-arm64.exe")
    #define Arm64Exe SourcePath + "karnize-windows-arm64.exe"
  #endif
#endif

#ifdef X64Exe
  #if !FileExists(X64Exe)
    #error X64Exe must point to a compiled Windows x64 executable.
  #endif
  #ifdef Arm64Exe
    #define AppArchitectures "x64compatible or arm64"
  #else
    #define AppArchitectures "x64compatible"
  #endif
#else
  #ifdef Arm64Exe
    #define AppArchitectures "arm64"
  #else
    #error No Karnize executable found. Build karnize.exe beside this script or set X64Exe or Arm64Exe.
  #endif
#endif

#ifdef Arm64Exe
  #if !FileExists(Arm64Exe)
    #error Arm64Exe must point to a compiled Windows ARM64 executable.
  #endif
#endif

[Setup]
AppId=CriptoRochy.Karnize
AppName={#AppName}
AppVersion={#AppVersion}
AppPublisher={#AppPublisher}
AppPublisherURL={#AppURL}
AppSupportURL={#AppURL}/issues
AppUpdatesURL={#AppURL}/releases
DefaultDirName={localappdata}\Programs\Karnize
DefaultGroupName={#AppName}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed={#AppArchitectures}
ArchitecturesInstallIn64BitMode={#AppArchitectures}
OutputDir=dist
OutputBaseFilename=Karnize-{#AppVersion}-Setup
UninstallDisplayIcon={app}\karnize.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; Flags: unchecked

[Files]
#ifdef X64Exe
  #ifdef Arm64Exe
Source: "{#X64Exe}"; DestDir: "{app}"; DestName: "karnize.exe"; Flags: ignoreversion; Check: not IsArm64
  #else
Source: "{#X64Exe}"; DestDir: "{app}"; DestName: "karnize.exe"; Flags: ignoreversion
  #endif
#endif
#ifdef Arm64Exe
Source: "{#Arm64Exe}"; DestDir: "{app}"; DestName: "karnize.exe"; Flags: ignoreversion; Check: IsArm64
#endif

[Icons]
Name: "{group}\Karnize"; Filename: "{app}\karnize.exe"; WorkingDir: "{app}"
Name: "{userdesktop}\Karnize"; Filename: "{app}\karnize.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\karnize.exe"; WorkingDir: "{app}"; Description: "{cm:LaunchProgram,Karnize}"; Flags: nowait postinstall skipifsilent runasoriginaluser
