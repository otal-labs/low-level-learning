#include <stdio.h>
#include <stdlib.h>

// A text owns data. The first count characters are in use. There is no zero at the end.
struct text {
    char *data;
    size_t count;
    size_t capacity;
};

// text_push adds c at the end and makes room when it is needed.
void text_push(struct text *t, char c) {
    if (t->count == t->capacity) {
        size_t bigger = t->capacity == 0 ? 8 : t->capacity * 2;
        char *data = realloc(t->data, bigger);
        if (data == NULL) {
            exit(1);
        }
        t->data = data;
        t->capacity = bigger;
    }
    t->data[t->count] = c;
    t->count++;
}

// finish_line keeps the line if it is the longest, and makes line ready for the next one.
void finish_line(struct text *line, struct text *longest) {
    if (line->count > longest->count) {
        struct text old = *longest;
        *longest = *line;
        *line = old;
    }
    line->count = 0;
}

int main(void) {
    struct text line = {0};
    struct text longest = {0};
    int c;
    while ((c = getchar()) != EOF) {
        if (c == '\n') {
            finish_line(&line, &longest);
        } else {
            text_push(&line, c);
        }
    }
    finish_line(&line, &longest);

    printf("%zu: ", longest.count);
    for (size_t i = 0; i < longest.count; i++) {
        putchar(longest.data[i]);
    }
    putchar('\n');
    free(line.data);
    free(longest.data);
    return 0;
}
