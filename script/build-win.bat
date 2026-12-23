@echo off
setlocal
cd /d "%~dp0\.." || exit /b 1
for /f %%a in ('go env GOARCH') do set "TARGET=windows_%%a"
python script\release\build.py %*
exit /b %errorlevel%
