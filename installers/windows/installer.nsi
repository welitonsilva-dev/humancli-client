; humancli Windows Installer
; NSIS Modern UI 2

!include "MUI2.nsh"
!include "EnvVarUpdate.nsh"

; ---------------------------------------------------------------
; Configurações gerais
; ---------------------------------------------------------------
!define APP_NAME      "humancli"
!define APP_VERSION   "0.1.0"
!define APP_PUBLISHER "Weliton Silva"
!define APP_URL       "https://github.com/weliton/humancli-client"
!define BINARY        "humancli.exe"
!define INSTALL_DIR   "$PROGRAMFILES64\humancli"
!define REG_KEY       "Software\Microsoft\Windows\CurrentVersion\Uninstall\humancli"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "dist\humancli-${APP_VERSION}-windows-amd64-installer.exe"
InstallDir "${INSTALL_DIR}"
InstallDirRegKey HKLM "Software\humancli" "InstallDir"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
BrandingText "humancli ${APP_VERSION}"

; ---------------------------------------------------------------
; Aparência (Modern UI)
; ---------------------------------------------------------------
!define MUI_ABORTWARNING
!define MUI_ICON                    "..\..\assets\icon.ico"
!define MUI_UNICON                  "..\..\assets\icon.ico"
!define MUI_WELCOMEPAGE_TITLE       "Bem-vindo ao instalador do humancli"
!define MUI_WELCOMEPAGE_TEXT        "Este assistente irá instalar o humancli ${APP_VERSION} no seu computador.$\n$\nO humancli permite executar comandos em linguagem natural direto do terminal.$\n$\nClique em Próximo para continuar."
!define MUI_FINISHPAGE_TITLE        "humancli instalado!"
!define MUI_FINISHPAGE_TEXT         "O humancli foi instalado com sucesso.$\n$\nAbra um novo terminal (CMD ou PowerShell) e execute:$\n$\n    humancli init$\n$\npara configurar o servidor."
!define MUI_FINISHPAGE_LINK         "Documentação e suporte"
!define MUI_FINISHPAGE_LINK_LOCATION "${APP_URL}"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT     "Abrir terminal e executar humancli init"
!define MUI_FINISHPAGE_RUN_FUNCTION "LaunchTerminal"

; ---------------------------------------------------------------
; Páginas do instalador
; ---------------------------------------------------------------
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "PortugueseBR"

; ---------------------------------------------------------------
; Instalação
; ---------------------------------------------------------------
Section "humancli" SecMain
    SetOutPath "$INSTDIR"

    ; copia o binário
    File "dist\humancli-windows-amd64.exe"
    Rename "$INSTDIR\humancli-windows-amd64.exe" "$INSTDIR\${BINARY}"

    ; adiciona ao PATH do sistema
    ${EnvVarUpdate} $0 "PATH" "A" "HKLM" "$INSTDIR"

    ; registra para Adicionar/Remover Programas
    WriteRegStr   HKLM "${REG_KEY}" "DisplayName"      "${APP_NAME}"
    WriteRegStr   HKLM "${REG_KEY}" "DisplayVersion"   "${APP_VERSION}"
    WriteRegStr   HKLM "${REG_KEY}" "Publisher"        "${APP_PUBLISHER}"
    WriteRegStr   HKLM "${REG_KEY}" "URLInfoAbout"     "${APP_URL}"
    WriteRegStr   HKLM "${REG_KEY}" "InstallLocation"  "$INSTDIR"
    WriteRegStr   HKLM "${REG_KEY}" "UninstallString"  "$INSTDIR\uninstall.exe"
    WriteRegDWORD HKLM "${REG_KEY}" "NoModify"         1
    WriteRegDWORD HKLM "${REG_KEY}" "NoRepair"         1

    WriteUninstaller "$INSTDIR\uninstall.exe"

    ; registra localização de instalação
    WriteRegStr HKLM "Software\humancli" "InstallDir" "$INSTDIR"
SectionEnd

; ---------------------------------------------------------------
; Abre o terminal na pasta home após instalar
; ---------------------------------------------------------------
Function LaunchTerminal
    ExecShell "open" "cmd.exe" '/k "echo. & echo humancli instalado! & echo. & echo Execute: humancli init & echo."'
FunctionEnd

; ---------------------------------------------------------------
; Desinstalação
; ---------------------------------------------------------------
Section "Uninstall"
    Delete "$INSTDIR\${BINARY}"
    Delete "$INSTDIR\uninstall.exe"
    RMDir  "$INSTDIR"

    ; remove do PATH
    ${un.EnvVarUpdate} $0 "PATH" "R" "HKLM" "$INSTDIR"

    ; remove registros
    DeleteRegKey HKLM "${REG_KEY}"
    DeleteRegKey HKLM "Software\humancli"
SectionEnd
