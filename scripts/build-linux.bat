@echo off
setlocal

set "SCRIPT_DIR=%~dp0"
set "SERVER_DIR=%SCRIPT_DIR%..\server"
set "BINARY_NAME=server"
set "BUILD_DIR=%SERVER_DIR%\build"

if not exist "%BUILD_DIR%" mkdir "%BUILD_DIR%"

pushd "%SERVER_DIR%"
set "CGO_ENABLED=0"
set "GOOS=linux"
set "GOARCH=amd64"
go build -ldflags="-s -w" -o "%BUILD_DIR%\%BINARY_NAME%" ./cmd/server/main.go
set "EXIT_CODE=%ERRORLEVEL%"
popd

if not "%EXIT_CODE%"=="0" (
  echo [ERROR] build failed
  exit /b %EXIT_CODE%
)

echo Built: %BUILD_DIR%\%BINARY_NAME% (linux/amd64)
endlocal