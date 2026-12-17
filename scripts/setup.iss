; OmniPeek 安装包脚本（Inno Setup 6）
;
; 编译（版本号由 package.ps1 传入，也可手动）：
;   ISCC.exe /DMyAppVersion=0.6.21 scripts\setup.iss
;
; 升级机制：AppId 固定不变，新版 setup 会自动找到旧安装、覆盖升级（不删用户设置）；
; 安装目录固定 {localappdata}\Programs\OmniPeek（每用户安装，不需要管理员权限），
; 所以注册表自启动项跨版本始终有效。
;
; 静默升级（应用内「检查更新」走这条）：OmniPeek-x.y.z-setup.exe /SILENT /CLOSEAPPLICATIONS /RESTARTAPPLICATIONS

#define MyAppName "OmniPeek"
#ifndef MyAppVersion
#define MyAppVersion "0.0.0"
#endif
#define MyAppExeName "OmniPeek.exe"
#define MyAppPublisher "FIVE59"
#define MyAppURL "https://gitee.com/FIVE59/omnipeek"

[Setup]
AppId={{7E1F4C6A-9B3D-4E52-A8F1-C2D60B5A9E34}}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
DefaultDirName={autopf}\{#MyAppName}
DisableProgramGroupPage=yes
; 输出到仓库根的 release\，文件名 OmniPeek-<版本>-setup.exe
OutputDir=..\release
OutputBaseFilename=OmniPeek-{#MyAppVersion}-setup
Compression=lzma2/max
SolidCompression=yes
ArchitecturesInstallIn64BitMode=x64compatible
; 每用户安装：免管理员、目录在 %LOCALAPPDATA%\Programs
PrivilegesRequired=lowest
; 覆盖升级时若 OmniPeek 正在运行，提示关闭后继续
CloseApplications=yes
RestartApplications=no
WizardStyle=modern
SetupIconFile=..\app\build\windows\icon.ico
UninstallDisplayName={#MyAppName} 空格快速预览
UninstallDisplayIcon={app}\{#MyAppExeName}
; 卸载时不删用户设置（%APPDATA%\OmniPeek 与日志，保留）

[Languages]
; 中文向导（语言文件是 Inno Setup 非官方附加包，机器上没有时回退英文默认界面）
#if FileExists(CompilerPath + "Languages\ChineseSimplified.isl")
Name: "chinesesimplified"; MessagesFile: "compiler:Languages\ChineseSimplified.isl"
#endif

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式(&D)"; GroupDescription: "附加："; Flags: unchecked

[Files]
Source: "..\app\bin\omnipeek.exe"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: replacesameversion
Source: "..\scripts\release-readme.txt"; DestDir: "{app}"; DestName: "README.txt"; Flags: replacesameversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: replacesameversion
Source: "..\NOTICE"; DestDir: "{app}"; Flags: skipifsourcedoesntexist replacesameversion
Source: "..\THIRD-PARTY-NOTICES.md"; DestDir: "{app}"; Flags: skipifsourcedoesntexist replacesameversion
Source: "..\licenses\*"; DestDir: "{app}\licenses"; Flags: recursesubdirs skipifsourcedoesntexist replacesameversion

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "运行 {#MyAppName}"; Flags: nowait postinstall skipifsilent

[UninstallDelete]
; 更新缓存可随手清掉（设置不在这，不受影响）
Type: filesandordirs; Name: "{localappdata}\OmniPeek\update"
