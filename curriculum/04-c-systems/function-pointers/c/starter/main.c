#include <stdio.h>
#include <string.h>

int add(int a, int b) {
    return a + b;
}

// TODO: the other four, and a table with all five

int main(void) {
    char name[16];
    while (scanf("%15s", name) == 1) {
        if (strcmp(name, "help") == 0) {
            // TODO: print the names from the table
            continue;
        }
        int a, b;
        if (scanf("%d %d", &a, &b) != 2) {
            return 1;
        }
        // TODO: look the name up instead of always adding
        printf("%d\n", add(a, b));
    }
    return 0;
}
