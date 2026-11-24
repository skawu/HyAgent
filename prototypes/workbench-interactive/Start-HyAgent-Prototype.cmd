@echo off
setlocal
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Start-HyAgent-Prototype.ps1"
if errorlevel 1 (
  echo Failed to launch HyAgent offline test prototype. Open index.html in Microsoft Edge.
  pause
)
