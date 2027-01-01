#include <stdio.h>
#include <string.h>

#define CELLS 200
#define RED_ZONE 4

int main(void) {
    char command[8];
    char name = 0;
    while (scanf("%7s %c", command, &name) == 2) {
        int number = 0;
        if (strcmp(command, "alloc") == 0 && scanf("%d", &number) == 1) {
            // TODO: hand out a block of number cells
        } else if (strcmp(command, "free") == 0) {
            // TODO: mark the cells of the block as freed
        } else if (strcmp(command, "use") == 0 && scanf("%d", &number) == 1) {
            // TODO: ask the shadow about the cell
        }
    }
    // TODO: report the leaks
    return 0;
}
