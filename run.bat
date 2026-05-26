@echo off
setlocal EnableDelayedExpansion

echo =========================================
echo   NPM Offline - Build Installer
echo =========================================
echo.

set "SCRIPT_DIR=%~dp0"
set "CONFIG=%SCRIPT_DIR%config.yaml"

REM Detect current platform
for /f "tokens=*" %%i in ('go env GOOS') do set "CURRENT_OS=%%i"
for /f "tokens=*" %%i in ('go env GOARCH') do set "CURRENT_ARCH=%%i"

echo Current platform: %CURRENT_OS%-%CURRENT_ARCH%
echo Using config: %CONFIG%
echo.

REM Select pack tool based on platform
set "pack_bin="
set "output_name="

if "%CURRENT_OS%"=="linux" (
    if "%CURRENT_ARCH%"=="amd64" (
        set "pack_bin=%SCRIPT_DIR%bin\pack-linux-amd64\pack"
        set "output_name=npm-offline-linux-amd64.sh"
    )
) else if "%CURRENT_OS%"=="darwin" (
    if "%CURRENT_ARCH%"=="arm64" (
        set "pack_bin=%SCRIPT_DIR%bin\pack-darwin-arm64\pack"
        set "output_name=npm-offline-macos-arm64.sh"
    ) else if "%CURRENT_ARCH%"=="amd64" (
        set "pack_bin=%SCRIPT_DIR%bin\pack-darwin-amd64\pack"
        set "output_name=npm-offline-macos-amd64.sh"
    )
) else if "%CURRENT_OS%"=="windows" (
    if "%CURRENT_ARCH%"=="amd64" (
        set "pack_bin=%SCRIPT_DIR%bin\pack-windows-amd64\pack.exe"
        set "output_name=npm-offline-windows-amd64.exe"
    )
)

if "%pack_bin%"=="" (
    echo Unsupported platform: %CURRENT_OS%-%CURRENT_ARCH%
    exit /b 1
)

if not exist "%pack_bin%" (
    echo Pack tool not found: %pack_bin%
    echo Run build.bat first!
    exit /b 1
)

echo Building installer...
"%pack_bin%" --config "%CONFIG%"

REM Move output to dist
mkdir dist 2>nul

if "%CURRENT_OS%"=="windows" (
    if exist "npm-offline-windows.exe" (
        move "npm-offline-windows.exe" "dist\%output_name%" >nul
        echo Created: dist\%output_name%
    )
) else if "%CURRENT_OS%"=="linux" (
    if exist "npm-offline-linux.sh" (
        move "npm-offline-linux.sh" "dist\%output_name%" >nul
        echo Created: dist\%output_name%
    )
) else if "%CURRENT_OS%"=="darwin" (
    if exist "npm-offline-macos.sh" (
        move "npm-offline-macos.sh" "dist\%output_name%" >nul
        echo Created: dist\%output_name%
    )
)

echo.
echo Done!

endlocal