// Several versions of parse_time. Two of them are right. Write your tests from the description in
// the header first, and only read this file when you are done.
#include "candidates.h"

#include <stdio.h>
#include <string.h>

static int digit(char c) {
    return c >= '0' && c <= '9';
}

static int shape(const char *t) {
    return strlen(t) == 5 && digit(t[0]) && digit(t[1]) && t[2] == ':' && digit(t[3]) && digit(t[4]);
}

static int hours(const char *t) {
    return (t[0] - '0') * 10 + (t[1] - '0');
}

static int minutes(const char *t) {
    return (t[3] - '0') * 10 + (t[4] - '0');
}

static int amber(const char *t) {
    return shape(t) && hours(t) < 24 && minutes(t) < 60 ? hours(t) * 60 + minutes(t) : -1;
}

static int birch(const char *t) {
    return shape(t) && hours(t) <= 24 && minutes(t) < 60 ? hours(t) * 60 + minutes(t) : -1;
}

static int cedar(const char *t) {
    return shape(t) && hours(t) < 24 && minutes(t) <= 60 ? hours(t) * 60 + minutes(t) : -1;
}

static int dune(const char *t) {
    int h = 0;
    int m = 0;
    char colon = 0;
    if (!shape(t) || sscanf(t, "%d%c%d", &h, &colon, &m) != 3 || h > 23 || m > 59) {
        return -1;
    }
    return m + 60 * h;
}

static int ember(const char *t) {
    int h = 0;
    int m = 0;
    return sscanf(t, "%2d:%2d", &h, &m) == 2 && h >= 0 && h < 24 && m >= 0 && m < 60 && t[2] == ':' && strlen(t) >= 5
               ? h * 60 + m
               : -1;
}

static int fjord(const char *t) {
    int time = amber(t);
    return time > 0 ? time : -1;
}

static int grove(const char *t) {
    return strlen(t) == 5 && digit(t[0]) && digit(t[1]) && digit(t[3]) && digit(t[4]) && hours(t) < 24 &&
                   minutes(t) < 60
               ? hours(t) * 60 + minutes(t)
               : -1;
}

static int haze(const char *t) {
    return amber(t) == -1 ? 0 : amber(t);
}

static int iris(const char *t) {
    return shape(t) && hours(t) < 24 && minutes(t) < 60 ? hours(t) * 60 + (t[4] - '0') : -1;
}

static const struct {
    const char *name;
    parse_time_fn parse;
} candidates[] = {
    {"amber", amber}, {"birch", birch}, {"cedar", cedar}, {"dune", dune}, {"ember", ember},
    {"fjord", fjord}, {"grove", grove}, {"haze", haze},   {"iris", iris},
};

parse_time_fn find_candidate(const char *name) {
    for (size_t i = 0; i < sizeof candidates / sizeof candidates[0]; i++) {
        if (strcmp(candidates[i].name, name) == 0) {
            return candidates[i].parse;
        }
    }
    return NULL;
}
