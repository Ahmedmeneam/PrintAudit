Unicode true
!include MUI2.nsh
!include nsDialogs.nsh
!include LogicLib.nsh

!define VERSION "1.6.10"
Name "PrintAudit"
OutFile "PrintAudit-Setup-1.6.10.exe"
InstallDir "$PROGRAMFILES64\PrintAudit"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
BrandingText "PrintAudit ${VERSION}"

Var Role
Var Upgrade
Var HasMgr
Var HasAgent
Var OldVer
Var RbMgr
Var Pw1
Var Pw2
Var Srv
Var Code
Var Folder
Var PwA
Var PwB
Var FolderBtn

!define MUI_ICON "dist\setup.ico"
!define MUI_UNICON "dist\setup.ico"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_BITMAP "dist\header.bmp"
!define MUI_HEADERIMAGE_RIGHT
!define MUI_WELCOMEFINISHPAGE_BITMAP "dist\welcome.bmp"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Open the dashboard"
!define MUI_FINISHPAGE_RUN_FUNCTION LaunchDash
!define MUI_WELCOMEPAGE_TITLE "PrintAudit"
!define MUI_WELCOMEPAGE_TEXT "This will install PrintAudit, which records who changed, deleted or renamed files on your computers.$\r$\n$\r$\nClick Next to continue."
!insertmacro MUI_PAGE_WELCOME
Page custom RolePage RoleLeave
Page custom CfgPage CfgLeave
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Function .onInit
  StrCpy $Upgrade "0"
  ReadRegDWORD $HasMgr HKLM "Software\PrintAudit" "Manager"
  ReadRegDWORD $HasAgent HKLM "Software\PrintAudit" "Agent"
  ReadRegStr $OldVer HKLM "Software\PrintAudit" "Version"
  ${If} $HasMgr == 1
  ${OrIf} $HasAgent == 1
    ${If} $OldVer == ""
      StrCpy $OldVer "(earlier version)"
    ${EndIf}
    ReadRegStr $0 HKLM "Software\PrintAudit" "InstallDir"
    ${If} $0 != ""
      StrCpy $INSTDIR $0
    ${EndIf}
    MessageBox MB_YESNOCANCEL|MB_ICONQUESTION "PrintAudit $OldVer is already installed on this computer.$\r$\n$\r$\nYes = update it to ${VERSION} (keeps all settings, devices and records)$\r$\nNo = set up another role on this computer$\r$\nCancel = exit" IDYES upgrade IDNO keepgoing
    Quit
    upgrade:
      StrCpy $Upgrade "1"
    keepgoing:
  ${EndIf}
FunctionEnd

Function RolePage
  ${If} $Upgrade == "1"
    Abort
  ${EndIf}
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 20u "Install this computer as:"
  Pop $0
  ${NSD_CreateRadioButton} 0 25u 100% 16u "Manager - shows the dashboard and sends alerts (one computer only)"
  Pop $RbMgr
  ${NSD_CreateRadioButton} 0 47u 100% 16u "Monitored device - watches a shared folder or drive on this computer"
  Pop $0
  ${NSD_Check} $RbMgr
  nsDialogs::Show
FunctionEnd

Function RoleLeave
  ${NSD_GetState} $RbMgr $0
  ${If} $0 == ${BST_CHECKED}
    StrCpy $Role "manager"
  ${Else}
    StrCpy $Role "agent"
  ${EndIf}
FunctionEnd

Function BrowseFolder
  nsDialogs::SelectFolderDialog "Choose the shared folder or drive" ""
  Pop $0
  ${If} $0 != error
    ${NSD_SetText} $Pw1 $0
  ${EndIf}
FunctionEnd

Function CfgPage
  ${If} $Upgrade == "1"
    Abort
  ${EndIf}
  nsDialogs::Create 1018
  Pop $0
  ${If} $Role == "manager"
    ${NSD_CreateLabel} 0 0 100% 24u "Choose the password used to open the dashboard (10 characters or more). A recovery key will be saved on your Desktop."
    Pop $0
    ${NSD_CreateLabel} 0 30u 100% 10u "Password"
    Pop $0
    ${NSD_CreatePassword} 0 41u 100% 12u ""
    Pop $PwA
    ${NSD_CreateLabel} 0 60u 100% 10u "Repeat password"
    Pop $0
    ${NSD_CreatePassword} 0 71u 100% 12u ""
    Pop $PwB
  ${Else}
    ${NSD_CreateLabel} 0 0 100% 10u "Manager address (example: 192.168.1.10:8080)"
    Pop $0
    ${NSD_CreateText} 0 11u 100% 12u ""
    Pop $Srv
    ${NSD_CreateLabel} 0 30u 100% 10u "Pairing code - copy it exactly (example: 123456-9F3A1C0B77D2)"
    Pop $0
    ${NSD_CreateText} 0 41u 100% 12u ""
    Pop $Code
    ${NSD_CreateLabel} 0 60u 100% 10u "Folder or drive to monitor (example: D:\)"
    Pop $0
    ${NSD_CreateText} 0 71u 80% 12u ""
    Pop $Pw1
    ${NSD_CreateButton} 82% 70u 18% 14u "Browse..."
    Pop $FolderBtn
    ${NSD_OnClick} $FolderBtn BrowseFolder
  ${EndIf}
  nsDialogs::Show
FunctionEnd

