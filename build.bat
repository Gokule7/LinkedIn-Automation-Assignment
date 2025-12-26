@echo off
REM Build script for LinkedIn Automation Tool (Windows)

echo Building LinkedIn Automation Tool...

REM Set build variables
set APP_NAME=linkedin-automation
set VERSION=1.0.0

REM Create output directory
if not exist bin mkdir bin

REM Build for Windows
echo Building for Windows...
go build -ldflags "-X main.VERSION=%VERSION%" -o bin\%APP_NAME%.exe .\cmd\linkedin-automation

if %ERRORLEVEL% EQU 0 (
    echo Build successful: bin\%APP_NAME%.exe
    echo Version: %VERSION%
) else (
    echo Build failed
    exit /b 1
)

echo.
echo Done! Run with: bin\%APP_NAME%.exe -help
