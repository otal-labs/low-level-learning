#include <ctype.h>
#include <stdio.h>
#include <string.h>

#define MAX_LINE 200

int main(void) {
    char title[MAX_LINE];
    if (fgets(title, sizeof title, stdin) == NULL) {
        return 1;
    }
    title[strcspn(title, "\n")] = '\0';

    char address[MAX_LINE];
    int length = 0;
    // TODO: go through title and build address, which has length characters so far
    address[length] = '\0';

    printf("%s\n", address);
    return 0;
}
