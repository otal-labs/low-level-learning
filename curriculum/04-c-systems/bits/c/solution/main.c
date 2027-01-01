#include <stdio.h>
#include <string.h>

void show(unsigned char lamps) {
    int count = 0;
    for (int bit = 7; bit >= 0; bit--) {
        if (lamps & (1u << bit)) {
            putchar('1');
            count++;
        } else {
            putchar('0');
        }
    }
    printf(" %02x %d\n", lamps, count);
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
            lamps = (lamps << 1) | (lamps >> 7);
            continue;
        }
        int n;
        if (scanf("%d", &n) != 1) {
            return 1;
        }
        if (n < 0 || n > 7) {
            printf("no lamp %d\n", n);
            continue;
        }
        unsigned mask = 1u << n;
        if (strcmp(command, "on") == 0) {
            lamps |= mask;
        } else if (strcmp(command, "off") == 0) {
            lamps &= ~mask;
        } else if (strcmp(command, "flip") == 0) {
            lamps ^= mask;
        }
    }
    return 0;
}
