# Records demo.gif. Run `vhs docs/demo.tape` in the root of the repo. Needs vhs and Python 3.
Output docs/demo.gif
Set Width 1200
Set Height 740
Set FontSize 18
Set Padding 20
Set Framerate 10
Set TypingSpeed 70ms
Set Theme { "name": "mocha", "background": "#1E1E2E", "foreground": "#CDD6F4", "cursor": "#F5C2E7", "selection": "#45475A", "black": "#45475A", "red": "#F38BA8", "green": "#A6E3A1", "yellow": "#F9E2AF", "blue": "#89B4FA", "magenta": "#CBA6F7", "cyan": "#94E2D5", "white": "#BAC2DE" }

Hide
Type "export PS1='$ ' PATH=$PWD/docs/tmp:$PATH && go build -o docs/tmp/datapuppy ./cmd/datapuppy && cd docs/tmp && python3 ../demo_logs.py logs && (python3 ../demo_logs.py logs live &) ; clear"
Enter
Sleep 6s
Show

Type "datapuppy logs/"
Sleep 400ms
Enter
Sleep 2s

# Filter with suggestions
Type "/"
Sleep 700ms
Type "serv"
Sleep 600ms
Enter
Sleep 500ms
Enter
Sleep 700ms
Type "gate"
Sleep 500ms
Enter
Sleep 900ms
Type "level>=er"
Sleep 600ms
Enter
Sleep 700ms
Escape
Sleep 1s

# Zoom in on the burst of errors
Type "h"
Sleep 400ms
PageUp@180ms 3
Left@90ms 1
Sleep 300ms
Space
Left@90ms 10
Sleep 900ms
Enter
Sleep 1500ms

# Read one event, and filter on a field of it
Enter
Sleep 1200ms
Down@200ms 6
Sleep 600ms
Enter
Sleep 1500ms
Escape
Sleep 700ms

# A second view
Type "n"
Sleep 500ms
Type "slow"
Sleep 500ms
Enter
Sleep 500ms
Escape
Sleep 700ms
Right@150ms 5
Type "s"
Sleep 2s
Tab
Sleep 2s

Hide
Type "q"
Sleep 300ms
Type "pkill -f 'demo_logs.py logs live'; cd ../.. && rm -r docs/tmp"
Enter
Sleep 300ms
