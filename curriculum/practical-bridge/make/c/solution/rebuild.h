#ifndef REBUILD_H
#define REBUILD_H

// Asks make which C files it would compile if this file had changed, and prints them in alphabetical order.
// Returns 0, or 1 if make could not be asked.
int print_rebuilt(const char *file);

#endif
