/* Goes into every program that is built for Cygwin. What it prints into a pipe is seen line by line, as in a terminal, also when it crashes later. And
 * a new size of the terminal does not end a read that waits, as it does not on Linux for a program that did not ask to hear of it. */
#include <signal.h>
#include <stdio.h>

__attribute__((constructor)) static void start(void) {
    setvbuf(stdout, NULL, _IOLBF, 0);
    signal(SIGWINCH, SIG_IGN);
}
