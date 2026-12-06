#define AppName "Karnize"
#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif
#define AppPublisher "CriptoRochy"
#define AppURL "https://github.com/CriptoRochy/Karnize"

#ifndef X64Exe
  #ifndef Arm64Exe
    #define X64Exe SourcePath + "karnize.exe"
  #endif
#endif

#ifdef X64Exe
  #if !FileExists(X64Exe)
    #error Build karnize.exe beside this script or pass an explicit X64Exe path.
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
