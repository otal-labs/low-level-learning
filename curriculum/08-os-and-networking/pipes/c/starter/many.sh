# Makes its pipe as small as Linux allows, 4096 bytes, and then writes more than fits into it.
command -v perl >/dev/null || { printf '%05000d\nend\n' 0 | tr 0 7; exit 4; }
perl -e 'fcntl(STDOUT, 1031, 4096); print "7" x 5000, "\nend\n"; exit 4'
