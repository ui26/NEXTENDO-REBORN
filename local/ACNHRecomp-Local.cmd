@echo off
setlocal
if not defined ACNH_RECOMP_DIR set "ACNH_RECOMP_DIR=D:\BaiduNetdiskDownload\ACNHRecomp"
set "NEXTENDO_SERVER_IP=127.0.0.1"
set "NEXTENDO_NAT_IP=127.0.0.2"
set "NEXTENDO_API=http://127.0.0.1:18080"
set "NEXTENDO_AUTH=http://127.0.0.1:18080"
set "NEXTENDO_CLIENT_ID=nxc_t63scKVq2hF1"
set "NEXTENDO_TLS_PINS="
for /f "delims=" %%P in ('python "%~dp0recomp_pin.py"') do set "NEXTENDO_TLS_PINS=%%P"
if not defined NEXTENDO_TLS_PINS (
 echo Local TLS check failed. Start Nextendo services first.
 goto failed
)
curl.exe --noproxy "*" -fsS --max-time 4 "%NEXTENDO_API%/api/health" >nul
if errorlevel 1 (
 echo Local account service unavailable. Run Start-Nextendo.cmd first.
 goto failed
)
if not exist "%ACNH_RECOMP_DIR%\ACNHRecomp Launcher.exe" (
 echo Launcher missing in "%ACNH_RECOMP_DIR%"
 goto failed
)
if /i "%~1"=="--check" (
 echo Local TLS, account API and launcher checks passed.
 exit /b 0
)
cd /d "%ACNH_RECOMP_DIR%" || goto failed
start "" "ACNHRecomp Launcher.exe"
if errorlevel 1 goto failed
exit /b 0
:failed
if /i not "%~1"=="--check" pause
exit /b 1
