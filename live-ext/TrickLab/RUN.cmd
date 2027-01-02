@echo off
rem TrickLab launcher — default: guided SESSION DRIVER (press Y between phases).
rem Options:  RUN.cmd --nodriver        raw trick console instead of wizard
rem           RUN.cmd --port 9094      skip G-Earth port scan
setlocal
set JAR=d:\Habbo-Sandbox\habbodealer\Habbo-GEarth\G-Earth-multi.jar
set OUT=d:\Habbo-Sandbox\habbodealer\live-ext\TrickLab\out
java -cp "%JAR%;%OUT%" TrickLab.TrickLab %*
endlocal
