Output artifacts/screenshots/tx02-terminal-vhs-berkeley.gif

Require go
Require bash

Set Shell "bash"
Set FontFamily "Berkeley Mono"
Set FontSize 14
Set Width 2100
Set Height 1250
Set Padding 24
Set Theme {"name":"Paper","black":"#000000","red":"#000000","green":"#000000","yellow":"#000000","blue":"#000000","magenta":"#000000","cyan":"#000000","white":"#000000","brightBlack":"#000000","brightRed":"#000000","brightGreen":"#000000","brightYellow":"#000000","brightBlue":"#000000","brightMagenta":"#000000","brightCyan":"#000000","brightWhite":"#000000","background":"#ffffff","foreground":"#000000","selection":"#eeeeee","cursor":"#000000"}
Set TypingSpeed 1ms

Type "cd /home/manuel/code/wesen/2026-05-19--recreate-berkeley-design && clear && go run ./cmd/tx02term --no-clear"
Enter
Sleep 2s
