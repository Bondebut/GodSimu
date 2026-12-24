@echo off
rem Keeps the world running. Close this window to stop it; the world is saved.
cd /d "%~dp0"
eon-server.exe -world eon-world.json
pause
