@echo off
setlocal
chcp 65001 >nul
title WireTwin Web Studio

for %%I in ("%~dp0..") do set "ROOT=%%~fI\"
set "BIN=%ROOT%bin\wiretwin.exe"
set "SESSION=%~1"
if "%SESSION%"=="" set "SESSION=%ROOT%testbed\evidence\orders.wt"
set "LISTEN=127.0.0.1:18090"
set "URL=http://%LISTEN%"

if not exist "%BIN%" (
  echo [Error] wiretwin.exe not found: "%BIN%"
  pause
  exit /b 1
)

if not exist "%SESSION%" (
  echo [Error] Session file not found: "%SESSION%"
  pause
  exit /b 1
)

set "CHROME="
if exist "%ProgramFiles%\Google\Chrome\Application\chrome.exe" set "CHROME=%ProgramFiles%\Google\Chrome\Application\chrome.exe"
if "%CHROME%"=="" if exist "%ProgramFiles(x86)%\Google\Chrome\Application\chrome.exe" set "CHROME=%ProgramFiles(x86)%\Google\Chrome\Application\chrome.exe"
if "%CHROME%"=="" if exist "%LOCALAPPDATA%\Google\Chrome\Application\chrome.exe" set "CHROME=%LOCALAPPDATA%\Google\Chrome\Application\chrome.exe"

echo Starting WireTwin Web Studio...
echo   URL:     %URL%
echo   Session: %SESSION%
echo   Tip:     Close this window or press Ctrl+C to stop.
echo.

if not "%CHROME%"=="" (
  start "" /b powershell -NoProfile -WindowStyle Hidden -Command "Start-Sleep -Milliseconds 1200; Start-Process -FilePath '%CHROME%' -ArgumentList '%URL%'"
) else (
  start "" /b powershell -NoProfile -WindowStyle Hidden -Command "Start-Sleep -Milliseconds 1200; Start-Process '%URL%'"
)

"%BIN%" ui "%SESSION%" --listen %LISTEN% --session-dir "%ROOT%testbed\evidence" --proto-dir "%ROOT%testbed\cmd\testbed"
if errorlevel 1 pause
