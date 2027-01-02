@echo off
rem Compile TrickLab against the local G-Earth Shockwave fork.
setlocal
set JAR=d:\Habbo-Sandbox\habbodealer\Habbo-GEarth\G-Earth-multi.jar
set SRC=d:\Habbo-Sandbox\habbodealer\live-ext\TrickLab\src
set OUT=d:\Habbo-Sandbox\habbodealer\live-ext\TrickLab\out
if not exist "%OUT%" mkdir "%OUT%"
javac -encoding UTF-8 -cp "%JAR%" -d "%OUT%" "%SRC%\TrickLab\TrickLab.java"
if %ERRORLEVEL%==0 (echo COMPILE OK) else (echo COMPILE FAILED)
endlocal
