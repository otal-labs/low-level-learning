#include "tests.h"

struct example {
    const char *text;
    int want;
};

static const struct example examples[] = {
    // the smallest, the largest, and ordinary ones
    {"0:00", 0},
    {"00:00", 0},
    {"7:05", 425},
    {"07:05", 425},
    {"12:00", 720},
    {"13:30", 810},
    {"23:59", 1439},
    // just too large
    {"24:00", -1},
    {"7:60", -1},
    // digits missing, or too many
    {"7:5", -1},
    {"7:", -1},
    {":05", -1},
    {"7:005", -1},
    {"007:05", -1},
    // no time at all
    {"", -1},
    {"7", -1},
    {"7.05", -1},
    {"7:05x", -1},
    {" 7:05", -1},
    {"-7:05", -1},
    {"noon", -1},
};

bool tests_pass(parse_time_function *parse_time) {
    for (int i = 0; i < (int)(sizeof examples / sizeof examples[0]); i++) {
        if (parse_time(examples[i].text) != examples[i].want) {
            return false;
        }
    }
    return true;
}