Function CfgLeave
  ${If} $Role == "manager"
    ${NSD_GetText} $PwA $Pw1
    ${NSD_GetText} $PwB $Pw2
    StrLen $0 $Pw1
    ${If} $0 < 10
      MessageBox MB_ICONEXCLAMATION "The password must be at least 10 characters."
      Abort
    ${EndIf}
    ${If} $Pw1 != $Pw2
      MessageBox MB_ICONEXCLAMATION "The passwords do not match."
      Abort
    ${EndIf}
  ${Else}
    ${NSD_GetText} $Srv $0
    StrCpy $Srv $0
    ${NSD_GetText} $Code $1
    StrCpy $Code $1
    ${NSD_GetText} $Pw1 $2
    StrCpy $Folder $2
    ${If} $Srv == ""
    ${OrIf} $Code == ""
    ${OrIf} $Folder == ""
      MessageBox MB_ICONEXCLAMATION "Fill in all three fields."
      Abort
    ${EndIf}
    IfFileExists "$Folder\*.*" +3 0
      MessageBox MB_ICONEXCLAMATION "This folder does not exist on this computer."
      Abort
  ${EndIf}
FunctionEnd

Section "Install"
  SetOutPath "$INSTDIR"
  File "dist\printaudit.exe"
  File "dist\printauditw.exe"
  File "dist\printaudit.ico"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PrintAudit" "DisplayName" "PrintAudit"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PrintAudit" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PrintAudit" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "Software\PrintAudit" "Version" "${VERSION}"
  WriteRegStr HKLM "Software\PrintAudit" "InstallDir" "$INSTDIR"

  ${If} $Upgrade == "1"
    ${If} $HasMgr == 1
      DetailPrint "Updating the manager..."
      nsExec::ExecToStack '"$INSTDIR\printaudit.exe" manager upgrade'
      Pop $0
      Pop $1
      ${If} $0 != 0
        MessageBox MB_ICONSTOP "Manager update failed:$\r$\n$1"
        Abort
      ${EndIf}
      StrCpy $Role "manager"
      CreateDirectory "$SMPROGRAMS\PrintAudit"
      CreateShortCut "$SMPROGRAMS\PrintAudit\PrintAudit Manager.lnk" "$INSTDIR\printauditw.exe" "manager open" "$INSTDIR\printaudit.ico"
      CreateShortCut "$DESKTOP\PrintAudit Manager.lnk" "$INSTDIR\printauditw.exe" "manager open" "$INSTDIR\printaudit.ico"
    ${EndIf}
    ${If} $HasAgent == 1
      DetailPrint "Updating the monitoring agent..."
      nsExec::ExecToStack '"$INSTDIR\printaudit.exe" agent upgrade'
      Pop $0
      Pop $1
      ${If} $0 == 2
        MessageBox MB_ICONEXCLAMATION "This computer was paired with an old version, so it must be paired again.$\r$\n$\r$\nIn the manager open Devices, remove this device, add it again, then run this Setup and choose No (set up another role) to enter the new code."
      ${ElseIf} $0 != 0
        MessageBox MB_ICONSTOP "Agent update failed:$\r$\n$1"
        Abort
      ${EndIf}
    ${EndIf}
    Goto finished
  ${EndIf}

  ${If} $Role == "manager"
    DetailPrint "Setting up the manager..."
    StrCpy $0 $Pw1
    System::Call 'Kernel32::SetEnvironmentVariable(t "PA_PASSWORD", t r0)'
    System::Call 'Kernel32::SetEnvironmentVariable(t "PA_KEYFILE", t "$DESKTOP\PrintAudit-Recovery-Key.txt")'
    nsExec::ExecToStack '"$INSTDIR\printaudit.exe" manager install'
    Pop $0
    Pop $1
    ${If} $0 != 0
      MessageBox MB_ICONSTOP "Manager setup failed:$\r$\n$1"
      Abort
    ${EndIf}
    WriteRegDWORD HKLM "Software\PrintAudit" "Manager" 1
    CreateDirectory "$SMPROGRAMS\PrintAudit"
    CreateShortCut "$SMPROGRAMS\PrintAudit\PrintAudit Manager.lnk" "$INSTDIR\printauditw.exe" "manager open" "$INSTDIR\printaudit.ico"
    CreateShortCut "$DESKTOP\PrintAudit Manager.lnk" "$INSTDIR\printauditw.exe" "manager open" "$INSTDIR\printaudit.ico"
  ${Else}
    StrCpy $0 $Folder 1 -1
    ${If} $0 == "\"
      StrCpy $Folder "$Folder."
    ${EndIf}
    DetailPrint "Pairing with the manager..."
    nsExec::ExecToStack '"$INSTDIR\printaudit.exe" agent install -folder "$Folder" -server "$Srv" -code "$Code"'
    Pop $0
    Pop $1
    ${If} $0 != 0
      MessageBox MB_ICONSTOP "Device setup failed:$\r$\n$1"
      Abort
    ${EndIf}
    WriteRegDWORD HKLM "Software\PrintAudit" "Agent" 1
  ${EndIf}
  finished:
SectionEnd

Function LaunchDash
  ${If} $Role == "manager"
    Exec '"$INSTDIR\printauditw.exe" manager open'
  ${EndIf}
FunctionEnd

Section "Uninstall"
  ReadRegDWORD $0 HKLM "Software\PrintAudit" "Agent"
  ${If} $0 == 1
    nsExec::ExecToLog '"$INSTDIR\printaudit.exe" agent uninstall'
  ${EndIf}
  ReadRegDWORD $0 HKLM "Software\PrintAudit" "Manager"
  ${If} $0 == 1
    nsExec::ExecToLog '"$INSTDIR\printaudit.exe" manager uninstall'
  ${EndIf}
  Delete "$DESKTOP\PrintAudit Manager.lnk"
  RMDir /r "$SMPROGRAMS\PrintAudit"
  DeleteRegKey HKLM "Software\PrintAudit"
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PrintAudit"
  Delete "$INSTDIR\printaudit.exe"
  Delete "$INSTDIR\printauditw.exe"
  Delete "$INSTDIR\printaudit.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
SectionEnd
