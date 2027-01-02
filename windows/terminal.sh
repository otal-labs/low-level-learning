# The shell of the terminal that the app opens on Windows.
PS1='\n\[\e[36m\]\w\[\e[0m\]\n$ '
alias ls='ls --color=auto'
bind 'set completion-ignore-case on' 2>/dev/null
echo 'The tools of the lessons are here: gcc, g++, make, cmake, lldb, nm, objdump.'
printf '\e]0;Terminal of the lessons\a'
