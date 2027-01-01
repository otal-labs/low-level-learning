#include <stdio.h>
#include <string.h>

void show(unsigned char lamps) {
    // TODO: eight digits, two hexadecimal digits, and how many are on
    printf("%d\n", lamps);
}

int main(void) {
    unsigned char lamps = 0;
    char command[8];
    while (scanf("%7s", command) == 1) {
        if (strcmp(command, "show") == 0) {
            show(lamps);
            continue;
        }
        if (strcmp(command, "left") == 0) {
            // TODO
            continue;
        }
        int n;
        if (scanf("%d", &n) != 1) {
            return 1;
        }
        // TODO: check n, then on, off and flip
    }
    return 0;
}
