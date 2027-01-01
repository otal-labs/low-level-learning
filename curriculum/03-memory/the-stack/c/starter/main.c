#include <stdio.h>

// TODO: text is gone when make_label returns. Let the caller bring the room.
char *make_label(const char *name, int number) {
    char text[32];
    snprintf(text, sizeof text, "%s-%03d", name, number);
    char *result = text;
    return result;
}

int main(void) {
    char name[21];
    int number;
    if (scanf("%20s %d", name, &number) != 2) {
        return 1;
    }
    // TODO: read the second box too. Make both labels first, then print them.
    printf("[%s]\n", make_label(name, number));
    return 0;
}
