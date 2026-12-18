; zuNoteIT installer, built with Inno Setup 6.3 or newer (https://jrsoftware.org/isinfo.php).
;
; From the project folder:
;   go build -trimpath -ldflags "-H=windowsgui -X main.version=0.2.0" -o dist\zunoteit-windows-amd64.exe .
;   ISCC.exe installer\zunoteit.iss
; The result is installer\Output\zuNoteIT-Setup.exe. Releases on GitHub build it automatically.

#ifndef MyAppVersion
  #define MyAppVersion "0.2.0"
#endif
#ifndef SourceExe
  #define SourceExe "..\dist\zunoteit-windows-amd64.exe"
#endif

[Setup]
AppId={{8DB24173-C361-477E-9F76-666F2F518FC6}
AppName=zuNoteIT
AppVersion={#MyAppVersion}
AppVerName=zuNoteIT {#MyAppVersion}
AppPublisher=dubroit
; Installs for the current user without an administrator prompt by default.
; The first screen offers "for all users" (then {autopf} is Program Files).
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
DefaultDirName={autopf}\zuNoteIT
; The folder page is shown, so any drive or folder can be chosen.
DisableDirPage=no
DisableProgramGroupPage=yes
UsePreviousAppDir=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir=Output
OutputBaseFilename=zuNoteIT-Setup
SetupIconFile=..\assets\zunoteit.ico
UninstallDisplayIcon={app}\zunoteit.exe
UninstallDisplayName=zuNoteIT
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
ShowLanguageDialog=auto

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "ukrainian"; MessagesFile: "compiler:Languages\Ukrainian.isl"

[CustomMessages]
english.AutoStart=Start zuNoteIT with Windows
english.Firewall=Allow zuNoteIT through Windows Firewall on private networks (needs administrator rights)
english.DeleteData=Also delete zuNoteIT settings and the saved note?%n%nFiles you received are kept.
russian.AutoStart=Запускать zuNoteIT вместе с Windows
russian.Firewall=Разрешить zuNoteIT в брандмауэре Windows для частных сетей (нужны права администратора)
russian.DeleteData=Удалить также настройки zuNoteIT и сохранённую заметку?%n%nПринятые файлы останутся.
ukrainian.AutoStart=Запускати zuNoteIT разом із Windows
ukrainian.Firewall=Дозволити zuNoteIT у брандмауері Windows для приватних мереж (потрібні права адміністратора)
ukrainian.DeleteData=Видалити також налаштування zuNoteIT і збережену нотатку?%n%nОтримані файли залишаться.

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked
Name: "autostart"; Description: "{cm:AutoStart}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked
Name: "firewall"; Description: "{cm:Firewall}"; GroupDescription: "{cm:AdditionalIcons}"; Check: IsAdminInstallMode

[Files]
Source: "{#SourceExe}"; DestDir: "{app}"; DestName: "zunoteit.exe"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\zuNoteIT"; Filename: "{app}\zunoteit.exe"
Name: "{autodesktop}\zuNoteIT"; Filename: "{app}\zunoteit.exe"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "zuNoteIT"; ValueData: """{app}\zunoteit.exe"" --no-browser"; Flags: uninsdeletevalue; Tasks: autostart

[Run]
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall delete rule name=""zuNoteIT"""; Flags: runhidden; Tasks: firewall
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall add rule name=""zuNoteIT"" dir=in action=allow program=""{app}\zunoteit.exe"" enable=yes profile=private"; Flags: runhidden; Tasks: firewall
Filename: "{app}\zunoteit.exe"; Description: "{cm:LaunchProgram,zuNoteIT}"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall delete rule name=""zuNoteIT"""; Flags: runhidden; RunOnceId: "DelFirewallRule"

[Code]
// Ask a running copy to exit, so its file can be replaced or removed.
procedure QuitRunningCopy();
var
  Exe: String;
  Code: Integer;
begin
  Exe := ExpandConstant('{app}\zunoteit.exe');
  if FileExists(Exe) then
  begin
    Exec(Exe, '--quit', '', SW_HIDE, ewWaitUntilTerminated, Code);
    Sleep(800);
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  QuitRunningCopy();
  Result := '';
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Data: String;
begin
  if CurUninstallStep = usUninstall then
  begin
    QuitRunningCopy();
    // The tray menu can switch "start with Windows" on later, so remove it here too.
    RegDeleteValue(HKEY_CURRENT_USER, 'Software\Microsoft\Windows\CurrentVersion\Run', 'zuNoteIT');
  end;
  if CurUninstallStep = usPostUninstall then
  begin
    Data := ExpandConstant('{userappdata}\zuNoteIT');
    if DirExists(Data) and (not UninstallSilent) then
      if MsgBox(CustomMessage('DeleteData'), mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
        DelTree(Data, True, True, True);
  end;
end;
