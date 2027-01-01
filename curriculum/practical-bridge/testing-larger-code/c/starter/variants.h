#ifndef VARIANTS_H
#define VARIANTS_H

#include "parse_time.h"

#define WRONG_VERSIONS 8

int right_version(const char *text);
extern parse_time_function *const wrong_versions[WRONG_VERSIONS];

#endif
