#include <assert.h>
#include <stdio.h>
#include <string.h>

#define MAX_LINE 200

struct stack {
    char items[MAX_LINE];
    int count;
};

void push(struct stack *s, char value) {
    assert(s->count < MAX_LINE);
    s->items[s->count] = value;
    s->count++;
}

char pop(struct stack *s) {
    assert(s->count > 0);
    s->count--;
    return s->items[s->count];
}

// The opening bracket that belongs to a closing one, or 0 for any other character.
char partner(char c) {
    switch (c) {
    case ')':
        return '(';
    case ']':
        return '[';
    case '}':
        return '{';
    default:
        return 0;
    }
}

int main(void) {
    char line[MAX_LINE];
    if (fgets(line, sizeof line, stdin) == NULL) {
        return 1;
    }
    line[strcspn(line, "\n")] = '\0';

    struct stack open = {.count = 0};
    for (int i = 0; line[i] != '\0'; i++) {
        char c = line[i];
        if (c == '(' || c == '[' || c == '{') {
            push(&open, c);
        } else if (partner(c) != 0) {
            if (open.count == 0 || pop(&open) != partner(c)) {
                printf("wrong at %d\n", i + 1);
                return 0;
            }
        }
    }

    if (open.count == 0) {
        printf("balanced\n");
    } else {
        printf("%d still open\n", open.count);
    }
    return 0;
}
