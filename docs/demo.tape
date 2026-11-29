# Regenerate with: vhs docs/demo.tape
# Setup (not shown): /tmp/demo/uu holds the uutils coreutils multicall binary
# with an fmt symlink, and behave plus GNU fmt are on PATH.
Output docs/demo.gif
Set Shell "bash"
Set FontSize 18
Set Width 1280
Set Height 720
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms

Hide
Type "export PS1='$ ' HISTFILE=/dev/null; unset NO_COLOR PROMPT_COMMAND; cd /tmp/demo && clear"
Enter
Sleep 500ms
Show

Sleep 500ms
Type "# 1. let behave explore GNU fmt and record what it does"
Enter
Type "behave probe fmt"
Sleep 400ms
Enter
Sleep 3s

Type "# 2. the original passes its own spec"
Enter
Type "behave run behave-fmt"
Sleep 400ms
Enter
Sleep 3s

Type "clear"
Enter
Type "# 3. now a rewrite: fmt from uutils, the Rust coreutils"
Enter
Type "./uu/fmt --version | head -1"
Sleep 300ms
Enter
Sleep 1500ms
Type "behave diff behave-fmt --impl ./uu/fmt --skip-tag meta --ignore-stderr"
Sleep 400ms
Enter
Sleep 7s

Type "# 4. every case is a plain YAML file you can read and commit"
Enter
Type "cat behave-fmt/cases/0016-stdin-crlf.yaml"
Sleep 300ms
Enter
Sleep 6s
