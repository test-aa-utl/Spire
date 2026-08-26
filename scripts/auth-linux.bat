@echo off
setlocal

set "SCRIPT_DIR=%~dp0"
set "SERVICE_DIR=%SCRIPT_DIR%..\server\services\auth"
set "BINARY_NAME=auth"
set "BUILD_DIR=%SERVICE_DIR%\build"

if not exist "%BUILD_DIR%" mkdir "%BUILD_DIR%"

pushd "%SERVICE_DIR%"
set "CGO_ENABLED=0"
set "GOOS=linux"
set "GOARCH=amd64"
go build -ldflags="-s -w" -o "%BUILD_DIR%\%BINARY_NAME%" ./main.go
set "EXIT_CODE=%ERRORLEVEL%"
popd

if not "%EXIT_CODE%"=="0" (
  echo [ERROR] auth build failed
  exit /b %EXIT_CODE%
)

echo Built: %BUILD_DIR%\%BINARY_NAME% (linux/amd64)
endlocal
