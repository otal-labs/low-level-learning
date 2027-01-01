#ifndef PARSE_TIME_H
#define PARSE_TIME_H

// Turns a time into minutes after midnight.
//
// A time is H:MM or HH:MM, from 0:00 to 23:59. The minutes always have two digits.
// For everything else, the empty text too, it returns -1.
typedef int parse_time_function(const char *text);

#endif
