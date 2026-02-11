@echo off
setlocal

cd /d "%~dp0"

echo Checking for protoc...
set PROTOC_CMD=protoc

if exist "..\bin\protoc\bin\protoc.exe" (
    echo Found local protoc in ..\bin\protoc\bin
    set "PROTOC_CMD=..\bin\protoc\bin\protoc.exe"
) else (
    where protoc >nul 2>nul
    if %errorlevel% neq 0 (
        echo Error: protoc is not installed or not in your PATH.
        echo Please install Protocol Buffers compiler: https://github.com/protocolbuffers/protobuf/releases
        pause
        exit /b 1
    )
)

echo Using protoc: %PROTOC_CMD%

echo Installing Go plugins...
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

echo Generating Go files...
if not exist proto mkdir proto
"%PROTOC_CMD%" --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/trading.proto

echo Done.
pause
