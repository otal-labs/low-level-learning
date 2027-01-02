/* Goes into every program that is built for Cygwin: what it prints into a pipe is seen line by line, as in a terminal, also when it crashes later. */
#include <stdio.h>

__attribute__((constructor)) static void start(void) { setvbuf(stdout, NULL, _IOLBF, 0); }
