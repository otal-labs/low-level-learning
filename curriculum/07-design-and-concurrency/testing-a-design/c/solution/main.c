#include <stdio.h>
#include <string.h>

#include "candidates.h"

// Returns 1 if this version of parse_time does what the task says, and 0 if it makes a mistake.
int is_right(parse_time_fn parse_time) {
    static const struct {
        const char *text;
        int minutes;
    } cases[] = {
        {"14:05", 845}, {"14:35", 875}, {"00:00", 0},  {"00:01", 1},  {"23:59", 1439}, {"24:00", -1},
        {"12:60", -1},  {"12:05x", -1}, {"12.05", -1}, {"9:05", -1},  {"12:5", -1},    {"ab:cd", -1},
        {"", -1},       {"-1:30", -1},  {"12:-5", -1}, {" 9:05", -1},
    };
    for (size_t i = 0; i < sizeof cases / sizeof cases[0]; i++) {
        if (parse_time(cases[i].text) != cases[i].minutes) {
            return 0;
        }
    }
    return 1;
}

int main(void) {
    char name[16];
    while (scanf("%15s", name) == 1) {
        parse_time_fn candidate = find_candidate(name);
        if (candidate == NULL) {
            printf("%s: no such version\n", name);
        } else {
            printf("%s: %s\n", name, is_right(candidate) ? "right" : "wrong");
        }
    }
    return 0;
}
