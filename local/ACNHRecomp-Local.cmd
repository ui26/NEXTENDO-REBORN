@echo off
setlocal
if not defined ACNH_RECOMP_DIR set "ACNH_RECOMP_DIR=D:\BaiduNetdiskDownload\ACNHRecomp"
cd /d "%ACNH_RECOMP_DIR%" || exit /b 1
set "NEXTENDO_SERVER_IP=127.0.0.1"
set "NEXTENDO_NAT_IP=127.0.0.1"
set "NEXTENDO_API=http://127.0.0.1:18080"
set "NEXTENDO_AUTH=http://127.0.0.1:18080"
set "NEXTENDO_CLIENT_ID=nextendo-emulator"
curl.exe --noproxy "*" -fsS --max-time 3 "%NEXTENDO_API%/api/health" >nul
if errorlevel 1 (
 echo Local account service unavailable. Run nextendo\local\start.py first.
 pause
 exit /b 1
)
start "" "ACNHRecomp Launcher.exe"
