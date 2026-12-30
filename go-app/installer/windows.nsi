; NSIS installer for File Transfer Easy.
;
; Built by scripts/build-windows.ps1 or scripts/build-windows.sh.
;
; Installs per user, so no administrator prompt is needed, and registers an
; uninstaller plus Start Menu, desktop and Send To shortcuts.

Unicode true

!ifndef VERSION
  !define /file VERSION "../VERSION"
!endif
!ifndef SOURCE_EXE
  !define SOURCE_EXE "..\dist\FileTransferEasy-${VERSION}-windows-amd64.exe"
!endif

!define APP_NAME    "File Transfer Easy"
!define APP_EXE     "FileTransferEasy.exe"
!define PUBLISHER   "File Transfer Easy"
!define UNINST_KEY  "Software\Microsoft\Windows\CurrentVersion\Uninstall\FileTransferEasy"
!define SENDTO_LINK "$SENDTO\${APP_NAME}.lnk"

!include "MUI2.nsh"

Name "${APP_NAME}"
OutFile "..\dist\FileTransferEasy-Setup-${VERSION}.exe"
InstallDir "$LOCALAPPDATA\Programs\FileTransferEasy"
InstallDirRegKey HKCU "Software\FileTransferEasy" "InstallDir"
RequestExecutionLevel user
ManifestDPIAware true
SetCompressor /SOLID lzma

VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName"     "${APP_NAME}"
VIAddVersionKey "FileDescription" "${APP_NAME}"
VIAddVersionKey "FileVersion"     "${VERSION}"
VIAddVersionKey "ProductVersion"  "${VERSION}"
VIAddVersionKey "CompanyName"     "${PUBLISHER}"
VIAddVersionKey "LegalCopyright"  ""

!define MUI_ICON "..\build\icons\icon.ico"
!define MUI_UNICON "..\build\icons\icon.ico"
!define MUI_ABORTWARNING

!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"

!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Spanish"
!insertmacro MUI_LANGUAGE "English"

LangString AppInUse ${LANG_SPANISH} "No se puede modificar ${APP_EXE}. Si hay transferencias en curso, espera a que terminen. Elige «Salir» en la bandeja del sistema y pulsa «Reintentar»."
LangString AppInUse ${LANG_ENGLISH} "Cannot modify ${APP_EXE}. Wait for any transfers to finish, quit the app from the system tray and choose Retry."

; A running copy locks the executable. Never kill a transfer or a different
; application with a matching filename. Silent upgrades fail if the file is busy.
!macro CheckAppClosed
  checkApp:
    IfFileExists "$INSTDIR\${APP_EXE}" 0 ready
    ClearErrors
    FileOpen $0 "$INSTDIR\${APP_EXE}" a
    IfErrors busy
    FileClose $0
    Goto ready
  busy:
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(AppInUse)" /SD IDCANCEL IDRETRY checkApp
    Abort
  ready:
!macroend

; Explorer passes the selected files and folders to the normal launch path.
; Only manage our own shortcut. Preserve a pre-existing, edited or removed
; entry across upgrades, even when the user changes the installation folder.
!macro SendTo action
  StrCmp "$SENDTO" "" sendToDone
  ReadRegStr $2 HKCU "${UNINST_KEY}" "SendToStamp"
  ClearErrors
  !if "${action}" == "install"
    IfFileExists "${SENDTO_LINK}" sendToExists
    StrCmp $2 "" sendToCreate sendToDone
    sendToExists:
  !endif
  StrCmp $2 "" sendToDone
  GetFileTime "${SENDTO_LINK}" $0 $1
  IfErrors sendToDone
  StrCmp $2 "$0:$1" 0 sendToDone
  !if "${action}" == "install"
    sendToCreate:
      CreateShortcut "${SENDTO_LINK}" "$INSTDIR\${APP_EXE}"
      IfErrors sendToDone
      GetFileTime "${SENDTO_LINK}" $0 $1
      IfErrors sendToDone
      WriteRegStr HKCU "${UNINST_KEY}" "SendToStamp" "$0:$1"
  !else
    Delete "${SENDTO_LINK}"
  !endif
  sendToDone:
!macroend

Section "Install"
  SetOutPath "$INSTDIR"
  !insertmacro CheckAppClosed
  File /oname=${APP_EXE} "${SOURCE_EXE}"

  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortcut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  CreateShortcut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  !insertmacro SendTo install

  WriteRegStr HKCU "Software\FileTransferEasy" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayName"     "${APP_NAME}"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion"  "${VERSION}"
  WriteRegStr HKCU "${UNINST_KEY}" "Publisher"       "${PUBLISHER}"
  WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon"     "$INSTDIR\${APP_EXE}"
  WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1

  WriteUninstaller "$INSTDIR\Uninstall.exe"
SectionEnd

Section "Uninstall"
  !insertmacro CheckAppClosed
  Delete "$INSTDIR\${APP_EXE}"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"

  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"
  Delete "$DESKTOP\${APP_NAME}.lnk"
  !insertmacro SendTo uninstall

  DeleteRegKey HKCU "${UNINST_KEY}"
  DeleteRegKey HKCU "Software\FileTransferEasy"

  ; This is also the default destination for received files. Never delete
  ; user data (Uploads, settings or history) when uninstalling the app.
  Delete "$APPDATA\FileTransferEasy\cloudflared.exe"
  RMDir "$APPDATA\FileTransferEasy"
SectionEnd
