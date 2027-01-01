#ifndef TESTS_H
#define TESTS_H

#include <stdbool.h>

#include "parse_time.h"

// Returns true if this version of parse_time does what parse_time.h says.
bool tests_pass(parse_time_function *parse_time);

#endif
