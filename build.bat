@echo off
setlocal EnableDelayedExpansion

echo =========================================
echo   NPM Offline - Build All Platforms
echo =========================================
echo.

REM Clean
if exist bin\* rd /s /q bin
mkdir bin

REM Build install tool
echo.>>> Building install tool...

REM Linux amd64
mkdir bin\install-linux-amd64
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin\install-linux-amd64\install .\cmd\install\
echo   bin\install-linux-amd64\install

REM macOS arm64
mkdir bin\install-darwin-arm64
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin\install-darwin-arm64\install .\cmd\install\
echo   bin\install-darwin-arm64\install

REM macOS amd64
mkdir bin\install-darwin-amd64
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin\install-darwin-amd64\install .\cmd\install\
echo   bin\install-darwin-amd64\install

REM Windows amd64
mkdir bin\install-windows-amd64
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin\install-windows-amd64\install.exe .\cmd\install\
echo   bin\install-windows-amd64\install.exe

echo.
echo.>>> Building pack tool...

REM Linux amd64
mkdir bin\pack-linux-amd64
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin\pack-linux-amd64\pack .\cmd\pack\
echo   bin\pack-linux-amd64\pack

REM macOS arm64
mkdir bin\pack-darwin-arm64
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin\pack-darwin-arm64\pack .\cmd\pack\
echo   bin\pack-darwin-arm64\pack

REM macOS amd64
mkdir bin\pack-darwin-amd64
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin\pack-darwin-amd64\pack .\cmd\pack\
echo   bin\pack-darwin-amd64\pack

REM Windows amd64
mkdir bin\pack-windows-amd64
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin\pack-windows-amd64\pack.exe .\cmd\pack\
echo   bin\pack-windows-amd64\pack.exe

echo.
echo =========================================
echo   Build complete!
echo =========================================
dir /s /b bin\

endlocal