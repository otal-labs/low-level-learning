#include <ctype.h>
#include <stdbool.h>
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
    bool gap = false;
    for (int i = 0; title[i] != '\0'; i++) {
        unsigned char c = (unsigned char)title[i];
        if (!isalnum(c)) {
            gap = true;
            continue;
        }
        if (gap && length > 0) {
            address[length] = '-';
            length++;
        }
        gap = false;
        address[length] = (char)tolower(c);
        length++;
    }
    address[length] = '\0';

    if (length == 0) {
        printf("(empty)\n");
    } else {
        printf("%s\n", address);
    }
    return 0;
}
