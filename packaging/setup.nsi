Unicode True
Name "Rnc"
OutFile "../dist/Rnc-Setup-x64.exe"
InstallDir "$LOCALAPPDATA\Rnc"
RequestExecutionLevel user
Icon "icons/Rnc.ico"
UninstallIcon "icons/Rnc.ico"
SetCompressor /SOLID lzma
!include "MUI2.nsh"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"
LangString AppName ${LANG_ENGLISH} "Rnc desktop app"
LangString AppName ${LANG_SIMPCHINESE} "Rnc 桌面应用"
LangString MenuName ${LANG_ENGLISH} "Add to classic context menu"
LangString MenuName ${LANG_SIMPCHINESE} "经典右键菜单直接发送"
LangString SendName ${LANG_ENGLISH} "Send to Mac (Rnc)"
LangString SendName ${LANG_SIMPCHINESE} "发送到 Mac（Rnc）"
Section "$(AppName)"
SectionIn RO
SetOutPath "$INSTDIR"
File "../dist/windows/Rnc.exe"
File "systray-LICENSE.txt"
File "../THIRD_PARTY_NOTICES.txt"
CreateShortcut "$SMPROGRAMS\Rnc.lnk" "$INSTDIR\Rnc.exe"
CreateShortcut "$SENDTO\Mac (Rnc).lnk" "$INSTDIR\Rnc.exe" "--send"
WriteUninstaller "$INSTDIR\Uninstall.exe"
WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Rnc" "DisplayName" "Rnc"
WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Rnc" "DisplayIcon" "$INSTDIR\Rnc.exe"
WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Rnc" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd
Section "$(MenuName)"
WriteRegStr HKCU "Software\Classes\AllFilesystemObjects\shell\RncSend" "" "$(SendName)"
WriteRegStr HKCU "Software\Classes\AllFilesystemObjects\shell\RncSend" "Icon" '"$INSTDIR\Rnc.exe",0'
WriteRegStr HKCU "Software\Classes\AllFilesystemObjects\shell\RncSend" "MultiSelectModel" "Document"
WriteRegStr HKCU "Software\Classes\AllFilesystemObjects\shell\RncSend\command" "" '"$INSTDIR\Rnc.exe" --send "%1"'
SectionEnd
Section -Launch
Exec '"$INSTDIR\Rnc.exe"'
SectionEnd
Section "Uninstall"
DeleteRegKey HKCU "Software\Classes\AllFilesystemObjects\shell\RncSend"
DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Rnc"
Delete "$SMPROGRAMS\Rnc.lnk"
Delete "$SENDTO\Mac (Rnc).lnk"
Delete "$SMSTARTUP\Rnc.lnk"
Delete "$INSTDIR\Rnc.exe"
Delete "$INSTDIR\systray-LICENSE.txt"
Delete "$INSTDIR\THIRD_PARTY_NOTICES.txt"
Delete "$INSTDIR\Uninstall.exe"
RMDir "$INSTDIR"
SectionEnd
