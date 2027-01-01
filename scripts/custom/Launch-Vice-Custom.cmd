@echo off
setlocal
set "HERE=%~dp0"
set "ORIGINAL=%APPDATA%\Vice"
set "ISOLATED_APPDATA=%APPDATA%\Vice-Coordination-Home"
set "ISOLATED=%ISOLATED_APPDATA%\Vice"
if not exist "%ISOLATED%\resources\." (
    mkdir "%ISOLATED%\resources" 2>nul
    if exist "%ORIGINAL%\resources\." (
        robocopy "%ORIGINAL%\resources" "%ISOLATED%\resources" /E /R:1 /W:1 /XJ
        if errorlevel 8 goto failed
    )
    if exist "%ORIGINAL%\config.json" copy /Y "%ORIGINAL%\config.json" "%ISOLATED%\config.json" >nul
    robocopy "%HERE%source-resources" "%ISOLATED%\resources" /E /R:1 /W:1 /XJ
    if errorlevel 8 goto failed
)
set "APPDATA=%ISOLATED_APPDATA%"
cd /d "%HERE%"
if "%~1"=="" if exist "%USERPROFILE%\Documents\VICE-Custom\." (
    start "" /wait "%HERE%vice.exe" -overlay "%USERPROFILE%\Documents\VICE-Custom"
    exit /b %errorlevel%
)
start "" /wait "%HERE%vice.exe" %*
exit /b %errorlevel%
:failed
echo Could not copy custom VICE resources. Your original VICE data has not been changed.
pause
exit /b 1
