!include "MUI2.nsh"

!define APP_NAME    "humancli"
!define APP_VERSION "0.1.0"
!define APP_URL     "https://github.com/welitonsilva-dev/humancli-client"
!define REG_KEY     "Software\Microsoft\Windows\CurrentVersion\Uninstall\humancli"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "dist\humancli-${APP_VERSION}-windows-amd64-installer.exe"
InstallDir "$PROGRAMFILES64\humancli"
InstallDirRegKey HKLM "Software\humancli" "InstallDir"
RequestExecutionLevel admin
SetCompressor /SOLID lzma

!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE    "Bem-vindo ao humancli"
!define MUI_WELCOMEPAGE_TEXT     "Este assistente irá instalar o humancli ${APP_VERSION}.$\n$\nO humancli permite executar comandos em linguagem natural direto do terminal.$\n$\nClique em Próximo para continuar."
!define MUI_FINISHPAGE_TITLE     "humancli instalado!"
!define MUI_FINISHPAGE_TEXT      "Instalação concluída.$\n$\nAbra um novo terminal (CMD ou PowerShell) e execute:$\n$\n    humancli init"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT  "Abrir terminal agora"
!define MUI_FINISHPAGE_RUN_FUNCTION "LaunchTerminal"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "PortugueseBR"

Section "humancli"
    SetOutPath "$INSTDIR"
    File "dist\humancli-windows-amd64.exe"
    Rename "$INSTDIR\humancli-windows-amd64.exe" "$INSTDIR\humancli.exe"

    ; adiciona ao PATH via registry
    ReadRegStr $0 HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path"
    WriteRegExpandStr HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path" "$0;$INSTDIR"
    SendMessage ${HWND_BROADCAST} ${WM_WININICHANGE} 0 "STR:Environment" /TIMEOUT=5000

    ; registra para Adicionar/Remover Programas
    WriteRegStr   HKLM "${REG_KEY}" "DisplayName"     "${APP_NAME}"
    WriteRegStr   HKLM "${REG_KEY}" "DisplayVersion"  "${APP_VERSION}"
    WriteRegStr   HKLM "${REG_KEY}" "Publisher"       "Weliton Silva"
    WriteRegStr   HKLM "${REG_KEY}" "URLInfoAbout"    "${APP_URL}"
    WriteRegStr   HKLM "${REG_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr   HKLM "${REG_KEY}" "UninstallString" "$INSTDIR\uninstall.exe"
    WriteRegDWORD HKLM "${REG_KEY}" "NoModify"        1
    WriteRegDWORD HKLM "${REG_KEY}" "NoRepair"        1

    WriteRegStr HKLM "Software\humancli" "InstallDir" "$INSTDIR"
    WriteUninstaller "$INSTDIR\uninstall.exe"
SectionEnd

Function LaunchTerminal
    ExecShell "open" "cmd.exe" '/k "echo. & echo humancli instalado com sucesso! & echo. & humancli init"'
FunctionEnd

Section "Uninstall"
    Delete "$INSTDIR\humancli.exe"
    Delete "$INSTDIR\uninstall.exe"
    RMDir  "$INSTDIR"

    ; remove do PATH
    ReadRegStr $0 HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path"
    ${StrRep} $0 $0 ";$INSTDIR" ""
    WriteRegExpandStr HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path" "$0"
    SendMessage ${HWND_BROADCAST} ${WM_WININICHANGE} 0 "STR:Environment" /TIMEOUT=5000

    DeleteRegKey HKLM "${REG_KEY}"
    DeleteRegKey HKLM "Software\humancli"
SectionEnd
