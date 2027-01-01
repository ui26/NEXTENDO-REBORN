@echo off
setlocal
cd /d "%~dp0"
python local\launch.py %*
if errorlevel 1 (
  echo Startup failed. Check local service logs.
  pause
  exit /b 1
)
