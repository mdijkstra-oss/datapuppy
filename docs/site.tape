# Records site/small.mp4, which the website shows on a screen that is too small for the app.
# Run `vhs docs/site.tape` in the root of the repo. Needs vhs and Node.js.
Output site/small.mp4
Set Width 760
Set Height 960
Set FontSize 18
Set Padding 14
Set Framerate 20
Set TypingSpeed 110ms
Set Theme { "name": "mocha", "background": "#1E1E2E", "foreground": "#CDD6F4", "cursor": "#F5C2E7", "selection": "#45475A", "black": "#45475A", "red": "#F38BA8", "green": "#A6E3A1", "yellow": "#F9E2AF", "blue": "#89B4FA", "magenta": "#CBA6F7", "cyan": "#94E2D5", "white": "#BAC2DE" }

Hide
Type "export PS1='$ ' PATH=$PWD/docs/tmp:$PATH && go build -o docs/tmp/datapuppy ./cmd/datapuppy && cd docs/tmp && node ../dog_logs.mjs > dog && clear && datapuppy dog"
Enter
Sleep 5s
Show
Sleep 1500ms
Type "/"
Sleep 500ms
Type "bone"
Sleep 700ms
Enter
Sleep 700ms
Escape
Sleep 1500ms
Type "/"
Sleep 300ms
Type "level=error"
Sleep 600ms
Enter
Sleep 600ms
Escape
Sleep 1s
Enter
Sleep 2500ms
Escape
Sleep 500ms
Hide
Type "q"
Sleep 300ms
Type "cd ../.. && rm -r docs/tmp"
Enter
Sleep 300ms
