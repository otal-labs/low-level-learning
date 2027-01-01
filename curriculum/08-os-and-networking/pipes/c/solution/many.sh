# Makes its pipe as small as Linux allows, 4096 bytes, and then writes more than fits into it.
perl -e 'fcntl(STDOUT, 1031, 4096); print "7" x 5000, "\nend\n"; exit 4'
