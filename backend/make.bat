@echo off
setlocal EnableExtensions

rem DeepBBS Windows 构建脚本（与 Makefile 目标保持一致）。
set "APP=deepbbs"
set "BIN_DIR=bin"
set "CGO=0"
set "GOPROXY=https://goproxy.cn,direct"
set "GOSUMDB=sum.golang.google.cn"
set "BUILD_TIME=unknown"

set "VERSION=dev"
for /f "delims=" %%v in ('git describe --tags --always --dirty 2^>nul') do set "VERSION=%%v"

set "COMMIT=unknown"
for /f "delims=" %%v in ('git rev-parse --short HEAD 2^>nul') do set "COMMIT=%%v"

set "LDFLAGS=-s -w -X main.version=%VERSION% -X main.commit=%COMMIT% -X main.buildTime=%BUILD_TIME%"

if "%~1"=="" goto build
if /I "%~1"=="build" goto build
if /I "%~1"=="build-linux" goto build_linux
if /I "%~1"=="build-darwin" goto build_darwin
if /I "%~1"=="build-all" goto build_all
if /I "%~1"=="run" goto run
if /I "%~1"=="test" goto test
if /I "%~1"=="vet" goto vet
if /I "%~1"=="fmt" goto fmt
if /I "%~1"=="tidy" goto tidy
if /I "%~1"=="clean" goto clean
echo Unknown target: %~1
exit /b 1

:build
if not exist "%BIN_DIR%" mkdir "%BIN_DIR%"
set "CGO_ENABLED=%CGO%"
set "GOOS=windows"
set "GOARCH=amd64"
go build -trimpath -ldflags "%LDFLAGS%" -o "%BIN_DIR%\%APP%.exe" .
exit /b %errorlevel%

:build_linux
if not exist "%BIN_DIR%" mkdir "%BIN_DIR%"
set "CGO_ENABLED=%CGO%"
set "GOOS=linux"
set "GOARCH=amd64"
go build -trimpath -ldflags "%LDFLAGS%" -o "%BIN_DIR%\%APP%-linux-amd64" .
exit /b %errorlevel%

:build_darwin
if not exist "%BIN_DIR%" mkdir "%BIN_DIR%"
set "CGO_ENABLED=%CGO%"
set "GOOS=darwin"
set "GOARCH=arm64"
go build -trimpath -ldflags "%LDFLAGS%" -o "%BIN_DIR%\%APP%-darwin-arm64" .
exit /b %errorlevel%

:build_all
call :build_linux
if errorlevel 1 exit /b %errorlevel%
call :build_darwin
if errorlevel 1 exit /b %errorlevel%
call :build
exit /b %errorlevel%

:run
go run . serve
exit /b %errorlevel%

:test
go test ./...
exit /b %errorlevel%

:vet
go vet ./...
exit /b %errorlevel%

:fmt
gofmt -l -w .
exit /b %errorlevel%

:tidy
go mod tidy
exit /b %errorlevel%

:clean
if exist "%BIN_DIR%" rmdir /s /q "%BIN_DIR%"
exit /b 0
