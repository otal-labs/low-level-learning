#include <stdio.h>
#include <string.h>

#include "tests.h"
#include "variants.h"

int main(int argc, char *argv[]) {
    printf("right version: %s\n", tests_pass(right_version) ? "passes" : "fails");
    if (argc == 2 && strcmp(argv[1], "right") == 0) {
        return 0;
    }
    int caught = 0;
    for (int i = 0; i < WRONG_VERSIONS; i++) {
        if (!tests_pass(wrong_versions[i])) {
            caught++;
        }
    }
    printf("wrong versions caught: %d of %d\n", caught, WRONG_VERSIONS);
    return 0;
}
