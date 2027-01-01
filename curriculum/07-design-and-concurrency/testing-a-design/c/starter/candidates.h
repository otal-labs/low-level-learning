#ifndef CANDIDATES_H
#define CANDIDATES_H

// Turns text like "14:05" into minutes since midnight. Returns -1 if the text is anything else
// than two digits, a colon and two digits, or if there is no such time on a clock.
typedef int (*parse_time_fn)(const char *text);

// The version with this name, or NULL.
parse_time_fn find_candidate(const char *name);

#endif
