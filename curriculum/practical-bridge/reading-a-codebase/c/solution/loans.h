#ifndef LOANS_H
#define LOANS_H

#include <stdbool.h>

#include "store.h"

bool is_lent(const struct tool *tool);

// Returns the last day on which a lent tool can be returned in time.
int due_day(const struct tool *tool);

// Returns by how many days a lent tool is late on a day, 0 if it is not.
int days_late(const struct tool *tool, int day);

#endif
