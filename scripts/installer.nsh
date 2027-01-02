; What the uninstaller for Windows does besides removing the app: the learner's work goes when they say so.
!include "nsDialogs.nsh"
Var RemoveWork
Var RemoveWorkBox

!macro customUnPage
  !insertmacro MUI_HEADER_TEXT "Your work" "Choose whether it stays on this computer."
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 36u "Your code, your conversations and your progress stay on this computer, and they are there again when you install the app again."
  Pop $0
  ${NSD_CreateCheckbox} 0 42u 100% 12u "Delete them too. This cannot be undone."
  Pop $RemoveWorkBox
  nsDialogs::Show
!macroend

!macro customUnPageLeave
  ${NSD_GetState} $RemoveWorkBox $RemoveWork
!macroend

!macro customUnInstall
  ; Version 0.1.8 had a Linux system in this folder. Somebody else's system with the same name has another one.
  ${If} ${FileExists} "$LOCALAPPDATA\LowLevelLearning\linux\disk\*.*"
    DetailPrint "Removing the Linux system"
    nsExec::Exec '"$PROGRAMFILES64\WSL\wsl.exe" --unregister LowLevelLearning'
    Pop $0
  ${EndIf}
  RMDir /r "$LOCALAPPDATA\LowLevelLearning"
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\RunOnce" "LowLevelLearning"
  ${If} $RemoveWork == ${BST_CHECKED}
    RMDir /r "$APPDATA\LowLevelLearning"
  ${EndIf}
!macroend
