@echo off
rem Builds the game and its installers. The work is done by cmd/build.
rem
rem   scripts\build.bat windows, macos or all (default: all)
setlocal
cd /d "%~dp0.."
go run ./cmd/build %*
exit /b %errorlevel%
