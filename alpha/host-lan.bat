@echo off
rem The same, and lets players on this network join with the code shown.
cd /d "%~dp0"
eon-server.exe -world eon-world.json -lan
pause
