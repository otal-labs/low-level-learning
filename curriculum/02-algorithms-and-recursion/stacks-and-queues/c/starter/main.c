#include <assert.h>
#include <stdio.h>
#include <string.h>

#define MAX_LINE 200

struct stack {
    char items[MAX_LINE];
    int count;
};

void push(struct stack *s, char value) {
    // TODO
    (void)s;
    (void)value;
}

char pop(struct stack *s) {
    // TODO
    assert(s->count > 0);
    return s->items[0];
}

int main(void) {
    char line[MAX_LINE];
    if (fgets(line, sizeof line, stdin) == NULL) {
        return 1;
    }
    line[strcspn(line, "\n")] = '\0';

    struct stack open = {.count = 0};
    for (int i = 0; line[i] != '\0'; i++) {
        // TODO: remember opening brackets, and compare closing ones with the last that is open
    }

    if (open.count == 0) {
        printf("balanced\n");
    }
    return 0;
}
