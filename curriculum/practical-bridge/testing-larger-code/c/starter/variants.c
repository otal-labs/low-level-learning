// Do not read this file before you are done. Finding these with tests is the exercise.

#include "variants.h"

#include <ctype.h>
#include <string.h>

// What a version gets wrong. The right one has none of them.
enum mistake {
    NONE,
    HOUR_24,        // accepts 24:00
    MINUTE_60,      // accepts 7:60
    ONE_DIGIT,      // accepts 7:5
    THE_REST,       // ignores what stands behind the time
    MIDNIGHT,       // thinks that 0:00 is no time
    AFTERNOON,      // counts from 1 again after noon
    LONG_HOURS,     // accepts 007:05
    ANY_SEPARATOR,  // accepts 7.05
};

static int digits(const char **text, int *count) {
    int value = 0;
    *count = 0;
    while (isdigit((unsigned char)**text) && *count < 4) {
        value = value * 10 + (**text - '0');
        (*text)++;
        (*count)++;
    }
    return value;
}

static int parse(const char *text, enum mistake m) {
    int count = 0;
    int hours = digits(&text, &count);
    if (count == 0 || (count > 2 && m != LONG_HOURS)) {
        return -1;
    }
    if (*text != ':' && (m != ANY_SEPARATOR || *text == '\0')) {
        return -1;
    }
    text++;
    int minutes = digits(&text, &count);
    if (count != 2 && !(m == ONE_DIGIT && count == 1)) {
        return -1;
    }
    if (*text != '\0' && m != THE_REST) {
        return -1;
    }
    if (hours > (m == HOUR_24 ? 24 : 23) || minutes > (m == MINUTE_60 ? 60 : 59)) {
        return -1;
    }
    if (m == AFTERNOON && hours > 12) {
        hours -= 12;
    }
    int result = hours * 60 + minutes;
    return m == MIDNIGHT && result == 0 ? -1 : result;
}

int right_version(const char *text) { return parse(text, NONE); }

static int wrong1(const char *text) { return parse(text, HOUR_24); }
static int wrong2(const char *text) { return parse(text, MINUTE_60); }
static int wrong3(const char *text) { return parse(text, ONE_DIGIT); }
static int wrong4(const char *text) { return parse(text, THE_REST); }
static int wrong5(const char *text) { return parse(text, MIDNIGHT); }
static int wrong6(const char *text) { return parse(text, AFTERNOON); }
static int wrong7(const char *text) { return parse(text, LONG_HOURS); }
static int wrong8(const char *text) { return parse(text, ANY_SEPARATOR); }

parse_time_function *const wrong_versions[WRONG_VERSIONS] = {
    wrong1, wrong2, wrong3, wrong4, wrong5, wrong6, wrong7, wrong8,
};
