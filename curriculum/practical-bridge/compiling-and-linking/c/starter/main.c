#include <stdio.h>
#include <string.h>

struct symbol {
    char file[61];
    char kind;
    char name[61];
};

int main(void) {
    struct symbol symbols[200];
    int count = 0;
    while (count < 200 && scanf("%60s %c %60s", symbols[count].file, &symbols[count].kind, symbols[count].name) == 3) {
        count++;
    }

    // TODO: go through the symbols and print a line for every problem.

    printf("linked\n");
    return 0;
}
