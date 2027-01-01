#include <stdio.h>
#include <string.h>

#include "candidates.h"

// Returns 1 if this version of parse_time does what the task says, and 0 if it makes a mistake.
int is_right(parse_time_fn parse_time) {
    // TODO: one ordinary case is not enough
    return parse_time("14:05") == 14 * 60 + 5;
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
