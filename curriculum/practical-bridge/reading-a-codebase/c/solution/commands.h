#ifndef COMMANDS_H
#define COMMANDS_H

#include "store.h"

// Runs one line of input. The line is changed: it is cut into words.
void run_command(struct store *store, char *line);

#endif
